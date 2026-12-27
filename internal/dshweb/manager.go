package dshweb

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/discovery"
	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/process"
)

const (
	defaultStartupTimeout = 20 * time.Second
	defaultIdleTTL        = 10 * time.Minute
)

type BinaryResolver func(ctx context.Context) (string, error)

type managedInstance struct {
	key      string
	homeDir  string
	command  *exec.Cmd
	guard    *process.Guard
	client   *Client
	waitDone <-chan struct{}
	lastUsed time.Time
	injected bool
}

type Manager struct {
	resolveBinary BinaryResolver
	env           discovery.EnvSnapshot
	idleTTL       time.Duration
	startupWait   time.Duration

	mu        sync.Mutex
	instances map[string]*managedInstance
	closed    bool
	stopReap  chan struct{}
	reapDone  chan struct{}
}

func NewManager(resolveBinary BinaryResolver, env discovery.EnvSnapshot) *Manager {
	manager := &Manager{
		resolveBinary: resolveBinary,
		env:           env,
		idleTTL:       defaultIdleTTL,
		startupWait:   defaultStartupTimeout,
		instances:     map[string]*managedInstance{},
		stopReap:      make(chan struct{}),
		reapDone:      make(chan struct{}),
	}
	go manager.reaperLoop()
	return manager
}

func (manager *Manager) InjectClientForTesting(homeDir string, client *Client) {
	key := normalizeHomeKey(homeDir)
	manager.mu.Lock()
	defer manager.mu.Unlock()
	manager.instances[key] = &managedInstance{
		key:      key,
		homeDir:  homeDir,
		client:   client,
		lastUsed: time.Now(),
		injected: true,
	}
}

func (manager *Manager) GetExisting(homeDir string) (*Client, bool) {
	key := normalizeHomeKey(homeDir)
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.closed {
		return nil, false
	}
	inst, exists := manager.instances[key]
	if !exists || inst == nil || inst.client == nil {
		return nil, false
	}
	inst.lastUsed = time.Now()
	return inst.client, true
}

func (manager *Manager) Acquire(ctx context.Context, homeDir string) (*Client, error) {
	key := normalizeHomeKey(homeDir)
	manager.mu.Lock()
	if manager.closed {
		manager.mu.Unlock()
		return nil, errors.New("dsh web manager closed")
	}
	if existing, exists := manager.instances[key]; exists && existing != nil && existing.client != nil {
		existing.lastUsed = time.Now()
		client := existing.client
		manager.mu.Unlock()
		return client, nil
	}
	manager.mu.Unlock()

	if manager.resolveBinary == nil {
		return nil, errors.New("DeepSeek Harness CLI is unavailable on this device")
	}
	binaryPath, err := manager.resolveBinary(ctx)
	if err != nil {
		return nil, err
	}

	inst, err := manager.spawnInstance(ctx, key, binaryPath, homeDir)
	if err != nil {
		return nil, err
	}

	manager.mu.Lock()
	if manager.closed {
		manager.mu.Unlock()
		manager.stopInstance(inst)
		return nil, errors.New("dsh web manager closed")
	}
	if existing, exists := manager.instances[key]; exists && existing != nil && existing.client != nil {
		existing.lastUsed = time.Now()
		client := existing.client
		manager.mu.Unlock()
		manager.stopInstance(inst)
		return client, nil
	}
	manager.instances[key] = inst
	manager.mu.Unlock()
	return inst.client, nil
}

func (manager *Manager) spawnInstance(ctx context.Context, key string, binaryPath string, homeDir string) (*managedInstance, error) {
	command := exec.Command(binaryPath, "web", "--no-open", "--host", "127.0.0.1", "--port", "0")
	command.Env = manager.env.ChildEnv(homeDir)
	command.WaitDelay = 2 * time.Second
	process.PrepareCommand(command)

	bannerWriter := newBannerCaptureWriter()
	stderrTail := newBoundedTail(2048)
	command.Stdout = bannerWriter
	command.Stderr = stderrTail

	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start dsh web failed: %w", err)
	}
	guard, _ := process.Attach(command)

	waitDone := make(chan struct{})
	go func() {
		_ = command.Wait()
		bannerWriter.Flush()
		close(waitDone)
	}()

	startupCtx, cancel := context.WithTimeout(ctx, manager.startupWait)
	defer cancel()

	var baseURL string
	var launchToken string
	select {
	case result := <-bannerWriter.bannerCh:
		baseURL = result.baseURL
		launchToken = result.launchToken
	case <-waitDone:
		_ = guard.Close()
		tailMsg := sanitizeDiagnosticText(stderrTail.String())
		if tailMsg != "" {
			return nil, fmt.Errorf("dsh web exited before printing launch URL: %s", tailMsg)
		}
		return nil, errors.New("dsh web exited before printing launch URL")
	case <-startupCtx.Done():
		_ = guard.Close()
		<-waitDone
		return nil, errors.New("timed out waiting for dsh web startup URL")
	}

	client, err := NewClient(baseURL, launchToken)
	if err != nil {
		_ = guard.Close()
		<-waitDone
		return nil, err
	}
	if err := client.Authenticate(startupCtx); err != nil {
		_ = client.Close()
		_ = guard.Close()
		<-waitDone
		return nil, err
	}
	if err := client.ConnectMux(startupCtx); err != nil {
		_ = client.Close()
		_ = guard.Close()
		<-waitDone
		return nil, err
	}

	inst := &managedInstance{
		key:      key,
		homeDir:  homeDir,
		command:  command,
		guard:    guard,
		client:   client,
		waitDone: waitDone,
		lastUsed: time.Now(),
	}
	go manager.watchExit(inst)
	return inst, nil
}

func (manager *Manager) watchExit(inst *managedInstance) {
	<-inst.waitDone
	manager.mu.Lock()
	if current, exists := manager.instances[inst.key]; exists && current == inst {
		delete(manager.instances, inst.key)
	}
	manager.mu.Unlock()
	_ = inst.client.Close()
	_ = inst.guard.Close()
}

func (manager *Manager) stopInstance(inst *managedInstance) {
	if inst == nil {
		return
	}
	if inst.client != nil {
		_ = inst.client.Close()
	}
	if inst.guard != nil {
		_ = inst.guard.Close()
	}
}

func (manager *Manager) reaperLoop() {
	defer close(manager.reapDone)
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-manager.stopReap:
			return
		case <-ticker.C:
			manager.reapIdle()
		}
	}
}

func (manager *Manager) reapIdle() {
	cutoff := time.Now().Add(-manager.idleTTL)
	toStop := []*managedInstance{}
	manager.mu.Lock()
	for key, inst := range manager.instances {
		if inst == nil || inst.injected {
			continue
		}
		if inst.lastUsed.Before(cutoff) && (inst.client == nil || !inst.client.HasActiveWork()) {
			delete(manager.instances, key)
			toStop = append(toStop, inst)
		}
	}
	manager.mu.Unlock()
	for _, inst := range toStop {
		manager.stopInstance(inst)
	}
}

func (manager *Manager) Close() error {
	manager.mu.Lock()
	if manager.closed {
		manager.mu.Unlock()
		return nil
	}
	manager.closed = true
	toStop := make([]*managedInstance, 0, len(manager.instances))
	for key, inst := range manager.instances {
		toStop = append(toStop, inst)
		delete(manager.instances, key)
	}
	manager.mu.Unlock()

	close(manager.stopReap)
	<-manager.reapDone

	for _, inst := range toStop {
		manager.stopInstance(inst)
	}
	return nil
}

func ParseLaunchBanner(line string) (string, string, bool) {
	trimmed := strings.TrimSpace(line)
	prefixIdx := strings.Index(trimmed, "dsh web:")
	if prefixIdx < 0 {
		return "", "", false
	}
	rest := strings.TrimSpace(trimmed[prefixIdx+len("dsh web:"):])
	if !strings.HasPrefix(rest, "http://") && !strings.HasPrefix(rest, "https://") {
		return "", "", false
	}
	urlField := strings.Fields(rest)[0]
	parsed, err := url.Parse(urlField)
	if err != nil || parsed.Host == "" {
		return "", "", false
	}
	token := strings.TrimSpace(parsed.Query().Get("token"))
	if token == "" {
		return "", "", false
	}
	baseURL := parsed.Scheme + "://" + parsed.Host
	return baseURL, token, true
}

func normalizeHomeKey(homeDir string) string {
	cleaned := filepath.Clean(strings.TrimSpace(homeDir))
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

type boundedTail struct {
	mu    sync.Mutex
	limit int
	buf   []byte
}

func newBoundedTail(limit int) *boundedTail {
	return &boundedTail{limit: limit}
}

func (tail *boundedTail) Write(chunk []byte) (int, error) {
	tail.mu.Lock()
	defer tail.mu.Unlock()
	tail.buf = append(tail.buf, chunk...)
	if len(tail.buf) > tail.limit {
		tail.buf = append([]byte(nil), tail.buf[len(tail.buf)-tail.limit:]...)
	}
	return len(chunk), nil
}

func (tail *boundedTail) String() string {
	tail.mu.Lock()
	defer tail.mu.Unlock()
	return strings.TrimSpace(string(tail.buf))
}

type bannerResult struct {
	baseURL     string
	launchToken string
}

type bannerCaptureWriter struct {
	mu       sync.Mutex
	pending  []byte
	found    bool
	bannerCh chan bannerResult
}

func newBannerCaptureWriter() *bannerCaptureWriter {
	return &bannerCaptureWriter{
		bannerCh: make(chan bannerResult, 1),
	}
}

func (writer *bannerCaptureWriter) Write(chunk []byte) (int, error) {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.found {
		return len(chunk), nil
	}
	writer.pending = append(writer.pending, chunk...)
	for {
		newlineIdx := bytes.IndexByte(writer.pending, '\n')
		if newlineIdx < 0 {
			if len(writer.pending) > 64*1024 {
				writer.pending = append([]byte(nil), writer.pending[len(writer.pending)-16*1024:]...)
			}
			break
		}
		line := string(writer.pending[:newlineIdx])
		writer.pending = writer.pending[newlineIdx+1:]
		if baseURL, launchToken, ok := ParseLaunchBanner(line); ok {
			writer.found = true
			writer.pending = nil
			writer.bannerCh <- bannerResult{baseURL: baseURL, launchToken: launchToken}
			break
		}
	}
	return len(chunk), nil
}

func (writer *bannerCaptureWriter) Flush() {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.found || len(writer.pending) == 0 {
		return
	}
	line := string(writer.pending)
	writer.pending = nil
	if baseURL, launchToken, ok := ParseLaunchBanner(line); ok {
		writer.found = true
		writer.bannerCh <- bannerResult{baseURL: baseURL, launchToken: launchToken}
	}
}

func sanitizeDiagnosticText(raw string) string {
	cleaned := strings.TrimSpace(raw)
	if cleaned == "" {
		return ""
	}
	if tokenIdx := strings.Index(cleaned, "token="); tokenIdx >= 0 {
		cleaned = cleaned[:tokenIdx] + "token=[REDACTED]"
	}
	if len(cleaned) > 512 {
		start := len(cleaned) - 512
		for start < len(cleaned) && !utf8.RuneStart(cleaned[start]) {
			start++
		}
		return cleaned[start:]
	}
	return cleaned
}

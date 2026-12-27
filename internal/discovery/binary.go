package discovery

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/scienceol/liyanlabs-plugin-deepseek-harness/internal/process"
)

type RuntimeProbe struct {
	Available    bool
	Version      string
	WebSupported bool
	Error        string
	BinaryPath   string
}

func DiscoverBinary(ctx context.Context, configuredBinary string, env EnvSnapshot) RuntimeProbe {
	binaryPath, resolveErr := ResolveDshBinary(configuredBinary, env)
	if resolveErr != nil {
		return RuntimeProbe{
			Available:    false,
			WebSupported: false,
			Error:        "DeepSeek Harness CLI (dsh) not found on this device. Install DeepSeek Harness CLI or Desktop and ensure dsh is available on PATH or DSH_BIN.",
		}
	}
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	versionCmd := exec.CommandContext(probeCtx, binaryPath, "--version")
	versionCmd.Env = env.ChildEnv("")
	process.PrepareCommand(versionCmd)
	rawVersion, err := versionCmd.CombinedOutput()
	if err != nil {
		return RuntimeProbe{
			Available:    false,
			WebSupported: false,
			Error:        "DeepSeek Harness CLI failed version check.",
		}
	}
	return RuntimeProbe{
		Available:    true,
		Version:      parseDshVersion(string(rawVersion)),
		WebSupported: true,
		BinaryPath:   binaryPath,
	}
}

func ResolveDshBinary(configuredBinary string, env EnvSnapshot) (string, error) {
	override := firstNonEmpty(configuredBinary, env.DshBinEnv)
	if override != "" {
		expanded := env.ExpandHome(override)
		if filepath.IsAbs(expanded) || strings.ContainsAny(expanded, `/\`) {
			if isExecutableFile(expanded) {
				return expanded, nil
			}
			return "", errors.New("configured dsh binary does not exist")
		}
		if found := lookupInPath(expanded, env.Path); found != "" {
			return found, nil
		}
		return "", errors.New("configured dsh binary not found in PATH")
	}

	names := []string{"dsh"}
	if runtime.GOOS == "windows" {
		names = []string{"dsh.exe", "dsh.cmd", "dsh.bat", "dsh"}
	}
	for _, name := range names {
		if found := lookupInPath(name, env.Path); found != "" {
			return found, nil
		}
	}
	for _, candidate := range desktopInstallCandidates(env) {
		if isExecutableFile(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("dsh binary not found")
}

func lookupInPath(name string, pathList string) string {
	for _, dir := range filepath.SplitList(pathList) {
		trimmedDir := strings.TrimSpace(dir)
		if trimmedDir == "" {
			continue
		}
		candidate := filepath.Join(trimmedDir, name)
		if isExecutableFile(candidate) {
			return candidate
		}
	}
	return ""
}

func desktopInstallCandidates(env EnvSnapshot) []string {
	switch runtime.GOOS {
	case "darwin":
		candidates := []string{
			"/Applications/DeepSeek Harness.app/Contents/Resources/runtime/cli/bin/dsh",
		}
		if env.HomeDir != "" {
			candidates = append(candidates, filepath.Join(env.HomeDir, "Applications", "DeepSeek Harness.app", "Contents", "Resources", "runtime", "cli", "bin", "dsh"))
		}
		return candidates
	case "windows":
		candidates := []string{}
		if env.LocalAppData != "" {
			candidates = append(candidates,
				filepath.Join(env.LocalAppData, "Programs", "DeepSeek Harness", "resources", "runtime", "cli", "bin", "dsh.cmd"),
				filepath.Join(env.LocalAppData, "Programs", "DeepSeek Harness", "resources", "runtime", "cli", "bin", "dsh.exe"),
			)
		}
		programFiles := firstNonEmpty(env.Extra["PROGRAMFILES"], os.Getenv("ProgramFiles"), `C:\Program Files`)
		if programFiles != "" {
			candidates = append(candidates,
				filepath.Join(programFiles, "DeepSeek Harness", "resources", "runtime", "cli", "bin", "dsh.cmd"),
				filepath.Join(programFiles, "DeepSeek Harness", "resources", "runtime", "cli", "bin", "dsh.exe"),
			)
		}
		if env.AppData != "" {
			candidates = append(candidates, filepath.Join(env.AppData, "npm", "dsh.cmd"))
		}
		return candidates
	default:
		candidates := []string{
			"/usr/local/bin/dsh",
			"/opt/DeepSeek Harness/resources/runtime/cli/bin/dsh",
		}
		if env.HomeDir != "" {
			candidates = append(candidates, filepath.Join(env.HomeDir, ".local", "bin", "dsh"))
		}
		return candidates
	}
}

func isExecutableFile(filePath string) bool {
	info, err := os.Stat(filePath)
	if err != nil || info.IsDir() {
		return false
	}
	if runtime.GOOS == "windows" {
		return true
	}
	return info.Mode()&0o111 != 0
}

func parseDshVersion(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	lines := strings.Split(strings.ReplaceAll(trimmed, "\r\n", "\n"), "\n")
	for _, line := range lines {
		cleaned := strings.TrimSpace(line)
		if cleaned == "" {
			continue
		}
		fields := strings.Fields(cleaned)
		if len(fields) >= 2 {
			return strings.TrimPrefix(fields[len(fields)-1], "v")
		}
		return strings.TrimPrefix(cleaned, "v")
	}
	return ""
}

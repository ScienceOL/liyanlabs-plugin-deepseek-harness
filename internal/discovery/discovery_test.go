package discovery

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func boolPtr(value bool) *bool {
	return &value
}

func TestDiscoverBinaryFindsExecutableAndParsesVersion(tester *testing.T) {
	tempDir := tester.TempDir()
	var scriptPath string
	var scriptContent string
	if runtime.GOOS == "windows" {
		scriptPath = filepath.Join(tempDir, "dsh.cmd")
		scriptContent = "@echo off\r\necho dsh 0.9.3\r\n"
	} else {
		scriptPath = filepath.Join(tempDir, "dsh")
		scriptContent = "#!/bin/sh\necho \"dsh 0.9.3\"\n"
	}
	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0o755); err != nil {
		tester.Fatalf("write fake dsh script: %v", err)
	}

	env := EnvSnapshot{
		HomeDir:              tempDir,
		DshBinEnv:            scriptPath,
		HasDeepSeekAPIKeyEnv: boolPtr(false),
	}
	probe := DiscoverBinary(context.Background(), "", env)
	if !probe.Available || !probe.WebSupported {
		tester.Fatalf("expected binary available and web supported, got %+v", probe)
	}
	if probe.Version != "0.9.3" {
		tester.Fatalf("expected version 0.9.3, got %q", probe.Version)
	}

	pathEnv := EnvSnapshot{
		HomeDir:              tempDir,
		Path:                 tempDir,
		HasDeepSeekAPIKeyEnv: boolPtr(false),
	}
	probeFromPath := DiscoverBinary(context.Background(), "", pathEnv)
	if !probeFromPath.Available || probeFromPath.Version != "0.9.3" {
		tester.Fatalf("expected PATH discovery to succeed, got %+v", probeFromPath)
	}
}

func TestDiscoverHomesHandlesDshHomeProfilesAndDefault(tester *testing.T) {
	fakeUser := tester.TempDir()
	dotDsh := filepath.Join(fakeUser, ".dsh")
	envHome := filepath.Join(fakeUser, "custom-dsh")
	workProfile := filepath.Join(fakeUser, ".dsh-work")

	for _, dir := range []string{dotDsh, envHome, workProfile} {
		if err := os.MkdirAll(filepath.Join(dir, "sessions"), 0o755); err != nil {
			tester.Fatalf("mkdir %s: %v", dir, err)
		}
	}

	envWithOverride := EnvSnapshot{
		HomeDir:              fakeUser,
		DshHomeEnv:           envHome,
		HasDeepSeekAPIKeyEnv: boolPtr(false),
	}
	homes, defaultID := DiscoverHomes(context.Background(), HomeOptions{
		IncludeWSL: false,
		Env:        envWithOverride,
	})
	if defaultID != "default" {
		tester.Fatalf("expected defaultHomeID=default, got %q", defaultID)
	}
	if len(homes) != 3 {
		tester.Fatalf("expected 3 discovered homes, got %d: %+v", len(homes), homes)
	}
	if homes[0].HomeID != "default" || homes[0].Kind != HomeKindDefault || homes[0].Dir != envHome {
		tester.Fatalf("expected DSH_HOME as primary default home, got %+v", homes[0])
	}
	if homes[1].HomeID != "profile-dsh" || homes[1].Kind != HomeKindProfile || homes[1].Dir != dotDsh {
		tester.Fatalf("expected ~/.dsh as profile-dsh when distinct from DSH_HOME, got %+v", homes[1])
	}
	if homes[2].HomeID != "profile-work" || homes[2].Kind != HomeKindProfile || homes[2].Dir != workProfile {
		tester.Fatalf("expected ~/.dsh-work as profile-work, got %+v", homes[2])
	}

	envDefault := EnvSnapshot{
		HomeDir:              fakeUser,
		HasDeepSeekAPIKeyEnv: boolPtr(false),
	}
	defaultHomes, defaultHomeID := DiscoverHomes(context.Background(), HomeOptions{
		IncludeWSL: false,
		Env:        envDefault,
	})
	if defaultHomeID != "default" || len(defaultHomes) != 2 {
		tester.Fatalf("expected 2 homes without DSH_HOME override, got %d (%q)", len(defaultHomes), defaultHomeID)
	}
	if defaultHomes[0].Dir != dotDsh || defaultHomes[0].Label != "Default (~/.dsh)" {
		tester.Fatalf("unexpected default home: %+v", defaultHomes[0])
	}
}

func TestInspectHomeCredentialsReadsOnlyKindsAndNeverExposesSecrets(tester *testing.T) {
	homeDir := tester.TempDir()
	secretRef := "sk-super-secret-ref-value-99999"
	secretGrant := "grant-super-secret-token-88888"
	secretAPIKey := "sk-super-secret-api-key-77777"

	credContent := strings.Join([]string{
		"version: 1",
		"refs:",
		"  DEEPSEEK_API_KEY: " + secretRef,
		"records:",
		"  client-connection/browser-session:",
		"    kind: grant",
		"    payload:",
		"      secret: browser-cookie-signing-secret",
		"  deepseek-account-platform/device:",
		"    kind: grant",
		"    payload:",
		"      id: 00000000-0000-4000-8000-000000000001",
		"  deepseek-account-platform/default:",
		"    kind: grant",
		"    payload:",
		"      version: 1",
		"      token: " + secretGrant,
		"  llm-deepseek/official:",
		"    kind: api-key",
		"    key: " + secretAPIKey,
	}, "\n") + "\n"

	if err := os.WriteFile(filepath.Join(homeDir, ".credentials.yaml"), []byte(credContent), 0o600); err != nil {
		tester.Fatalf("write credentials: %v", err)
	}
	if err := os.WriteFile(filepath.Join(homeDir, "cordis.patch.yml"), []byte("plugins: {}\n"), 0o600); err != nil {
		tester.Fatalf("write cordis patch: %v", err)
	}

	presence := InspectHomeCredentials(homeDir, EnvSnapshot{HasDeepSeekAPIKeyEnv: boolPtr(true)})
	if !presence.AccountGrantConfigured || !presence.APIKeyConfigured || !presence.HasDeepSeekAPIKeyEnv || !presence.CordisPatchPresent {
		tester.Fatalf("unexpected credentials presence: %+v", presence)
	}
	if presence.AuthMode != "account" {
		tester.Fatalf("expected authMode=account when grant configured, got %q", presence.AuthMode)
	}
	encoded, _ := json.Marshal(presence)
	encodedStr := string(encoded)
	for _, forbidden := range []string{secretRef, secretGrant, secretAPIKey, "browser-cookie-signing-secret"} {
		if strings.Contains(encodedStr, forbidden) {
			tester.Fatalf("secret leaked into credentials presence DTO")
		}
	}

	infraOnlyDir := tester.TempDir()
	infraOnlyYAML := "version: 1\nrecords:\n  client-connection/browser-session:\n    kind: grant\n    payload:\n      secret: x\n"
	if err := os.WriteFile(filepath.Join(infraOnlyDir, ".credentials.yaml"), []byte(infraOnlyYAML), 0o600); err != nil {
		tester.Fatalf("write infra credentials: %v", err)
	}
	infraPresence := InspectHomeCredentials(infraOnlyDir, EnvSnapshot{HasDeepSeekAPIKeyEnv: boolPtr(false)})
	if infraPresence.AccountGrantConfigured || infraPresence.AuthMode != "none" {
		tester.Fatalf("browser-session signing record must not count as account grant: %+v", infraPresence)
	}

	envOnlyPresence := InspectHomeCredentials(tester.TempDir(), EnvSnapshot{HasDeepSeekAPIKeyEnv: boolPtr(true)})
	if envOnlyPresence.AuthMode != "api_key" || !envOnlyPresence.HasDeepSeekAPIKeyEnv {
		tester.Fatalf("expected env DEEPSEEK_API_KEY to yield api_key auth mode: %+v", envOnlyPresence)
	}
}

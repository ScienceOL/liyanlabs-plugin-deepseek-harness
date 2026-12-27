package discovery

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

type HomeKind string

const (
	HomeKindDefault HomeKind = "default"
	HomeKindProfile HomeKind = "profile"
	HomeKindWSL     HomeKind = "wsl"
)

type Home struct {
	HomeID       string
	Label        string
	Kind         HomeKind
	Distro       string
	Dir          string
	CanonicalDir string
	Credentials  CredentialsPresence
}

type HomeOptions struct {
	ConfiguredHome string
	IncludeWSL     bool
	Env            EnvSnapshot
}

func DiscoverHomes(ctx context.Context, options HomeOptions) ([]Home, string) {
	env := options.Env
	if env.HomeDir == "" && env.DshHomeEnv == "" && len(env.Extra) == 0 && env.HasDeepSeekAPIKeyEnv == nil {
		env = ResolveEnvironment()
	}
	seenCanonical := map[string]struct{}{}
	seenIDs := map[string]struct{}{}
	homes := make([]Home, 0, 8)

	addHome := func(homeID string, label string, kind HomeKind, distro string, rawDir string, allowMissing bool) {
		expanded := env.ExpandHome(rawDir)
		if expanded == "" {
			return
		}
		absDir, err := filepath.Abs(expanded)
		if err != nil {
			absDir = filepath.Clean(expanded)
		}
		if !allowMissing && !looksLikeDshHome(absDir) {
			return
		}
		canonical := canonicalizePath(absDir)
		dedupKey := pathDedupKey(canonical)
		if _, exists := seenCanonical[dedupKey]; exists {
			return
		}
		finalID := uniqueHomeID(homeID, seenIDs)
		seenCanonical[dedupKey] = struct{}{}
		seenIDs[finalID] = struct{}{}
		creds := InspectHomeCredentials(absDir, env)
		homes = append(homes, Home{
			HomeID:       finalID,
			Label:        label,
			Kind:         kind,
			Distro:       distro,
			Dir:          absDir,
			CanonicalDir: canonical,
			Credentials:  creds,
		})
	}

	configured := strings.TrimSpace(options.ConfiguredHome)
	if configured != "" {
		baseName := filepath.Base(filepath.Clean(env.ExpandHome(configured)))
		label := "Default (" + baseName + ")"
		addHome("default", label, HomeKindDefault, "", configured, true)
	}

	if strings.TrimSpace(env.DshHomeEnv) != "" {
		baseName := filepath.Base(filepath.Clean(env.ExpandHome(env.DshHomeEnv)))
		label := "DSH_HOME (" + baseName + ")"
		if len(homes) == 0 {
			addHome("default", label, HomeKindDefault, "", env.DshHomeEnv, true)
		} else {
			addHome("profile-"+sanitizeSlug(baseName), label, HomeKindProfile, "", env.DshHomeEnv, false)
		}
	}

	if env.HomeDir != "" {
		defaultDotDsh := filepath.Join(env.HomeDir, ".dsh")
		if len(homes) == 0 {
			addHome("default", "Default (~/.dsh)", HomeKindDefault, "", defaultDotDsh, true)
		} else {
			addHome("profile-dsh", "Home (~/.dsh)", HomeKindProfile, "", defaultDotDsh, false)
		}

		scanSiblingDshHomes(env.HomeDir, func(slug string, label string, dirPath string) {
			addHome("profile-"+slug, label, HomeKindProfile, "", dirPath, true)
		})
	}

	if options.IncludeWSL {
		for _, wslHome := range DiscoverWSLHomes(ctx, env) {
			slug := sanitizeSlug(wslHome.Distro)
			label := "WSL " + wslHome.Distro
			if wslHome.User != "" {
				label = label + " (" + wslHome.User + ")"
			}
			addHome("wsl-"+slug, label, HomeKindWSL, wslHome.Distro, wslHome.Path, false)
		}
	}

	defaultHomeID := ""
	if len(homes) > 0 {
		defaultHomeID = homes[0].HomeID
	}
	return homes, defaultHomeID
}

func scanSiblingDshHomes(userHome string, visit func(slug string, label string, dirPath string)) {
	entries, err := os.ReadDir(userHome)
	if err != nil {
		return
	}
	sort.Slice(entries, func(leftIdx int, rightIdx int) bool {
		return entries[leftIdx].Name() < entries[rightIdx].Name()
	})
	for _, entry := range entries {
		name := entry.Name()
		lower := strings.ToLower(name)
		if lower == ".dsh" {
			continue
		}
		if !strings.HasPrefix(lower, ".dsh-") {
			continue
		}
		fullPath := filepath.Join(userHome, name)
		if !isDirectoryOrSymlinkDir(fullPath) {
			continue
		}
		suffix := strings.TrimLeft(name[len(".dsh"):], "-")
		if suffix == "" {
			continue
		}
		visit(sanitizeSlug(suffix), "Profile ("+suffix+")", fullPath)
	}
}

func looksLikeDshHome(dirPath string) bool {
	if !isDirectoryOrSymlinkDir(dirPath) {
		return false
	}
	markers := []string{
		"sessions",
		"storages",
		".credentials.yaml",
		"cordis.patch.yml",
		"settings.json",
	}
	for _, marker := range markers {
		if _, err := os.Stat(filepath.Join(dirPath, marker)); err == nil {
			return true
		}
	}
	return false
}

func isDirectoryOrSymlinkDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func canonicalizePath(path string) string {
	if resolved, err := filepath.EvalSymlinks(path); err == nil && resolved != "" {
		return filepath.Clean(resolved)
	}
	return filepath.Clean(path)
}

func pathDedupKey(path string) string {
	cleaned := filepath.Clean(path)
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleaned)
	}
	return cleaned
}

func sanitizeSlug(raw string) string {
	var builder strings.Builder
	lastDash := false
	for _, ch := range strings.ToLower(strings.TrimSpace(raw)) {
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9')
		if isAlphaNum {
			builder.WriteRune(ch)
			lastDash = false
			continue
		}
		if !lastDash && builder.Len() > 0 {
			builder.WriteByte('-')
			lastDash = true
		}
	}
	slug := strings.TrimRight(builder.String(), "-")
	if slug == "" {
		return "home"
	}
	return slug
}

func uniqueHomeID(candidate string, seen map[string]struct{}) string {
	if _, exists := seen[candidate]; !exists {
		return candidate
	}
	for suffix := 2; suffix < 1000; suffix++ {
		next := candidate + "-" + strconv.Itoa(suffix)
		if _, exists := seen[next]; !exists {
			return next
		}
	}
	return candidate + "-extra"
}

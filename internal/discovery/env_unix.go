//go:build !windows

package discovery

import (
	"os"
	"path/filepath"
	"strings"
)

func hydratePlatformEnvironment(snapshot *EnvSnapshot) {
	defaults := []string{
		"/opt/homebrew/bin",
		"/usr/local/bin",
		"/usr/bin",
		"/bin",
	}
	if snapshot.HomeDir != "" {
		defaults = append([]string{
			filepath.Join(snapshot.HomeDir, ".local", "bin"),
			filepath.Join(snapshot.HomeDir, ".npm-global", "bin"),
			filepath.Join(snapshot.HomeDir, ".cargo", "bin"),
			filepath.Join(snapshot.HomeDir, ".volta", "bin"),
			filepath.Join(snapshot.HomeDir, ".nvm", "current", "bin"),
		}, defaults...)
	}
	snapshot.Path = mergePathLists(os.Getenv("PATH"), strings.Join(defaults, string(os.PathListSeparator)))
	snapshot.TempDir = firstNonEmpty(os.Getenv("TMPDIR"), os.TempDir())
}

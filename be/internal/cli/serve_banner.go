package cli

import (
	"context"
	"os"
	"runtime"
	"runtime/debug"

	"be/internal/logger"
)

// logStartupBanner records build and host identity at the top of every serve run.
func logStartupBanner(dbPath string) {
	commit, dirty := "unknown", false
	if bi, ok := debug.ReadBuildInfo(); ok {
		for _, s := range bi.Settings {
			switch s.Key {
			case "vcs.revision":
				commit = s.Value
				if len(commit) > 12 {
					commit = commit[:12]
				}
			case "vcs.modified":
				dirty = s.Value == "true"
			}
		}
	}
	var dbSize int64
	if fi, err := os.Stat(dbPath); err == nil {
		dbSize = fi.Size()
	}
	logger.Info(context.Background(), "nrflo server starting",
		"version", version, "commit", commit, "dirty", dirty,
		"go", runtime.Version(), "os", runtime.GOOS+"/"+runtime.GOARCH,
		"pid", os.Getpid(), "db", dbPath, "db_mb", dbSize>>20)
}

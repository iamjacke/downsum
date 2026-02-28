// Package version provides build version and Git commit information.
package version

import "os"

var (
	// Version can be overridden at build time with -ldflags "-X github.com/Jacke/downsum/internal/version.Version=vX.Y.Z"
	Version = "0.1.0"
	// GitCommit can be overridden with -ldflags "-X github.com/Jacke/downsum/internal/version.GitCommit=..."
	GitCommit = "dev"
)

// Get returns the current project version, preferring an explicit environment override.
func Get() string {
	if env := os.Getenv("PROJECT_VERSION"); env != "" {
		return env
	}

	if Version != "" {
		return Version
	}

	return "0.1.0"
}

// Detail returns a human-friendly version string that includes the Git commit.
func Detail() string {
	return Version + "@" + GitCommit
}

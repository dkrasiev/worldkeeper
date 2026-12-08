package shell

import (
	"os"
	"path/filepath"

	"github.com/dkrasiev/worldkeeper/internal/desktop"
)

// InstallDesktop installs a launcher for executable for the current user.
func InstallDesktop(executable string) error {
	dataDir := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(dataDir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		dataDir = filepath.Join(home, ".local", "share")
	}
	return desktop.Install(dataDir, desktopExec([]string{executable}))
}

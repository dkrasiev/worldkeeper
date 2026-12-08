// Package desktop writes the XDG application launcher and its icons.
package desktop

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/dkrasiev/worldkeeper/internal/icon"
)

// Install writes desktop integration under an XDG data directory. command
// is the already escaped value of the desktop entry's Exec key.
func Install(dataDir, command string) error {
	for _, size := range []int{16, 32, 48, 64, 128, 256} {
		dir := filepath.Join(dataDir, "icons", "hicolor", fmt.Sprintf("%dx%d", size, size), "apps")
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
		if err := writeIcon(filepath.Join(dir, "worldkeeper.png"), size/icon.Size); err != nil {
			return err
		}
	}
	dir := filepath.Join(dataDir, "applications")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	entry := "[Desktop Entry]\nType=Application\nName=Worldkeeper\n" +
		"Comment=Automatic Minecraft world backups\nExec=" + command + "\n" +
		"Icon=worldkeeper\nCategories=Utility;Archiving;\nStartupNotify=false\n"
	return os.WriteFile(filepath.Join(dir, "worldkeeper.desktop"), []byte(entry), 0644)
}

func writeIcon(path string, scale int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	err = png.Encode(f, icon.Scale(icon.Block(), scale))
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

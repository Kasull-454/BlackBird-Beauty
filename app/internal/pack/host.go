package pack

import (
	"os"
	"path/filepath"
)

// InFlatpak tells that the app runs in a Flatpak sandbox, where the host's
// /usr is under /run/host (the "host-os" filesystem permission).
var InFlatpak = os.Getenv("FLATPAK_ID") != ""

// SystemDirs are the system's folders of a kind ("icons", "applications"):
// /usr/local/share and /usr/share, the host's in a Flatpak sandbox, then
// the Flatpak exports, the system's and the user's.
func SystemDirs(kind string) []string {
	h, _ := os.UserHomeDir()
	share := []string{"/usr/local/share", "/usr/share"}
	if InFlatpak {
		share = []string{"/run/host/usr/local/share", "/run/host/usr/share"}
	}
	out := make([]string, 0, 4)
	for _, d := range share {
		out = append(out, filepath.Join(d, kind))
	}
	out = append(out, filepath.Join("/var/lib/flatpak/exports/share", kind),
		filepath.Join(h, ".local", "share", "flatpak", "exports", "share", kind))
	return out
}

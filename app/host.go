package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/Kasull-454/libchiyuki/kde"

	"blackbird/internal/pack"
)

// In a Flatpak sandbox BlackBird Beauty works on the host's icons as at
// home: it reads the host's themes and applications (/run/host/usr, the
// exports), keeps its settings and writes its packs in the user's own
// ~/.config and ~/.local/share (the manifest lets it), and runs KDE's
// tools on the host (flatpak-spawn).

// hostEnv points the folders at the host's, before anything reads them.
func hostEnv() {
	if !pack.InFlatpak {
		return
	}
	h, _ := os.UserHomeDir()
	os.Setenv("XDG_CONFIG_HOME", filepath.Join(h, ".config"))
	os.Setenv("XDG_DATA_HOME", filepath.Join(h, ".local", "share"))
	// libchiyuki finds the icon theme's icons in XDG_DATA_DIRS: the host's
	// after the sandbox's own.
	dirs := []string{os.Getenv("XDG_DATA_DIRS")}
	for _, d := range pack.SystemDirs("") {
		dirs = append(dirs, strings.TrimSuffix(d, "/"))
	}
	os.Setenv("XDG_DATA_DIRS", strings.Join(dirs, ":"))
}

// hostCommand runs a program of the host: itself, or through flatpak-spawn
// in a Flatpak sandbox.
func hostCommand(name string, args ...string) *exec.Cmd {
	if pack.InFlatpak {
		return exec.Command("flatpak-spawn", append([]string{"--host", name}, args...)...)
	}
	return exec.Command(name, args...)
}

// kdeglobal is a key of kdeglobals, read as KDE does (libchiyuki), with no
// tool of the host.
func kdeglobal(group, key string) string {
	v, _ := kde.ReadConfig("kdeglobals").Get(group, key)
	return strings.TrimSpace(v)
}

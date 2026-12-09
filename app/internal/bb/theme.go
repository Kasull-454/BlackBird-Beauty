package bb

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The theme Beauty BlackBird writes: the icons BeautySolar lacks, in its
// style, in a theme of their own that inherits it.
const (
	ThemeDir  = "Beauty-BlackBird"
	ThemeName = "Beauty BlackBird"
	Base      = "BeautySolar"
)

// BaseDir is where BeautySolar is installed, or "".
func BaseDir() string {
	for _, r := range iconRoots() {
		p := filepath.Join(r, Base)
		if st, err := os.Stat(filepath.Join(p, "index.theme")); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// BeginTheme makes the theme's folder in root: its index, and its apps'
// folder, emptied when fresh.
func BeginTheme(root string, fresh bool) error {
	base := filepath.Join(root, ThemeDir)
	apps := filepath.Join(base, "apps", "scalable")
	if fresh {
		if err := os.RemoveAll(apps); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(apps, 0o755); err != nil {
		return err
	}
	index := fmt.Sprintf(`[Icon Theme]
Name=%s
Comment=Le icone che mancano a BeautySolar, nel suo stile: generate da Beauty BlackBird
Inherits=%s,breeze,hicolor
Example=folder
FollowsColorScheme=true
Directories=apps/scalable

[apps/scalable]
Size=64
MinSize=8
MaxSize=512
Type=Scalable
Context=Applications
`, ThemeName, Base)
	return os.WriteFile(filepath.Join(base, "index.theme"), []byte(index), 0o644)
}

// WriteIcon writes an app's icon into the theme.
func WriteIcon(root, name string, svg []byte) error {
	if name == "" || strings.ContainsRune(name, '/') {
		return fmt.Errorf("nome dell'icona non valido")
	}
	return os.WriteFile(filepath.Join(root, ThemeDir, "apps", "scalable", name+".svg"), svg, 0o644)
}

// IconName is the name an app's icon goes by: its entry's Icon, or the
// file's name for an entry that gives a path.
func IconName(a *App) string {
	n := a.Icon
	if strings.HasPrefix(n, "/") {
		n = strings.TrimSuffix(filepath.Base(n), filepath.Ext(n))
	}
	return n
}

// HasIcon tells that a theme has an icon by that name, in any size or
// context.
func (idx IconIndex) HasIcon(name, theme string) bool { return idx.InTheme(name, theme) != "" }

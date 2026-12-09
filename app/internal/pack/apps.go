package pack

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// AppIcons are the icon names the menu's apps ask for: the Icon key of
// their entries that show, by name, not by file.
func AppIcons() map[string]bool {
	h, _ := os.UserHomeDir()
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		data = filepath.Join(h, ".local", "share")
	}
	dirs := []string{filepath.Join(data, "applications"), "/usr/local/share/applications", "/usr/share/applications",
		"/var/lib/flatpak/exports/share/applications", filepath.Join(data, "flatpak", "exports", "share", "applications")}
	out := map[string]bool{}
	for _, d := range dirs {
		files, _ := filepath.Glob(filepath.Join(d, "*.desktop"))
		for _, f := range files {
			kv := entry(f)
			if kv["Type"] != "" && kv["Type"] != "Application" ||
				strings.EqualFold(kv["NoDisplay"], "true") || strings.EqualFold(kv["Hidden"], "true") {
				continue
			}
			if icon := kv["Icon"]; icon != "" && !strings.HasPrefix(icon, "/") {
				out[strings.TrimSuffix(icon, filepath.Ext(icon))] = true
				out[icon] = true
			}
		}
	}
	return out
}

func entry(path string) map[string]string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	kv := map[string]string{}
	in := false
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			in = line == "[Desktop Entry]"
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !in || !ok {
			continue
		}
		if k = strings.TrimSpace(k); kv[k] == "" {
			kv[k] = strings.TrimSpace(v)
		}
	}
	return kv
}

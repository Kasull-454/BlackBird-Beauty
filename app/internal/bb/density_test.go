package bb

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSVGDensity(t *testing.T) {
	dir := t.TempDir()
	for _, c := range []struct {
		head string
		want int
	}{
		{`<svg xmlns="http://www.w3.org/2000/svg" width="1024" height="1024" viewBox="0 0 1024 1024">`, 54},
		{`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16">`, 2400},
		{`<svg xmlns="http://www.w3.org/2000/svg" width="128px" height="128px">`, 432},
		{`<svg xmlns="http://www.w3.org/2000/svg">`, 432},
	} {
		p := filepath.Join(dir, "i.svg")
		os.WriteFile(p, []byte(c.head+"</svg>"), 0o644)
		if d := svgDensity(p, 512); d != c.want {
			t.Errorf("%s: %d, want %d", c.head, d, c.want)
		}
	}
}

package bb

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"

	"golang.org/x/image/draw"
)

// Load draws an icon file into a square of res pixels, centered, on
// transparency. Bitmaps are decoded here; SVGs and XPMs are drawn by
// ImageMagick, which draws their filters and embedded pictures too.
func Load(path string, res int) (*image.NRGBA, error) {
	low := strings.ToLower(path)
	if strings.HasSuffix(low, ".png") || strings.HasSuffix(low, ".jpg") || strings.HasSuffix(low, ".jpeg") || strings.HasSuffix(low, ".gif") {
		if data, err := os.ReadFile(path); err == nil {
			if img, _, err := image.Decode(bytes.NewReader(data)); err == nil {
				return fit(img, res), nil
			}
		}
	}
	return loadMagick(path, res)
}

// HaveMagick tells whether ImageMagick is installed.
func HaveMagick() bool {
	_, err := exec.LookPath("magick")
	return err == nil
}

func loadMagick(path string, res int) (*image.NRGBA, error) {
	if !HaveMagick() {
		return nil, errors.New("ImageMagick (magick) non è installato")
	}
	// Few at a time: each draws a picture larger than the icon.
	magickSlots <- struct{}{}
	defer func() { <-magickSlots }()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	// ImageMagick keeps its pictures within these, on disk beyond them.
	args := []string{"-limit", "memory", "256MiB", "-limit", "map", "512MiB", "-limit", "area", "64MP",
		"-background", "none"}
	low := strings.ToLower(path)
	if strings.HasSuffix(low, ".svg") || strings.HasSuffix(low, ".svgz") {
		args = append(args, "-density", itoa(svgDensity(path, res)))
	}
	args = append(args, path+"[0]", "-resize", itoa(res)+"x"+itoa(res), "PNG32:-")
	cmd := exec.CommandContext(ctx, "magick", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, err
	}
	img, err := png.Decode(&out)
	if err != nil {
		return nil, err
	}
	return fit(img, res), nil
}

// fit scales an image to fit res×res, keeping its proportions, centered.
func fit(src image.Image, res int) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewNRGBA(image.Rect(0, 0, res, res))
	if w == 0 || h == 0 {
		return dst
	}
	s := float64(res) / float64(max(w, h))
	dw, dh := max(1, int(float64(w)*s+0.5)), max(1, int(float64(h)*s+0.5))
	x0, y0 := (res-dw)/2, (res-dh)/2
	draw.CatmullRom.Scale(dst, image.Rect(x0, y0, x0+dw, y0+dh), src, b, draw.Over, nil)
	return dst
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}

// pixel reads an NRGBA pixel as floats in 0..1.
func pixel(img *image.NRGBA, x, y int) (r, g, b, a float64) {
	o := img.PixOffset(x, y)
	p := img.Pix[o : o+4]
	return float64(p[0]) / 255, float64(p[1]) / 255, float64(p[2]) / 255, float64(p[3]) / 255
}

var _ color.Color = color.NRGBA{}

// magickSlots bound the ImageMagick processes at once.
var magickSlots = make(chan struct{}, 4)

var (
	svgWidthRE = regexp.MustCompile(`<svg[^>]*?\swidth="([\d.]+)(px)?"`)
	svgBoxRE   = regexp.MustCompile(`<svg[^>]*?viewBox="\s*[\d.eE+\-]+[\s,]+[\d.eE+\-]+[\s,]+([\d.eE+]+)[\s,]+([\d.eE+]+)`)
)

// svgDensity is the density that draws an SVG at about one and a half
// times res pixels, from the size it says it has: not a fixed one, which
// draws an icon of 1024 points at thousands of pixels a side.
func svgDensity(path string, res int) int {
	const base = 72.0 // ImageMagick's, at which a point is a pixel
	size := 0.0
	if f, err := os.Open(path); err == nil {
		head := make([]byte, 4096)
		n, _ := io.ReadFull(f, head)
		f.Close()
		head = head[:n]
		if m := svgWidthRE.FindSubmatch(head); m != nil {
			size, _ = strconv.ParseFloat(string(m[1]), 64)
		}
		if m := svgBoxRE.FindSubmatch(head); m != nil && size == 0 {
			w, _ := strconv.ParseFloat(string(m[1]), 64)
			h, _ := strconv.ParseFloat(string(m[2]), 64)
			size = math.Max(w, h)
		}
	}
	if size <= 0 {
		size = 128
	}
	d := base * 1.5 * float64(res) / size
	return int(math.Max(36, math.Min(2400, math.Round(d))))
}

package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/botyoiu852/lumio-sparkle/engine"
)

const (
	demoW, demoH = 640, 360
	demoFPS      = 30
	demoFrames   = 75 // 2.5 seconds per theme
)

// renderDemo draws every theme over a dark gradient and writes PNG frames
// named <theme>_000.png. It uses the same engine as the overlay, so what you
// see in the README is what runs on your desktop.
func renderDemo(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, th := range engine.Themes() {
		e := engine.New(2026, th)
		fr := engine.NewFrame(demoW, demoH)
		for i := 0; i < demoFrames; i++ {
			t := float64(i) / demoFPS
			x, y := demoPath(t)
			e.Step(1.0/demoFPS, x, y)
			e.Render(fr, 0, 0)
			img := composite(fr)
			name := filepath.Join(dir, fmt.Sprintf("%s_%03d.png", strings.ToLower(th.String()), i))
			f, err := os.Create(name)
			if err != nil {
				return err
			}
			if err := png.Encode(f, img); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
	return nil
}

// demoPath is a smooth looping squiggle across the frame.
func demoPath(t float64) (float64, float64) {
	p := t / 2.5 * 2 * math.Pi
	return demoW/2 + 230*math.Sin(p), demoH/2 + 100*math.Sin(2*p+0.6)
}

func composite(fr *engine.Frame) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, fr.W, fr.H))
	for y := 0; y < fr.H; y++ {
		t := float64(y) / float64(fr.H)
		br := uint8(22 + 14*t)
		bg := uint8(18 + 10*t)
		bb := uint8(42 + 26*t)
		for x := 0; x < fr.W; x++ {
			o := (y*fr.Stride + x) * 4
			a := uint16(fr.Pix[o+3])
			ia := 255 - a
			r := uint16(fr.Pix[o+2]) + uint16(br)*ia/255
			g := uint16(fr.Pix[o+1]) + uint16(bg)*ia/255
			b := uint16(fr.Pix[o+0]) + uint16(bb)*ia/255
			img.SetRGBA(x, y, color.RGBA{clampU8(r), clampU8(g), clampU8(b), 255})
		}
	}
	return img
}

func clampU8(v uint16) uint8 {
	if v > 255 {
		return 255
	}
	return uint8(v)
}

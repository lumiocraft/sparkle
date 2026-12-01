package engine

import (
	"math"
	"testing"
)

func drag(e *Engine, steps int, dx, dy float64) {
	x, y := 100.0, 100.0
	e.Step(0.016, x, y)
	for i := 0; i < steps; i++ {
		x += dx
		y += dy
		e.Step(0.016, x, y)
	}
}

func TestNoParticlesWithoutMovement(t *testing.T) {
	for _, th := range Themes() {
		e := New(1, th)
		for i := 0; i < 100; i++ {
			e.Step(0.016, 50, 50)
		}
		if e.Alive() != 0 {
			t.Fatalf("%v: %d particles for a still cursor", th, e.Alive())
		}
	}
}

func TestMovementSpawnsAndDies(t *testing.T) {
	for _, th := range Themes() {
		e := New(7, th)
		drag(e, 40, 6, 2)
		if e.Alive() == 0 {
			t.Fatalf("%v: nothing spawned", th)
		}
		for i := 0; i < 400; i++ { // 6.4 seconds, longer than any lifetime
			e.Step(0.016, 1000, 1000)
		}
		if e.Alive() != 0 {
			t.Fatalf("%v: %d particles never died", th, e.Alive())
		}
	}
}

func TestCapHolds(t *testing.T) {
	for _, th := range Themes() {
		e := New(3, th)
		x := 0.0
		e.Step(0.016, 0, 0)
		for i := 0; i < 5000; i++ {
			x += 500 // large but below teleport distance
			if x > 3000 {
				x = 0
				e.Step(0.016, 0, 0)
			}
			e.Step(0.016, x, 0)
			if e.Alive() > MaxParticles {
				t.Fatalf("%v: %d > cap", th, e.Alive())
			}
		}
	}
}

func TestTeleportDrawsNoTrail(t *testing.T) {
	e := New(5, Stardust)
	e.Step(0.016, 0, 0)
	e.Step(0.016, 5000, 5000)
	if e.Alive() != 0 {
		t.Fatalf("teleport spawned %d particles", e.Alive())
	}
	// and the engine keeps working after the jump
	drag(e, 10, 8, 0)
	if e.Alive() == 0 {
		t.Fatal("engine stopped spawning after a teleport")
	}
}

func TestSpacingIsRespected(t *testing.T) {
	e := New(9, Stardust)
	e.SetScale(1)
	e.Step(0.001, 0, 0)
	e.Step(0.001, 90, 0) // 90px / 9px spacing = 10 particles
	if e.Alive() != 10 {
		t.Fatalf("want 10 particles, got %d", e.Alive())
	}
}

func TestBadInputIsIgnored(t *testing.T) {
	e := New(2, Hearts)
	e.Step(math.NaN(), 1, 1)
	e.Step(-5, 1, 1)
	e.Step(0.016, math.NaN(), 0)
	e.Step(0.016, math.Inf(1), 0)
	e.Step(1e9, 10, 10)
	e.SetScale(math.NaN())
	e.SetScale(1000)
	e.SetTheme(Theme(99))
	if e.Theme() != Fireflies {
		t.Fatal("bad theme should fall back to Fireflies")
	}
	f := NewFrame(10, 10)
	e.Render(f, 0, 0)
}

func TestDeterministic(t *testing.T) {
	a, b := New(42, Fireflies), New(42, Fireflies)
	drag(a, 30, 5, 5)
	drag(b, 30, 5, 5)
	fa, fb := NewFrame(300, 300), NewFrame(300, 300)
	a.Render(fa, 0, 0)
	b.Render(fb, 0, 0)
	for i := range fa.Pix {
		if fa.Pix[i] != fb.Pix[i] {
			t.Fatal("same seed gave different pixels")
		}
	}
}

func TestBoundsContainEveryVisiblePixel(t *testing.T) {
	for _, th := range Themes() {
		e := New(11, th)
		drag(e, 30, 7, 3)
		x0, y0, x1, y1, ok := e.Bounds(-10000, -10000, 10000, 10000)
		if !ok {
			t.Fatalf("%v: no bounds", th)
		}
		const pad = 50
		f := NewFrame(x1-x0+2*pad, y1-y0+2*pad)
		e.Render(f, x0-pad, y0-pad)
		for y := 0; y < f.H; y++ {
			for x := 0; x < f.W; x++ {
				inside := x >= pad && x < f.W-pad && y >= pad && y < f.H-pad
				if !inside && f.Pix[(y*f.Stride+x)*4+3] != 0 {
					t.Fatalf("%v: pixel at %d,%d drawn outside Bounds", th, x, y)
				}
			}
		}
	}
}

func TestBoundsEmptyAndClamped(t *testing.T) {
	e := New(1, Ribbon)
	if _, _, _, _, ok := e.Bounds(0, 0, 100, 100); ok {
		t.Fatal("bounds for empty engine")
	}
	drag(e, 10, 3, 0)
	x0, y0, x1, y1, ok := e.Bounds(0, 0, 120, 120)
	if ok && (x0 < 0 || y0 < 0 || x1 > 120 || y1 > 120) {
		t.Fatalf("not clamped: %d %d %d %d", x0, y0, x1, y1)
	}
	if _, _, _, _, ok := e.Bounds(5000, 5000, 6000, 6000); ok {
		t.Fatal("bounds off screen should be empty")
	}
}

func TestPremultipliedAndVisible(t *testing.T) {
	for _, th := range Themes() {
		e := New(13, th)
		drag(e, 40, 6, 6)
		x0, y0, x1, y1, _ := e.Bounds(-10000, -10000, 10000, 10000)
		f := NewFrame(x1-x0, y1-y0)
		e.Render(f, x0, y0)
		lit := 0
		for i := 0; i < len(f.Pix); i += 4 {
			a := f.Pix[i+3]
			if f.Pix[i] > a || f.Pix[i+1] > a || f.Pix[i+2] > a {
				t.Fatalf("%v: not premultiplied at byte %d", th, i)
			}
			if a > 40 {
				lit++
			}
		}
		if lit < 30 {
			t.Fatalf("%v: only %d visible pixels", th, lit)
		}
	}
}

func TestRenderRespectsStride(t *testing.T) {
	e := New(21, Stardust)
	drag(e, 20, 6, 0)
	big := &Frame{W: 60, H: 60, Stride: 200, Pix: make([]byte, 200*60*4)}
	e.Render(big, 80, 80)
	for y := 0; y < 60; y++ {
		for x := 60; x < 200; x++ {
			if big.Pix[(y*200+x)*4+3] != 0 {
				t.Fatal("wrote past the visible width")
			}
		}
	}
}

func TestRenderShortBufferDoesNotPanic(t *testing.T) {
	e := New(1, Fireflies)
	drag(e, 10, 5, 5)
	e.Render(&Frame{W: 100, H: 100, Stride: 100, Pix: make([]byte, 10)}, 0, 0)
	e.Render(nil, 0, 0)
	e.Render(&Frame{}, 0, 0)
}

func TestParseTheme(t *testing.T) {
	if th, ok := ParseTheme("hEaRtS"); !ok || th != Hearts {
		t.Fatal("case insensitive parse failed")
	}
	if _, ok := ParseTheme("nope"); ok {
		t.Fatal("unknown theme accepted")
	}
	for _, th := range Themes() {
		if got, ok := ParseTheme(th.String()); !ok || got != th {
			t.Fatalf("round trip failed for %v", th)
		}
	}
}

func TestClearResets(t *testing.T) {
	e := New(1, Hearts)
	drag(e, 10, 10, 0)
	e.Clear()
	if e.Alive() != 0 {
		t.Fatal("not cleared")
	}
	e.Step(0.016, 5000, 5000) // must not draw a trail from the old position
	if e.Alive() != 0 {
		t.Fatal("trail from stale position")
	}
}

func BenchmarkStepRender(b *testing.B) {
	e := New(1, Fireflies)
	f := NewFrame(600, 600)
	x := 100.0
	for i := 0; i < b.N; i++ {
		x += 8
		if x > 900 {
			x = 100
			e.Clear()
		}
		e.Step(0.016, x, 300+math.Sin(x/40)*100)
		e.Render(f, 0, 0)
	}
}

func particleHue(r, g, b float64) (hue, sat float64) {
	mx, mn := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	d := mx - mn
	if d == 0 {
		return 0, 0
	}
	var h float64
	switch mx {
	case r:
		h = math.Mod((g-b)/d, 6)
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h *= 60
	if h < 0 {
		h += 360
	}
	return h, d / mx
}

func TestNoColdHuesInAnyTheme(t *testing.T) {
	for _, th := range Themes() {
		e := New(7, th)
		// run long enough for the Ribbon to cover its whole colour range
		for i := 0; i < 600; i++ {
			e.Step(0.016, 100+float64(i)*3, 100+float64(i%7))
			for j := 0; j < e.n; j++ {
				p := &e.ps[j]
				h, s := particleHue(p.r, p.g, p.b)
				if s > 0.1 && h >= 160 && h <= 305 {
					t.Fatalf("theme %v spawned a particle with hue %.0f, inside the banned cold range", th, h)
				}
			}
		}
	}
}

func TestOldRainbowNameStillLoads(t *testing.T) {
	if th, ok := ParseTheme("rainbow"); !ok || th != Ribbon {
		t.Fatal("a saved theme named Rainbow should load as Ribbon")
	}
}

func TestShapesHaveNoHaloOrShine(t *testing.T) {
	for _, th := range Themes() {
		shape := New(1, th).shapeFor(th)
		for u := -2.5; u <= 2.5; u += 0.05 {
			for v := -2.5; v <= 2.5; v += 0.05 {
				if _, white := shape(u, v); white != 0 {
					t.Fatalf("theme %v mixes toward white at %.2f,%.2f: that is a highlight", th, u, v)
				}
			}
		}
		if cov, _ := shape(2.4, 0); cov != 0 {
			t.Fatalf("theme %v draws outside its shape (a halo)", th)
		}
	}
}

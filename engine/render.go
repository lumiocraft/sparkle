package engine

import "math"

// Frame is a premultiplied BGRA pixel buffer (the layout Windows layered
// windows want). Stride is the length of one row in pixels, so a Frame can be a
// window into a bigger buffer.
type Frame struct {
	W, H   int
	Stride int
	Pix    []byte
}

// NewFrame allocates a w by h frame.
func NewFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, Stride: w, Pix: make([]byte, w*h*4)}
}

// Clear zeroes the visible W by H area.
func (f *Frame) Clear() {
	for y := 0; y < f.H; y++ {
		row := f.Pix[y*f.Stride*4 : y*f.Stride*4+f.W*4]
		for i := range row {
			row[i] = 0
		}
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func smooth(e0, e1, x float64) float64 {
	t := clamp01((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

// Render draws every particle into f. (ox, oy) is the screen position of the
// frame's top left pixel. f is cleared first.
func (e *Engine) Render(f *Frame, ox, oy int) {
	if f == nil || f.W <= 0 || f.H <= 0 || len(f.Pix) < ((f.H-1)*f.Stride+f.W)*4 {
		return
	}
	f.Clear()
	for i := 0; i < e.n; i++ {
		e.drawParticle(f, ox, oy, &e.ps[i])
	}
}

func (e *Engine) lifeAlpha(p *particle) float64 {
	t := p.age / p.life
	a := 1.0
	switch {
	case t < 0.12:
		a = t / 0.12
	case t > 0.55:
		a = 1 - (t-0.55)/0.45
	}
	if p.twinkles {
		a *= 0.65 + 0.35*math.Sin(e.clock*9+p.phase*3)
	}
	return clamp01(a)
}

type shapeFn func(u, v float64) (cov, white float64)

func (e *Engine) shapeFor(theme Theme) shapeFn {
	switch theme {
	case Stardust:
		return starShape
	case Hearts:
		return heartShape
	case Bubbles:
		return bubbleShape
	default:
		return glowShape
	}
}

// All shape functions take coordinates in units of the particle radius and
// return coverage (0..1) and how much to mix toward white (0..1).
func glowShape(u, v float64) (float64, float64) {
	d := math.Sqrt(u*u + v*v)
	if d >= 2.4 {
		return 0, 0
	}
	halo := math.Exp(-d * d * 1.6)
	core := smooth(0.7, 0.0, d)
	return clamp01(halo*0.75 + core*0.5), core * 0.85
}

func starShape(u, v float64) (float64, float64) {
	au, av := math.Abs(u), math.Abs(v)
	d := math.Sqrt(u*u + v*v)
	if d >= 2.4 {
		return 0, 0
	}
	f := math.Sqrt(au) + math.Sqrt(av)
	body := smooth(1.15, 0.85, f)
	halo := math.Exp(-d*d*2.2) * 0.35
	return clamp01(body + halo), body * smooth(0.9, 0.2, d) * 0.7
}

// heartShape uses a signed distance function for a heart (tip at the bottom).
func heartShape(u, v float64) (float64, float64) {
	x := math.Abs(u * 0.62)
	y := 0.55 - v*0.62
	if x > 0.8 || y < -0.2 || y > 1.3 {
		return 0, 0
	}
	var d float64
	if y+x > 1 {
		d = math.Hypot(x-0.25, y-0.75) - math.Sqrt2/4
	} else {
		a := x*x + (y-1)*(y-1)
		t := 0.5 * math.Max(x+y, 0)
		b := (x-t)*(x-t) + (y-t)*(y-t)
		d = math.Sqrt(math.Min(a, b))
		if x-y < 0 { // sign: inside the heart is negative
			d = -d
		}
	}
	body := smooth(0.045, -0.045, d)
	shine := smooth(0.45, 0.0, math.Hypot(u+0.4, v+0.4))
	return body, shine * 0.7 * body
}

func bubbleShape(u, v float64) (float64, float64) {
	d := math.Sqrt(u*u + v*v)
	if d >= 1.5 {
		return 0, 0
	}
	ring := smooth(0.18, 0.0, math.Abs(d-0.88)) * 0.85
	fill := smooth(0.9, 0.0, d) * 0.1
	shine := smooth(0.22, 0.0, math.Hypot(u+0.42, v+0.42)) * 0.9
	return clamp01(ring + fill + shine), clamp01(shine + ring*0.35)
}

func (e *Engine) drawParticle(f *Frame, ox, oy int, p *particle) {
	r := p.radius()
	if r <= 0.01 {
		return
	}
	alpha := e.lifeAlpha(p)
	if alpha <= 0 {
		return
	}
	shape := e.shapeFor(e.theme)
	reach := r * 2.5
	px0 := int(math.Floor(p.x-reach)) - ox
	py0 := int(math.Floor(p.y-reach)) - oy
	px1 := int(math.Ceil(p.x+reach)) - ox
	py1 := int(math.Ceil(p.y+reach)) - oy
	if px0 < 0 {
		px0 = 0
	}
	if py0 < 0 {
		py0 = 0
	}
	if px1 > f.W {
		px1 = f.W
	}
	if py1 > f.H {
		py1 = f.H
	}
	sin, cos := math.Sin(-p.rot), math.Cos(-p.rot)
	inv := 1 / r
	for y := py0; y < py1; y++ {
		dy := (float64(y+oy) + 0.5 - p.y) * inv
		row := f.Pix[y*f.Stride*4:]
		for x := px0; x < px1; x++ {
			dx := (float64(x+ox) + 0.5 - p.x) * inv
			u, v := dx, dy
			if p.rot != 0 {
				u, v = dx*cos-dy*sin, dx*sin+dy*cos
			}
			cov, white := shape(u, v)
			a := cov * alpha
			if a <= 0.003 {
				continue
			}
			cr := p.r + (1-p.r)*white
			cg := p.g + (1-p.g)*white
			cb := p.b + (1-p.b)*white
			o := x * 4
			ia := 1 - a
			row[o+0] = toByte(float64(row[o+0])/255*ia + cb*a)
			row[o+1] = toByte(float64(row[o+1])/255*ia + cg*a)
			row[o+2] = toByte(float64(row[o+2])/255*ia + cr*a)
			row[o+3] = toByte(float64(row[o+3])/255*ia + a)
			// keep the premultiplied invariant (colour <= alpha) despite rounding
			for c := 0; c < 3; c++ {
				if row[o+c] > row[o+3] {
					row[o+c] = row[o+3]
				}
			}
		}
	}
}

func toByte(v float64) byte {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 255
	}
	return byte(v*255 + 0.5)
}

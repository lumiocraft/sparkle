// Package engine is the tiny particle engine behind Lumio Sparkle.
//
// It has no dependencies, no global state and no operating system code, so it
// runs (and is tested) on every platform. The Windows overlay in
// cmd/lumio-sparkle only moves the cursor in and copies pixels out.
package engine

import "math"

// MaxParticles is the hard cap on live particles. It keeps CPU and RAM flat
// no matter how fast the mouse moves.
const MaxParticles = 320

// teleportDistance is the cursor jump (in pixels) treated as a teleport
// (monitor switch, remote desktop, touch) rather than a swipe. No trail is
// drawn across a teleport.
const teleportDistance = 700

// maxSpawnPerStep bounds work done for one Step call.
const maxSpawnPerStep = 14

// Theme picks the look of the trail.
type Theme int

// The built in themes.
const (
	Fireflies Theme = iota
	Stardust
	Hearts
	Bubbles
	Ribbon
	numThemes
)

var themeNames = [...]string{"Fireflies", "Stardust", "Hearts", "Bubbles", "Ribbon"}

// Themes returns every theme in menu order.
func Themes() []Theme {
	out := make([]Theme, 0, int(numThemes))
	for t := Theme(0); t < numThemes; t++ {
		out = append(out, t)
	}
	return out
}

// String returns the display name of a theme.
func (t Theme) String() string {
	if t < 0 || t >= numThemes {
		return "Unknown"
	}
	return themeNames[t]
}

// ParseTheme finds a theme by name, ignoring case. ok is false when the name is unknown.
func ParseTheme(name string) (Theme, bool) {
	if equalFold(name, "Rainbow") { // the old name of Ribbon, kept so saved settings still load
		return Ribbon, true
	}
	for t := Theme(0); t < numThemes; t++ {
		if equalFold(themeNames[t], name) {
			return t, true
		}
	}
	return Fireflies, false
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

type particle struct {
	x, y     float64
	vx, vy   float64
	age      float64
	life     float64
	size     float64 // radius in pixels at full size
	rot      float64
	spin     float64
	phase    float64
	r, g, b  float64 // 0..1 colour
	wobble   float64
	gravity  float64
	damping  float64
	shrinks  bool
	twinkles bool
}

// Engine owns the particles and the spawn state. It is not safe for concurrent use.
type Engine struct {
	theme    Theme
	ps       [MaxParticles]particle
	n        int
	rng      uint64
	lastX    float64
	lastY    float64
	haveLast bool
	acc      float64
	clock    float64
	scale    float64
}

// New returns an engine with the given random seed and theme.
func New(seed uint64, theme Theme) *Engine {
	if seed == 0 {
		seed = 0x9E3779B97F4A7C15
	}
	e := &Engine{rng: seed, scale: 1}
	e.SetTheme(theme)
	return e
}

// SetTheme switches the theme. Particles already on screen finish with their old look.
func (e *Engine) SetTheme(t Theme) {
	if t < 0 || t >= numThemes {
		t = Fireflies
	}
	e.theme = t
}

// Theme returns the active theme.
func (e *Engine) Theme() Theme { return e.theme }

// SetScale sets a size multiplier (for high DPI screens). Values are clamped to 0.5..4.
func (e *Engine) SetScale(s float64) {
	if math.IsNaN(s) {
		s = 1
	}
	e.scale = math.Min(4, math.Max(0.5, s))
}

// Alive returns the number of live particles.
func (e *Engine) Alive() int { return e.n }

// Clear removes every particle and forgets the last cursor position.
func (e *Engine) Clear() {
	e.n = 0
	e.haveLast = false
	e.acc = 0
}

func (e *Engine) rand() float64 {
	// xorshift64*
	e.rng ^= e.rng >> 12
	e.rng ^= e.rng << 25
	e.rng ^= e.rng >> 27
	v := e.rng * 2685821657736338717
	return float64(v>>11) / float64(1<<53)
}

func (e *Engine) rangef(lo, hi float64) float64 { return lo + (hi-lo)*e.rand() }

// Step advances time by dt seconds and tells the engine where the cursor is.
// Particles are emitted along the path since the previous call.
func (e *Engine) Step(dt, cx, cy float64) {
	if dt < 0 || math.IsNaN(dt) {
		dt = 0
	}
	if dt > 0.1 { // after a stall (sleep, debugger) do not jump ahead
		dt = 0.1
	}
	e.clock += dt
	e.advance(dt)
	if math.IsNaN(cx) || math.IsNaN(cy) || math.IsInf(cx, 0) || math.IsInf(cy, 0) {
		return
	}
	if !e.haveLast {
		e.lastX, e.lastY, e.haveLast = cx, cy, true
		return
	}
	dx, dy := cx-e.lastX, cy-e.lastY
	dist := math.Hypot(dx, dy)
	if dist > teleportDistance {
		e.lastX, e.lastY, e.acc = cx, cy, 0
		return
	}
	if dist == 0 {
		return
	}
	spacing := e.spacing()
	ux, uy := dx/dist, dy/dist
	px, py := e.lastX, e.lastY
	remain := dist
	spawned := 0
	for e.acc+remain >= spacing && spawned < maxSpawnPerStep {
		adv := spacing - e.acc
		px += ux * adv
		py += uy * adv
		remain -= adv
		e.acc = 0
		e.spawn(px, py, ux, uy)
		spawned++
	}
	if spawned == maxSpawnPerStep {
		e.acc = 0
	} else {
		e.acc += remain
	}
	e.lastX, e.lastY = cx, cy
}

func (e *Engine) spacing() float64 {
	s := 9.0
	switch e.theme {
	case Ribbon:
		s = 4
	case Bubbles:
		s = 22
	case Hearts:
		s = 20
	case Fireflies:
		s = 12
	}
	return s * e.scale
}

func (e *Engine) advance(dt float64) {
	i := 0
	for i < e.n {
		p := &e.ps[i]
		p.age += dt
		if p.age >= p.life {
			e.ps[i] = e.ps[e.n-1]
			e.n--
			continue
		}
		if p.damping > 0 {
			k := math.Exp(-p.damping * dt)
			p.vx *= k
			p.vy *= k
		}
		p.vy += p.gravity * dt
		sway := 0.0
		if p.wobble != 0 {
			sway = math.Sin(e.clock*4+p.phase) * p.wobble
		}
		p.x += (p.vx + sway) * dt
		p.y += p.vy * dt
		p.rot += p.spin * dt
		i++
	}
}

func hsv(h, s, v float64) (float64, float64, float64) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	c := v * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := v - c
	var r, g, b float64
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

// warm hues in degrees: coral, peach, butter, rose, sand, lime
var pastel = [...]float64{12, 28, 50, 340, 38, 85}

func (e *Engine) spawn(x, y, ux, uy float64) {
	if e.n >= MaxParticles {
		// drop the oldest-looking particle (index 0 is arbitrary but cheap and bounded)
		e.ps[0] = e.ps[e.n-1]
		e.n--
	}
	s := e.scale
	p := particle{x: x, y: y, phase: e.rand() * 6.2832}
	switch e.theme {
	case Fireflies:
		p.life = e.rangef(1.1, 2.1)
		p.size = e.rangef(3.5, 6.5) * s
		p.vx, p.vy = e.rangef(-14, 14)*s, e.rangef(-20, 6)*s
		p.wobble = 12 * s
		p.damping = 0.8
		p.twinkles = true
		p.r, p.g, p.b = hsv(e.rangef(45, 78), e.rangef(0.55, 0.85), 1)
	case Stardust:
		p.life = e.rangef(0.8, 1.5)
		p.size = e.rangef(4, 8) * s
		p.vx, p.vy = e.rangef(-25, 25)*s-ux*10*s, e.rangef(-10, 20)*s
		p.gravity = 55 * s
		p.rot = e.rand() * 6.2832
		p.spin = e.rangef(-4, 4)
		p.shrinks = true
		p.r, p.g, p.b = hsv(pastel[int(e.rand()*float64(len(pastel)))%len(pastel)]+e.rangef(-8, 8), 0.45, 1)
	case Hearts:
		p.life = e.rangef(1.2, 1.9)
		p.size = e.rangef(6, 10) * s
		p.vx, p.vy = e.rangef(-12, 12)*s, e.rangef(-48, -26)*s
		p.wobble = 16 * s
		p.shrinks = true
		p.r, p.g, p.b = hsv(e.rangef(330, 357), e.rangef(0.5, 0.75), 1)
	case Bubbles:
		p.life = e.rangef(1.4, 2.3)
		p.size = e.rangef(6, 13) * s
		p.vx, p.vy = e.rangef(-10, 10)*s, e.rangef(-42, -20)*s
		p.wobble = 10 * s
		p.r, p.g, p.b = hsv(e.rangef(25, 50), 0.35, 1)
	default: // Ribbon
		p.life = e.rangef(0.55, 0.85)
		p.size = 6.5 * s
		p.shrinks = true
		// a ribbon that slides between red, orange, yellow and green
		p.r, p.g, p.b = hsv(60+60*math.Sin(e.clock*2.4), 0.75, 1)
	}
	e.ps[e.n] = p
	e.n++
}

// radius is the drawn radius of p right now, including a little padding around the shape.
func (p *particle) radius() float64 {
	r := p.size
	if p.shrinks {
		f := 1 - p.age/p.life
		r *= 0.35 + 0.65*f
	}
	return r
}

// Bounds returns the pixel box that holds every particle, clamped to the
// given limits. ok is false when there is nothing to draw.
func (e *Engine) Bounds(minX, minY, maxX, maxY int) (x0, y0, x1, y1 int, ok bool) {
	if e.n == 0 {
		return 0, 0, 0, 0, false
	}
	fx0, fy0 := math.Inf(1), math.Inf(1)
	fx1, fy1 := math.Inf(-1), math.Inf(-1)
	for i := 0; i < e.n; i++ {
		p := &e.ps[i]
		pad := p.radius()*2.6 + 2
		fx0 = math.Min(fx0, p.x-pad)
		fy0 = math.Min(fy0, p.y-pad)
		fx1 = math.Max(fx1, p.x+pad)
		fy1 = math.Max(fy1, p.y+pad)
	}
	x0, y0 = int(math.Floor(fx0)), int(math.Floor(fy0))
	x1, y1 = int(math.Ceil(fx1)), int(math.Ceil(fy1))
	if x0 < minX {
		x0 = minX
	}
	if y0 < minY {
		y0 = minY
	}
	if x1 > maxX {
		x1 = maxX
	}
	if y1 > maxY {
		y1 = maxY
	}
	if x1 <= x0 || y1 <= y0 {
		return 0, 0, 0, 0, false
	}
	return x0, y0, x1, y1, true
}

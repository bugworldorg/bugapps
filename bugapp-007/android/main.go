// BUGAPP-007 — Licence 007 to Crawl.
// Agent Beetle, licence 007, must sneak past the guard ants and their
// sweeping searchlights, steal the Pollen Codes from the vault, and
// reach the extraction leaf. Tap or drag to crawl; bushes hide you.
// Bugs are free !!!
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"os"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/font/gofont"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// guard patrols between two points, vision cone along its heading.
type guard struct {
	ax, ay, bx, by float32 // patrol endpoints
	t              float64 // 0..1 along the patrol
	dir            float64
	speed          float64 // patrol lengths per second
	x, y           float32
	heading        float64
}

func (gd *guard) update(dt float64) {
	gd.t += gd.dir * gd.speed * dt
	if gd.t > 1 {
		gd.t, gd.dir = 1, -1
	}
	if gd.t < 0 {
		gd.t, gd.dir = 0, 1
	}
	gd.x = gd.ax + (gd.bx-gd.ax)*float32(gd.t)
	gd.y = gd.ay + (gd.by-gd.ay)*float32(gd.t)
	dx, dy := float64(gd.bx-gd.ax)*gd.dir, float64(gd.by-gd.ay)*gd.dir
	gd.heading = math.Atan2(dy, dx)
}

// searchlight sweeps a cone back and forth from a fixed post.
type searchlight struct {
	x, y  float32
	base  float64 // centre angle
	sweep float64 // half-angle of the swing
	rate  float64
	phase float64
	angle float64
}

func (s *searchlight) update(elapsed float64) {
	s.angle = s.base + s.sweep*math.Sin(elapsed*s.rate+s.phase)
}

type bush struct{ x, y, r float32 }

var bushes = []bush{
	{0.22, 0.72, 0.085}, {0.45, 0.42, 0.09}, {0.70, 0.68, 0.085},
	{0.30, 0.18, 0.08}, {0.78, 0.30, 0.08},
}

const (
	vaultX, vaultY = 0.86, 0.12
	exitX, exitY   = 0.88, 0.88
	startX, startY = 0.10, 0.90
	coneLen        = 0.34 // how far a guard/searchlight sees
	coneHalf       = 0.42 // half-angle of a vision cone, radians
)

type game struct {
	x, y     float32
	heading  float64
	tx, ty   float32
	hasTgt   bool
	moving   bool
	hidden   bool
	level    int
	score    int
	lives    int
	hasCodes bool
	alarm    float64 // 0..1 detection meter
	caught   float64 // seconds left showing "spotted" freeze
	elapsed  float64 // mission clock for this level
	paused   bool
	over     bool
	guards   []guard
	lights   []searchlight
	rng      *rand.Rand
	last     time.Time
	msg      string
}

func newGame() *game {
	g := &game{
		level: 1, lives: 3,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		msg: "Agent 007: steal the Pollen Codes from the vault, top right!",
	}
	g.setupLevel()
	return g
}

func (g *game) setupLevel() {
	g.x, g.y = startX, startY
	g.heading = -math.Pi / 2
	g.hasTgt, g.hasCodes = false, false
	g.alarm, g.elapsed, g.caught = 0, 0, 0
	sp := 0.10 + float64(g.level-1)*0.022 // guards hurry up each mission
	g.guards = []guard{
		{ax: 0.18, ay: 0.45, bx: 0.62, by: 0.45, t: 0.2, dir: 1, speed: sp},
		{ax: 0.62, ay: 0.78, bx: 0.62, by: 0.20, t: 0.7, dir: -1, speed: sp * 0.9},
	}
	if g.level >= 2 {
		g.guards = append(g.guards, guard{
			ax: 0.15, ay: 0.15, bx: 0.70, by: 0.15, t: 0.5, dir: 1, speed: sp})
	}
	if g.level >= 3 {
		g.guards = append(g.guards, guard{
			ax: 0.30, ay: 0.88, bx: 0.85, by: 0.60, t: 0.3, dir: 1, speed: sp * 1.05})
	}
	rate := 0.55 + float64(g.level-1)*0.12
	g.lights = []searchlight{
		{x: 0.50, y: 0.06, base: math.Pi / 2, sweep: 0.85, rate: rate, phase: 0},
		{x: 0.06, y: 0.50, base: 0, sweep: 0.80, rate: rate * 0.85, phase: 2.1},
	}
	if g.level >= 2 {
		g.lights = append(g.lights, searchlight{
			x: 0.94, y: 0.50, base: math.Pi, sweep: 0.75, rate: rate, phase: 4.0})
	}
	for i := range g.guards {
		g.guards[i].update(0)
	}
}

func (g *game) reset() { *g = *newGame() }

func angleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2*math.Pi)
	if d < 0 {
		d += 2 * math.Pi
	}
	return d - math.Pi
}

func dist(x1, y1, x2, y2 float32) float64 {
	return math.Hypot(float64(x1-x2), float64(y1-y2))
}

// seenBy reports whether the spy is inside a cone from (x,y) facing ang.
func (g *game) seenBy(x, y float32, ang float64) bool {
	d := dist(g.x, g.y, x, y)
	if d > coneLen || d < 0.001 {
		return d <= 0.045 // point-blank is seen whatever the angle
	}
	to := math.Atan2(float64(g.y-y), float64(g.x-x))
	return math.Abs(angleDiff(to, ang)) < coneHalf
}

func (g *game) step(now time.Time) {
	if g.last.IsZero() {
		g.last = now
		return
	}
	dt := now.Sub(g.last).Seconds()
	g.last = now
	if dt > 0.1 {
		dt = 0.1
	}
	if g.paused || g.over {
		return
	}
	g.elapsed += dt
	for i := range g.guards {
		g.guards[i].update(dt)
	}
	for i := range g.lights {
		g.lights[i].update(g.elapsed)
	}

	if g.caught > 0 {
		g.caught -= dt
		if g.caught <= 0 {
			if g.lives <= 0 {
				g.over = true
				g.msg = fmt.Sprintf("Mission failed on level %d. Final score %d. Tap Reset, 007.",
					g.level, g.score)
			} else {
				g.setupLevel()
				g.msg = fmt.Sprintf("Shaken off the guards! %d lives left — try again, 007.", g.lives)
			}
		}
		return
	}

	// crawl toward the touch point
	g.moving = false
	if g.hasTgt {
		d := dist(g.x, g.y, g.tx, g.ty)
		if d < 0.010 {
			g.hasTgt = false
		} else {
			want := math.Atan2(float64(g.ty-g.y), float64(g.tx-g.x))
			turn := angleDiff(want, g.heading)
			maxTurn := 6.0 * dt
			if turn > maxTurn {
				turn = maxTurn
			} else if turn < -maxTurn {
				turn = -maxTurn
			}
			g.heading += turn
			step := 0.30 * dt // a spy beetle scuttles
			if step > d {
				step = d
			}
			g.x += float32(math.Cos(g.heading) * step)
			g.y += float32(math.Sin(g.heading) * step)
			g.moving = true
		}
	}
	g.x = clamp(g.x, 0.035, 0.965)
	g.y = clamp(g.y, 0.045, 0.965)

	// cover: inside a bush the cones cannot pick you out
	g.hidden = false
	for _, b := range bushes {
		if dist(g.x, g.y, b.x, b.y) < float64(b.r) {
			g.hidden = true
		}
	}
	seen := false
	if !g.hidden {
		for _, gd := range g.guards {
			if g.seenBy(gd.x, gd.y, gd.heading) {
				seen = true
			}
		}
		for _, s := range g.lights {
			if g.seenBy(s.x, s.y, s.angle) {
				seen = true
			}
		}
	} else {
		// a guard bumping into your bush still notices
		for _, gd := range g.guards {
			if dist(g.x, g.y, gd.x, gd.y) < 0.05 {
				seen = true
			}
		}
	}
	if seen {
		g.alarm += dt * 0.85 // about 1.2s in the open before capture
		if g.alarm >= 1 {
			g.alarm = 1
			g.lives--
			g.caught = 1.6
			g.msg = "Spotted! The guard ants have you, 007!"
			return
		}
	} else {
		g.alarm -= dt * 0.45
		if g.alarm < 0 {
			g.alarm = 0
		}
	}

	// objectives
	if !g.hasCodes && dist(g.x, g.y, vaultX, vaultY) < 0.075 {
		g.hasCodes = true
		g.score += 250
		g.msg = "Pollen Codes stolen! +250. Now reach the extraction leaf, bottom right!"
		for i := range g.guards { // the hive is alerted
			g.guards[i].speed *= 1.25
		}
	}
	if g.hasCodes && dist(g.x, g.y, exitX, exitY) < 0.08 {
		bonus := 500 - int(g.elapsed)*5
		if bonus < 100 {
			bonus = 100
		}
		g.score += bonus
		g.level++
		g.setupLevel()
		g.msg = fmt.Sprintf("Escaped! +%d. Mission %d: more guards, faster lights. Go, 007!",
			bonus, g.level)
	}
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-007"))
		if err := run(w); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

func run(w *app.Window) error {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	g := newGame()
	var pauseBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.step(e.Now)
			if pauseBtn.Clicked(gtx) {
				g.paused = !g.paused
			}
			if resetBtn.Clicked(gtx) {
				g.reset()
			}
			layoutApp(gtx, th, g, &pauseBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol = color.NRGBA{16, 20, 34, 255} // midnight blue
	cream = color.NRGBA{245, 240, 220, 255}
	gold  = color.NRGBA{230, 190, 80, 255}
	dark  = color.NRGBA{20, 18, 14, 255}
	red   = color.NRGBA{220, 70, 60, 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	pauseBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-007")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "Licence 007 to Crawl")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(th, "Bugs are free !!!")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						objective := "Objective: steal the Pollen Codes"
						if g.hasCodes {
							objective = "Objective: reach the extraction leaf"
						}
						lives := ""
						for i := 0; i < g.lives; i++ {
							lives += "●"
						}
						l := material.H6(th, fmt.Sprintf("Mission %d · %d pts · lives %s",
							g.level, g.score, lives))
						l.Color, l.Alignment = cream, text.Middle
						d := l.Layout(gtx)
						_ = objective
						return d
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						objective := "Objective: steal the Pollen Codes (vault, top right)"
						if g.hasCodes {
							objective = "Objective: extraction leaf (bottom right) — run, 007!"
						}
						l := material.Body1(th, objective)
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					// detection meter
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						size := image.Pt(gtx.Constraints.Max.X, gtx.Dp(unit.Dp(14)))
						paint.FillShape(gtx.Ops, color.NRGBA{50, 56, 76, 255},
							clip.RRect{Rect: image.Rectangle{Max: size},
								SE: 7, SW: 7, NE: 7, NW: 7}.Op(gtx.Ops))
						if g.alarm > 0 {
							w := int(float32(size.X) * float32(g.alarm))
							c := gold
							if g.alarm > 0.65 {
								c = red
							}
							paint.FillShape(gtx.Ops, c,
								clip.RRect{Rect: image.Rectangle{
									Max: image.Pt(w, size.Y)},
									SE: 7, SW: 7, NE: 7, NW: 7}.Op(gtx.Ops))
						}
						return layout.Dimensions{Size: size}
					}),
				)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				area := clip.RRect{Rect: image.Rectangle{Max: size},
					SE: 24, SW: 24, NE: 24, NW: 24}.Push(gtx.Ops)
				event.Op(gtx.Ops, g)
				for {
					ev, ok := gtx.Event(pointer.Filter{
						Target: g,
						Kinds:  pointer.Press | pointer.Drag | pointer.Release,
					})
					if !ok {
						break
					}
					if pe, isPtr := ev.(pointer.Event); isPtr &&
						(pe.Kind == pointer.Press || pe.Kind == pointer.Drag) {
						g.tx = pe.Position.X / float32(size.X)
						g.ty = pe.Position.Y / float32(size.Y)
						g.hasTgt = true
						g.paused = false
					}
				}
				drawCompound(gtx, th, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				msg := g.msg
				if g.paused {
					msg = "Paused — tap the compound to crawl on."
				} else if g.hidden && g.caught <= 0 && !g.over {
					msg = "Hidden in the bush. Wait for the cone to pass…"
				}
				l := material.Body1(th, msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				pauseLabel := "Pause"
				if g.paused {
					pauseLabel = "Crawl on"
				}
				btn := func(c *widget.Clickable, label string) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background, b.Color = gold, dark
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(17)
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, b.Layout)
					})
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(pauseBtn, pauseLabel), btn(resetBtn, "Reset mission"))
			}),
		)
	})
}

func ellipse(gtx layout.Context, cx, cy, rx, ry float32, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Ellipse{
		Min: image.Pt(int(cx-rx), int(cy-ry)),
		Max: image.Pt(int(cx+rx), int(cy+ry)),
	}.Op(gtx.Ops))
}

func rect(gtx layout.Context, x0, y0, x1, y1 float32, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Rect{
		Min: image.Pt(int(x0), int(y0)), Max: image.Pt(int(x1), int(y1)),
	}.Op())
}

func poly(gtx layout.Context, pts []f32.Point, c color.NRGBA) {
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(pts[0])
	for _, pt := range pts[1:] {
		p.LineTo(pt)
	}
	p.Close()
	paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
}

func stroke(gtx layout.Context, pts []f32.Point, width float32, c color.NRGBA) {
	if len(pts) < 2 {
		return
	}
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(pts[0])
	for _, pt := range pts[1:] {
		p.LineTo(pt)
	}
	paint.FillShape(gtx.Ops, c, clip.Stroke{Path: p.End(), Width: width}.Op())
}

func sign(gtx layout.Context, th *material.Theme, s string, cx, cy float32,
	size unit.Sp, c color.NRGBA) {
	w := gtx.Dp(unit.Dp(170))
	h := gtx.Dp(unit.Dp(24))
	defer op.Offset(image.Pt(int(cx)-w/2, int(cy)-h/2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(w, h))
	l := material.Label(th, size, s)
	l.Color, l.Alignment = c, text.Middle
	l.MaxLines = 1
	l.Layout(gtx)
}

// cone draws a translucent vision wedge from (x,y) facing ang.
func cone(gtx layout.Context, x, y float32, ang float64, W, H, u float32, c color.NRGBA) {
	pts := []f32.Point{{x * W, y * H}}
	steps := 14
	for i := 0; i <= steps; i++ {
		a := ang - coneHalf + 2*coneHalf*float64(i)/float64(steps)
		pts = append(pts, f32.Pt(
			(x+float32(math.Cos(a)*coneLen))*W,
			(y+float32(math.Sin(a)*coneLen))*H))
	}
	poly(gtx, pts, c)
	_ = u
}

func drawCompound(gtx layout.Context, th *material.Theme, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000

	// night compound: dark lawn bands, gravel paths, stars, moon
	bands := []color.NRGBA{{24, 42, 38, 255}, {21, 38, 34, 255},
		{24, 42, 38, 255}, {21, 38, 34, 255}, {24, 42, 38, 255}, {21, 38, 34, 255}}
	for i, c := range bands {
		rect(gtx, 0, H*float32(i)/6, W, H*float32(i+1)/6+1, c)
	}
	for _, s := range []f32.Point{{0.12, 0.06}, {0.35, 0.04}, {0.62, 0.08},
		{0.20, 0.30}, {0.90, 0.62}, {0.08, 0.66}} {
		ellipse(gtx, s.X*W, s.Y*H, 1.8*u, 1.8*u, color.NRGBA{255, 250, 220, 170})
	}
	mr := 18 * u
	ellipse(gtx, W*0.08, H*0.08, mr, mr, color.NRGBA{245, 238, 205, 255})
	ellipse(gtx, W*0.08-mr*0.45, H*0.08-mr*0.2, mr*0.85, mr*0.85, bands[0])
	// patrol routes worn into the grass
	for _, gd := range g.guards {
		stroke(gtx, []f32.Point{{gd.ax * W, gd.ay * H}, {gd.bx * W, gd.by * H}},
			7*u, color.NRGBA{52, 62, 50, 255})
	}

	// vision cones first, so bugs stand out on top of the light
	coneCol := color.NRGBA{255, 230, 140, 62}
	if g.alarm > 0.05 {
		coneCol = color.NRGBA{255, 150, 90, 95}
	}
	for _, gd := range g.guards {
		cone(gtx, gd.x, gd.y, gd.heading, W, H, u, coneCol)
	}
	for _, s := range g.lights {
		cone(gtx, s.x, s.y, s.angle, W, H, u, color.NRGBA{255, 240, 170, 78})
	}

	drawVault(gtx, th, g, W, H, u, now)
	drawExtraction(gtx, th, g, W, H, u, now)
	for _, s := range g.lights {
		drawSearchlight(gtx, s, W, H, u)
	}
	// bushes (cover) — drawn over cones, under the spy's head poking out
	for _, b := range bushes {
		drawBush(gtx, b, W, H, u)
	}
	for _, gd := range g.guards {
		drawGuard(gtx, gd, W, H, u, now)
	}
	drawSpy(gtx, g, W, H, u, now)
	if g.hidden && g.caught <= 0 {
		sign(gtx, th, "hidden", g.x*W, g.y*H-34*u, unit.Sp(13),
			color.NRGBA{170, 230, 170, 255})
	}
	if g.caught > 0 {
		rect(gtx, 0, 0, W, H, color.NRGBA{120, 20, 16, 110})
		sign(gtx, th, "SPOTTED!", W/2, H*0.45, unit.Sp(34), cream)
	}
	if g.over {
		rect(gtx, 0, 0, W, H, color.NRGBA{10, 12, 24, 150})
		sign(gtx, th, "Mission over", W/2, H*0.42, unit.Sp(30), gold)
		sign(gtx, th, fmt.Sprintf("reached mission %d · %d pts", g.level, g.score),
			W/2, H*0.50, unit.Sp(19), cream)
	}
}

func drawBush(gtx layout.Context, b bush, W, H, u float32) {
	cx, cy := b.x*W, b.y*H
	r := b.r * W
	ellipse(gtx, cx, cy, r, r*0.78, color.NRGBA{34, 84, 48, 235})
	ellipse(gtx, cx-r*0.45, cy-r*0.25, r*0.55, r*0.45, color.NRGBA{44, 104, 58, 235})
	ellipse(gtx, cx+r*0.45, cy-r*0.2, r*0.55, r*0.45, color.NRGBA{40, 96, 54, 235})
	ellipse(gtx, cx, cy-r*0.45, r*0.6, r*0.45, color.NRGBA{52, 118, 66, 235})
	for _, p := range []f32.Point{{-0.4, -0.3}, {0.3, -0.5}, {0.55, 0.1}, {-0.15, 0.2}} {
		ellipse(gtx, cx+p.X*r, cy+p.Y*r, 3*u, 3*u, color.NRGBA{220, 90, 90, 255})
	}
}

func drawVault(gtx layout.Context, th *material.Theme, g *game, W, H, u float32, now float64) {
	cx, cy := vaultX*W, vaultY*H
	// stone vault block with a round steel door
	rect(gtx, cx-40*u, cy-38*u, cx+40*u, cy+38*u, color.NRGBA{86, 92, 108, 255})
	rect(gtx, cx-40*u, cy-38*u, cx+40*u, cy-28*u, color.NRGBA{66, 72, 88, 255})
	ellipse(gtx, cx, cy+4*u, 26*u, 26*u, color.NRGBA{150, 158, 175, 255})
	ellipse(gtx, cx, cy+4*u, 19*u, 19*u, color.NRGBA{110, 118, 135, 255})
	for i := 0; i < 4; i++ { // wheel spokes
		a := float64(i)*math.Pi/4 + now*0.0
		stroke(gtx, []f32.Point{
			{cx - float32(math.Cos(a))*15*u, cy + 4*u - float32(math.Sin(a))*15*u},
			{cx + float32(math.Cos(a))*15*u, cy + 4*u + float32(math.Sin(a))*15*u},
		}, 3.5*u, color.NRGBA{70, 76, 92, 255})
	}
	ellipse(gtx, cx, cy+4*u, 5*u, 5*u, gold)
	sign(gtx, th, "POLLEN VAULT", cx, cy-48*u, unit.Sp(13), gold)
	if !g.hasCodes {
		// the glowing Pollen Codes jar, waiting to be pinched
		bob := float32(math.Sin(now*3.5)) * 3 * u
		ellipse(gtx, cx, cy+52*u+bob, 20*u, 20*u, color.NRGBA{245, 197, 66, 55})
		rect(gtx, cx-9*u, cy+42*u+bob, cx+9*u, cy+62*u+bob, gold)
		rect(gtx, cx-10*u, cy+38*u+bob, cx+10*u, cy+44*u+bob,
			color.NRGBA{150, 105, 40, 255})
		ellipse(gtx, cx, cy+52*u+bob, 4*u, 5*u, color.NRGBA{255, 250, 220, 255})
	}
}

func drawExtraction(gtx layout.Context, th *material.Theme, g *game, W, H, u float32, now float64) {
	cx, cy := exitX*W, exitY*H
	// big leaf landing pad with a pulsing ring when it is the objective
	if g.hasCodes {
		r := (34 + 6*float32(math.Sin(now*5))) * u
		ellipse(gtx, cx, cy, r, r*0.8, color.NRGBA{120, 230, 140, 60})
	}
	poly(gtx, []f32.Point{{cx - 42*u, cy + 18*u}, {cx - 10*u, cy - 30*u},
		{cx + 42*u, cy - 16*u}, {cx + 14*u, cy + 30*u}},
		color.NRGBA{56, 150, 74, 255})
	stroke(gtx, []f32.Point{{cx - 42*u, cy + 18*u}, {cx + 42*u, cy - 16*u}},
		3*u, color.NRGBA{36, 104, 50, 255})
	sign(gtx, th, "007", cx, cy-2*u, unit.Sp(20), cream)
	sign(gtx, th, "EXTRACTION", cx, cy+44*u, unit.Sp(12),
		color.NRGBA{170, 230, 170, 255})
}

func drawSearchlight(gtx layout.Context, s searchlight, W, H, u float32) {
	cx, cy := s.x*W, s.y*H
	// tripod post and lamp head aimed along the beam
	stroke(gtx, []f32.Point{{cx, cy}, {cx - 10*u, cy + 18*u}}, 4*u,
		color.NRGBA{90, 96, 112, 255})
	stroke(gtx, []f32.Point{{cx, cy}, {cx + 10*u, cy + 18*u}}, 4*u,
		color.NRGBA{90, 96, 112, 255})
	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), float32(s.angle))).Push(gtx.Ops)
	rect(gtx, cx-6*u, cy-11*u, cx+12*u, cy+11*u, color.NRGBA{70, 76, 92, 255})
	ellipse(gtx, cx+12*u, cy, 5*u, 10*u, color.NRGBA{255, 244, 190, 255})
	tr.Pop()
}

func drawGuard(gtx layout.Context, gd guard, W, H, u float32, now float64) {
	cx, cy := gd.x*W, gd.y*H
	ellipse(gtx, cx, cy+11*u, 16*u, 5*u, color.NRGBA{0, 0, 0, 70})
	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), float32(gd.heading))).Push(gtx.Ops)
	defer tr.Pop()
	legC := color.NRGBA{46, 30, 22, 255}
	for i := 0; i < 3; i++ {
		for _, s := range []float32{-1, 1} {
			swing := float32(math.Sin(now*14+float64(i)*2.1)) * 4 * u * s
			x := cx + (6-float32(i)*8)*u
			stroke(gtx, []f32.Point{{x, cy + s*7*u},
				{x + swing, cy + s*17*u}}, 3*u, legC)
		}
	}
	// ant: abdomen, thorax, head, in guard khaki-brown
	body := color.NRGBA{122, 82, 50, 255}
	ellipse(gtx, cx-15*u, cy, 13*u, 10*u, body)
	ellipse(gtx, cx-1*u, cy, 8*u, 7*u, body)
	ellipse(gtx, cx+11*u, cy, 9*u, 8*u, color.NRGBA{140, 96, 58, 255})
	// helmet and torch
	ellipse(gtx, cx+10*u, cy, 10*u, 9*u, color.NRGBA{92, 104, 62, 255})
	rect(gtx, cx+14*u, cy-9*u, cx+20*u, cy+9*u, color.NRGBA{92, 104, 62, 255})
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+16*u, cy+s*4*u, 2.6*u, 2.6*u, cream)
		ellipse(gtx, cx+17.5*u, cy+s*4*u, 1.4*u, 1.4*u, dark)
		stroke(gtx, []f32.Point{{cx + 17*u, cy + s*3*u},
			{cx + 27*u, cy + s*9*u}}, 2.2*u, legC)
	}
	rect(gtx, cx+18*u, cy+8*u, cx+26*u, cy+13*u, gold) // torch in hand
}

func drawSpy(gtx layout.Context, g *game, W, H, u float32, now float64) {
	cx, cy := g.x*W, g.y*H
	ellipse(gtx, cx, cy+12*u, 18*u, 5*u, color.NRGBA{0, 0, 0, 80})
	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), float32(g.heading))).Push(gtx.Ops)
	defer tr.Pop()
	legC := color.NRGBA{24, 22, 20, 255}
	for i := 0; i < 3; i++ {
		for _, s := range []float32{-1, 1} {
			swing := float32(0)
			if g.moving {
				swing = float32(math.Sin(now*16+float64(i)*2.1)) * 5 * u * s
			}
			x := cx + (9-float32(i)*9)*u
			stroke(gtx, []f32.Point{{x, cy + s*9*u},
				{x + swing, cy + s*20*u}}, 3.2*u, legC)
		}
	}
	// dinner jacket shell: black with a white shirt front
	ellipse(gtx, cx-2*u, cy, 22*u, 15*u, color.NRGBA{34, 34, 42, 255})
	poly(gtx, []f32.Point{{cx + 2*u, cy - 9*u}, {cx + 18*u, cy},
		{cx + 2*u, cy + 9*u}}, cream)
	stroke(gtx, []f32.Point{{cx - 22*u, cy}, {cx + 2*u, cy}}, 2.5*u,
		color.NRGBA{12, 12, 16, 255})
	// head with dark glasses and a bow tie
	ellipse(gtx, cx+20*u, cy, 10*u, 9*u, color.NRGBA{52, 44, 38, 255})
	rect(gtx, cx+22*u, cy-8*u, cx+29*u, cy+8*u, color.NRGBA{10, 10, 14, 255})
	stroke(gtx, []f32.Point{{cx + 25.5*u, cy - 8*u}, {cx + 25.5*u, cy + 8*u}},
		2*u, gold)
	for _, s := range []float32{-1, 1} {
		stroke(gtx, []f32.Point{{cx + 26*u, cy + s*3*u},
			{cx + 37*u, cy + s*10*u}}, 2.2*u, legC)
		ellipse(gtx, cx+37*u, cy+s*10*u, 2.6*u, 2.6*u, gold)
		// bow tie wings
		poly(gtx, []f32.Point{{cx + 13*u, cy}, {cx + 7*u, cy + s*6*u},
			{cx + 7*u, cy + s*1*u}}, red)
	}
	ellipse(gtx, cx+13*u, cy, 2.4*u, 2.4*u, red)
	if g.hasCodes {
		// the stolen Pollen Codes jar strapped to his back
		rect(gtx, cx-16*u, cy-8*u, cx-4*u, cy+8*u, gold)
		rect(gtx, cx-17*u, cy-10*u, cx-3*u, cy-6*u, color.NRGBA{150, 105, 40, 255})
		ellipse(gtx, cx-10*u, cy+1*u, 3*u, 4*u, color.NRGBA{255, 250, 220, 255})
	}
}

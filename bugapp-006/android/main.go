// BUGAPP-006 — Department of Tiny Deliveries.
// Steer the delivery beetle: collect each tiny parcel from the depot,
// read its address, and take it to the matching bug house before the
// shift clock runs out. Tap or drag to steer.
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

type house struct {
	x, y  float32
	addr  string // full address on the parcel
	short string // sign over the door
	wall  color.NRGBA
	roof  color.NRGBA
}

var houses = []house{
	{0.16, 0.16, "1 Acorn Lane", "1 Acorn", color.NRGBA{250, 225, 170, 255}, color.NRGBA{178, 84, 52, 255}},
	{0.50, 0.12, "2 Pebble Row", "2 Pebble", color.NRGBA{205, 225, 245, 255}, color.NRGBA{70, 100, 160, 255}},
	{0.84, 0.16, "3 Clover Court", "3 Clover", color.NRGBA{210, 240, 200, 255}, color.NRGBA{62, 140, 72, 255}},
	{0.16, 0.52, "4 Bramble Way", "4 Bramble", color.NRGBA{245, 205, 220, 255}, color.NRGBA{150, 70, 120, 255}},
	{0.84, 0.52, "5 Toadstool Terrace", "5 Toadstool", color.NRGBA{250, 240, 205, 255}, color.NRGBA{200, 60, 55, 255}},
	{0.50, 0.50, "6 Dandelion Drive", "6 Dandelion", color.NRGBA{255, 246, 190, 255}, color.NRGBA{220, 160, 40, 255}},
}

const depotX, depotY = 0.50, 0.86

type burst struct {
	x, y float32
	born time.Time
	c    color.NRGBA
}

type game struct {
	x, y      float32 // beetle, normalised map coords
	heading   float64
	tx, ty    float32
	hasTgt    bool
	moving    bool
	carrying  bool
	target    int // house index for the current parcel, -1 when none
	score     int
	delivered int
	clock     float64 // seconds left in the shift
	over      bool
	paused    bool
	wrongCd   float64 // cooldown so one wrong doorstep is one telling-off
	bursts    []burst
	rng       *rand.Rand
	last      time.Time
	msg       string
}

func newGame() *game {
	g := &game{
		x: depotX, y: depotY, heading: -math.Pi / 2, target: -1,
		clock: 90,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
		msg:   "Tap the depot parcel to load up, then deliver it!",
	}
	g.nextParcel()
	return g
}

// nextParcel picks the next address; the parcel waits at the depot.
func (g *game) nextParcel() {
	for {
		t := g.rng.Intn(len(houses))
		if t != g.target {
			g.target = t
			break
		}
	}
	g.carrying = false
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
	g.clock -= dt
	if g.wrongCd > 0 {
		g.wrongCd -= dt
	}
	if g.clock <= 0 {
		g.clock = 0
		g.over = true
		g.msg = fmt.Sprintf("Shift over! %d parcels delivered, %d points. Tap Reset for a new shift.",
			g.delivered, g.score)
		return
	}

	// steer toward the touch point; stop on arrival so taps feel precise
	g.moving = false
	if g.hasTgt {
		d := dist(g.x, g.y, g.tx, g.ty)
		if d < 0.012 {
			g.hasTgt = false
		} else {
			want := math.Atan2(float64(g.ty-g.y), float64(g.tx-g.x))
			turn := angleDiff(want, g.heading)
			maxTurn := 5.0 * dt
			if turn > maxTurn {
				turn = maxTurn
			} else if turn < -maxTurn {
				turn = -maxTurn
			}
			g.heading += turn
			speed := 0.34 // map-widths per second; tiny legs, big hurry
			if g.carrying {
				speed = 0.30
			}
			step := speed * dt
			if step > d {
				step = d
			}
			g.x += float32(math.Cos(g.heading) * step)
			g.y += float32(math.Sin(g.heading) * step)
			g.moving = true
		}
	}
	g.x = clamp(g.x, 0.04, 0.96)
	g.y = clamp(g.y, 0.05, 0.96)

	// pick up at the depot
	if !g.carrying && dist(g.x, g.y, depotX, depotY) < 0.075 {
		g.carrying = true
		g.msg = fmt.Sprintf("Loaded! Deliver to %s.", houses[g.target].addr)
	}
	// doorsteps
	if g.carrying {
		for i, h := range houses {
			if dist(g.x, g.y, h.x, h.y+0.055) < 0.075 {
				if i == g.target {
					g.delivered++
					g.score += 100
					g.clock += 6 // a prompt postie earns a little more shift
					g.bursts = append(g.bursts, burst{h.x, h.y, now, h.roof})
					g.msg = fmt.Sprintf("Delivered to %s! +100, +6s. Back to the depot!",
						h.addr)
					g.nextParcel()
				} else if g.wrongCd <= 0 {
					g.wrongCd = 2.5
					g.score -= 25
					if g.score < 0 {
						g.score = 0
					}
					g.msg = fmt.Sprintf("Not %s — this parcel is for %s! −25",
						h.addr, houses[g.target].addr)
				}
				break
			}
		}
	}
	kept := g.bursts[:0]
	for _, b := range g.bursts {
		if now.Sub(b.born) < 800*time.Millisecond {
			kept = append(kept, b)
		}
	}
	g.bursts = kept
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
		w.Option(app.Title("BUGAPP-006"))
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
	bgCol  = color.NRGBA{38, 66, 44, 255} // deep leaf green
	cream  = color.NRGBA{252, 246, 222, 255}
	gold   = color.NRGBA{245, 197, 66, 255}
	dark   = color.NRGBA{34, 28, 18, 255}
	parcel = color.NRGBA{196, 142, 84, 255} // brown paper
	tape   = color.NRGBA{240, 220, 170, 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	pauseBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	secs := int(math.Ceil(g.clock))

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-006")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "Department of Tiny Deliveries")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(th, "Bugs are free !!!")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						job := "collect at the depot"
						if g.carrying {
							job = "deliver to " + houses[g.target].addr
						} else if g.target >= 0 {
							job = "parcel for " + houses[g.target].addr + " — collect at depot"
						}
						l := material.H6(th, fmt.Sprintf("%d pts · %d delivered · %d:%02d left",
							g.score, g.delivered, secs/60, secs%60))
						l.Color, l.Alignment = cream, text.Middle
						d := l.Layout(gtx)
						_ = job
						return d
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						job := ""
						if g.carrying {
							job = "Parcel to " + houses[g.target].addr
						} else {
							job = "Parcel for " + houses[g.target].addr + " waits at the depot"
						}
						l := material.Body1(th, job)
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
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
				drawMap(gtx, th, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				msg := g.msg
				if g.paused {
					msg = "Paused — tap the map to get delivering again."
				}
				l := material.Body1(th, msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				pauseLabel := "Pause"
				if g.paused {
					pauseLabel = "Deliver on"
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
					btn(pauseBtn, pauseLabel), btn(resetBtn, "Reset shift"))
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

// sign draws a small centred label at (cx, cy) on the map.
func sign(gtx layout.Context, th *material.Theme, s string, cx, cy float32,
	size unit.Sp, c color.NRGBA) {
	w := gtx.Dp(unit.Dp(120))
	h := gtx.Dp(unit.Dp(22))
	defer op.Offset(image.Pt(int(cx)-w/2, int(cy)-h/2)).Push(gtx.Ops).Pop()
	gtx.Constraints = layout.Exact(image.Pt(w, h))
	l := material.Label(th, size, s)
	l.Color, l.Alignment = c, text.Middle
	l.MaxLines = 1
	l.Layout(gtx)
}

func drawMap(gtx layout.Context, th *material.Theme, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000

	// meadow in mown bands
	bands := []color.NRGBA{{86, 150, 74, 255}, {78, 142, 68, 255},
		{86, 150, 74, 255}, {78, 142, 68, 255}, {86, 150, 74, 255}, {78, 142, 68, 255}}
	for i, c := range bands {
		rect(gtx, 0, H*float32(i)/6, W, H*float32(i+1)/6+1, c)
	}
	// sandy lanes from the depot to every doorstep, dashed down the middle
	lane := color.NRGBA{226, 205, 160, 255}
	for _, h := range houses {
		a := f32.Pt(depotX*W, depotY*H)
		b := f32.Pt(h.x*W, (h.y+0.055)*H)
		stroke(gtx, []f32.Point{a, b}, 16*u, lane)
		for t := float32(0.06); t < 0.97; t += 0.09 {
			px := a.X + (b.X-a.X)*t
			py := a.Y + (b.Y-a.Y)*t
			ellipse(gtx, px, py, 2.2*u, 2.2*u, color.NRGBA{190, 165, 115, 255})
		}
	}
	// hedges and flowers in the gaps
	for _, p := range []f32.Point{{0.33, 0.33}, {0.67, 0.33}, {0.08, 0.78},
		{0.92, 0.78}, {0.33, 0.68}, {0.67, 0.68}} {
		ellipse(gtx, p.X*W, p.Y*H, 26*u, 18*u, color.NRGBA{52, 110, 56, 255})
		ellipse(gtx, p.X*W-10*u, p.Y*H-6*u, 16*u, 12*u, color.NRGBA{64, 128, 66, 255})
	}
	for _, p := range []f32.Point{{0.25, 0.30}, {0.75, 0.28}, {0.25, 0.86},
		{0.75, 0.86}, {0.10, 0.36}, {0.90, 0.36}} {
		ellipse(gtx, p.X*W, p.Y*H, 4*u, 4*u, color.NRGBA{250, 180, 200, 255})
		ellipse(gtx, p.X*W, p.Y*H, 1.8*u, 1.8*u, gold)
	}

	for _, h := range houses {
		drawHouse(gtx, th, h, W, H, u)
	}
	drawDepot(gtx, th, g, W, H, u, now)

	// celebration bursts over a happy doorstep
	for _, b := range g.bursts {
		age := float32(time.Since(b.born).Seconds()) / 0.8
		for i := 0; i < 10; i++ {
			a := float64(i)*2*math.Pi/10 + float64(age)
			r := (10 + 34*age) * u
			c := b.c
			c.A = uint8(255 * (1 - age))
			ellipse(gtx, b.x*W+float32(math.Cos(a))*r,
				b.y*H+float32(math.Sin(a))*r, 3.5*u, 3.5*u, c)
		}
	}
	drawBeetle(gtx, g, W, H, u, now)
	if g.over {
		rect(gtx, 0, 0, W, H, color.NRGBA{20, 30, 20, 130})
		sign(gtx, th, "Shift over!", W/2, H*0.42, unit.Sp(30), gold)
		sign(gtx, th, fmt.Sprintf("%d delivered · %d pts", g.delivered, g.score),
			W/2, H*0.50, unit.Sp(20), cream)
	}
}

func drawHouse(gtx layout.Context, th *material.Theme, h house, W, H, u float32) {
	cx, cy := h.x*W, h.y*H
	hw, hh := 34*u, 26*u // half width / height of the walls
	// walls, roof, chimney
	rect(gtx, cx-hw, cy-hh*0.4, cx+hw, cy+hh, h.wall)
	poly(gtx, []f32.Point{{cx - hw - 8*u, cy - hh*0.4},
		{cx, cy - hh*1.55}, {cx + hw + 8*u, cy - hh*0.4}}, h.roof)
	rect(gtx, cx+hw*0.45, cy-hh*1.5, cx+hw*0.75, cy-hh*0.9,
		color.NRGBA{150, 110, 90, 255})
	// door and round windows
	rect(gtx, cx-8*u, cy+hh*0.1, cx+8*u, cy+hh, color.NRGBA{110, 72, 44, 255})
	ellipse(gtx, cx+5*u, cy+hh*0.55, 2*u, 2*u, gold)
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+s*hw*0.58, cy+hh*0.25, 7*u, 7*u,
			color.NRGBA{255, 240, 180, 255})
		ellipse(gtx, cx+s*hw*0.58, cy+hh*0.25, 7*u, 7*u,
			color.NRGBA{0, 0, 0, 0})
		stroke(gtx, []f32.Point{{cx + s*hw*0.58 - 7*u, cy + hh*0.25},
			{cx + s*hw*0.58 + 7*u, cy + hh*0.25}}, 1.6*u,
			color.NRGBA{110, 72, 44, 255})
	}
	// address sign above the door
	rect(gtx, cx-42*u, cy-hh-16*u, cx+42*u, cy-hh+2*u,
		color.NRGBA{252, 246, 222, 235})
	sign(gtx, th, h.short, cx, cy-hh-7*u, unit.Sp(13), dark)
}

func drawDepot(gtx layout.Context, th *material.Theme, g *game, W, H, u float32, now float64) {
	cx, cy := depotX*W, depotY*H
	// sorting shed
	rect(gtx, cx-52*u, cy-24*u, cx+52*u, cy+30*u, color.NRGBA{150, 105, 66, 255})
	poly(gtx, []f32.Point{{cx - 60*u, cy - 24*u}, {cx, cy - 52*u},
		{cx + 60*u, cy - 24*u}}, color.NRGBA{96, 64, 40, 255})
	rect(gtx, cx-46*u, cy-18*u, cx+46*u, cy+2*u, cream)
	sign(gtx, th, "TINY DEPOT", cx, cy-8*u, unit.Sp(14), dark)
	// the waiting parcel, bobbing until collected
	if !g.carrying && !g.over {
		bob := float32(math.Sin(now*4)) * 3 * u
		drawParcel(gtx, cx, cy+18*u+bob, 15*u)
		ellipse(gtx, cx, cy+18*u, 26*u, 26*u, color.NRGBA{245, 197, 66, 45})
	}
}

func drawParcel(gtx layout.Context, cx, cy, s float32) {
	rect(gtx, cx-s, cy-s*0.8, cx+s, cy+s*0.8, parcel)
	rect(gtx, cx-s*0.16, cy-s*0.8, cx+s*0.16, cy+s*0.8, tape)
	rect(gtx, cx-s, cy-s*0.14, cx+s, cy+s*0.14, tape)
	// address label
	rect(gtx, cx+s*0.28, cy+s*0.30, cx+s*0.85, cy+s*0.68, cream)
}

func drawBeetle(gtx layout.Context, g *game, W, H, u float32, now float64) {
	cx, cy := g.x*W, g.y*H
	ellipse(gtx, cx, cy+14*u, 20*u, 6*u, color.NRGBA{0, 0, 0, 60}) // shadow
	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), float32(g.heading))).Push(gtx.Ops)
	defer tr.Pop()

	// six scurrying legs
	legC := color.NRGBA{40, 32, 24, 255}
	for i := 0; i < 3; i++ {
		for _, s := range []float32{-1, 1} {
			swing := float32(0)
			if g.moving {
				swing = float32(math.Sin(now*18+float64(i)*2.1)) * 5 * u * s
			}
			x := cx + (10-float32(i)*10)*u
			stroke(gtx, []f32.Point{{x, cy + s*10*u},
				{x + swing, cy + s*22*u}}, 3.5*u, legC)
		}
	}
	// shell: postie red with a centre seam and spots
	shell := color.NRGBA{196, 52, 48, 255}
	ellipse(gtx, cx-2*u, cy, 24*u, 17*u, shell)
	stroke(gtx, []f32.Point{{cx - 24*u, cy}, {cx + 16*u, cy}}, 2.5*u,
		color.NRGBA{120, 30, 30, 255})
	for _, p := range []f32.Point{{-14, -8}, {-14, 8}, {-2, -11}, {-2, 11}} {
		ellipse(gtx, cx+p.X*u, cy+p.Y*u, 3.5*u, 3.5*u,
			color.NRGBA{90, 26, 26, 255})
	}
	// head, eyes, antennae, postie cap
	ellipse(gtx, cx+22*u, cy, 11*u, 10*u, color.NRGBA{52, 40, 32, 255})
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+27*u, cy+s*5*u, 3.2*u, 3.2*u, cream)
		ellipse(gtx, cx+28.5*u, cy+s*5*u, 1.7*u, 1.7*u, dark)
		stroke(gtx, []f32.Point{{cx + 28*u, cy + s*4*u},
			{cx + 40*u, cy + s*11*u}}, 2.5*u, legC)
		ellipse(gtx, cx+40*u, cy+s*11*u, 3*u, 3*u, gold)
	}
	ellipse(gtx, cx+20*u, cy, 10*u, 10*u, color.NRGBA{52, 84, 150, 255})
	rect(gtx, cx+24*u, cy-9*u, cx+34*u, cy+9*u, color.NRGBA{52, 84, 150, 255})
	ellipse(gtx, cx+20*u, cy, 3.5*u, 3.5*u, gold) // cap badge
	// the parcel rides on her back
	if g.carrying {
		drawParcel(gtx, cx-6*u, cy, 13*u)
	}
}

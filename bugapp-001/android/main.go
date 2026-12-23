// BUGAPP-001 — The Dashed Slug.
// That old dashed slug glides round the evening garden, laying a dashed
// silver trail and hunting dewdrops. Tap or drag to steer her.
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

type drop struct {
	x, y  float32
	phase float64
}

type sparkle struct {
	x, y float32
	born time.Time
}

type game struct {
	// slug, normalised garden coordinates
	x, y    float32
	heading float64 // radians
	tx, ty  float32 // steering target
	hasTgt  bool
	trail   []f32.Point
	lastTr  f32.Point
	drops   []drop
	sparks  []sparkle
	score   int
	paused  bool
	start   time.Time
	elapsed time.Duration
	last    time.Time
	rng     *rand.Rand
	msg     string
}

func newGame() *game {
	g := &game{
		x: 0.5, y: 0.55, heading: -math.Pi / 2,
		rng:   rand.New(rand.NewSource(time.Now().UnixNano())),
		start: time.Now(),
		msg:   "Tap or drag in the garden to steer the dashed slug.",
	}
	for i := 0; i < 8; i++ {
		g.drops = append(g.drops, g.newDrop())
	}
	return g
}

func (g *game) newDrop() drop {
	return drop{
		x:     0.07 + g.rng.Float32()*0.86,
		y:     0.08 + g.rng.Float32()*0.84,
		phase: g.rng.Float64() * 2 * math.Pi,
	}
}

func (g *game) level() int { return g.score/10 + 1 }

func (g *game) reset() {
	ng := newGame()
	*g = *ng
}

func angleDiff(a, b float64) float64 {
	d := math.Mod(a-b+math.Pi, 2*math.Pi)
	if d < 0 {
		d += 2 * math.Pi
	}
	return d - math.Pi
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
	if g.paused {
		return
	}
	g.elapsed += time.Duration(dt * float64(time.Second))

	// steer toward the touch target, turning like a slug, not a motorbike
	if g.hasTgt {
		want := math.Atan2(float64(g.ty-g.y), float64(g.tx-g.x))
		d := angleDiff(want, g.heading)
		maxTurn := 2.2 * dt
		if d > maxTurn {
			d = maxTurn
		} else if d < -maxTurn {
			d = -maxTurn
		}
		g.heading += d
	}
	speed := 0.10 + float64(g.level()-1)*0.012 // garden-widths per second
	if speed > 0.22 {
		speed = 0.22
	}
	g.x += float32(math.Cos(g.heading) * speed * dt)
	g.y += float32(math.Sin(g.heading) * speed * dt)
	// bounce gently off the garden edges
	if g.x < 0.05 {
		g.x = 0.05
		g.heading = math.Pi - g.heading
		g.hasTgt = false
	}
	if g.x > 0.95 {
		g.x = 0.95
		g.heading = math.Pi - g.heading
		g.hasTgt = false
	}
	if g.y < 0.06 {
		g.y = 0.06
		g.heading = -g.heading
		g.hasTgt = false
	}
	if g.y > 0.94 {
		g.y = 0.94
		g.heading = -g.heading
		g.hasTgt = false
	}

	// lay the dashed silver trail: a point every little glide
	p := f32.Pt(g.x, g.y)
	if len(g.trail) == 0 || math.Hypot(float64(p.X-g.lastTr.X), float64(p.Y-g.lastTr.Y)) > 0.018 {
		g.trail = append(g.trail, p)
		g.lastTr = p
		if len(g.trail) > 700 {
			g.trail = g.trail[len(g.trail)-700:]
		}
	}

	// collect dewdrops with the slug's head
	hx := g.x + float32(math.Cos(g.heading))*0.045
	hy := g.y + float32(math.Sin(g.heading))*0.045
	for i := range g.drops {
		d := &g.drops[i]
		if math.Hypot(float64(hx-d.x), float64(hy-d.y)) < 0.055 {
			g.score++
			g.sparks = append(g.sparks, sparkle{x: d.x, y: d.y, born: now})
			*d = g.newDrop()
			switch {
			case g.score%10 == 0:
				g.msg = fmt.Sprintf("%d dewdrops! Level %d — she glides a little faster.", g.score, g.level())
			case g.score == 1:
				g.msg = "First dewdrop! That old dashed slug approves."
			case g.score == 25:
				g.msg = "Twenty-five dewdrops — the garden glistens."
			case g.score == 50:
				g.msg = "Fifty! A silver highway behind her."
			default:
				g.msg = fmt.Sprintf("Dewdrop %d collected.", g.score)
			}
		}
	}
	// fade sparkles
	kept := g.sparks[:0]
	for _, s := range g.sparks {
		if now.Sub(s.born) < 700*time.Millisecond {
			kept = append(kept, s)
		}
	}
	g.sparks = kept
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-001"))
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
	bgCol   = color.NRGBA{R: 26, G: 22, B: 52, A: 255}    // dusk indigo
	cream   = color.NRGBA{R: 250, G: 243, B: 214, A: 255} // cream text
	gold    = color.NRGBA{R: 245, G: 197, B: 66, A: 255}
	dark    = color.NRGBA{R: 30, G: 26, B: 18, A: 255}
	silver  = color.NRGBA{R: 210, G: 225, B: 245, A: 255}
	dewBlue = color.NRGBA{R: 150, G: 210, B: 255, A: 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	pauseBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	secs := int(g.elapsed.Seconds())

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-001")
						l.Color = gold
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Dashed Slug — Bugs are free !!!")
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H6(th, fmt.Sprintf("%d dewdrops · level %d · %d:%02d",
							g.score, g.level(), secs/60, secs%60))
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			// The evening garden (touch to steer)
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				// register for touch
				area := clip.RRect{Rect: image.Rectangle{Max: size}, SE: 24, SW: 24, NE: 24, NW: 24}.Push(gtx.Ops)
				event.Op(gtx.Ops, g)
				for {
					ev, ok := gtx.Event(pointer.Filter{
						Target: g,
						Kinds:  pointer.Press | pointer.Drag | pointer.Release,
					})
					if !ok {
						break
					}
					if pe, isPtr := ev.(pointer.Event); isPtr {
						if pe.Kind == pointer.Press || pe.Kind == pointer.Drag {
							g.tx = pe.Position.X / float32(size.X)
							g.ty = pe.Position.Y / float32(size.Y)
							g.hasTgt = true
							if g.paused {
								g.paused = false
							}
						}
					}
				}
				drawGarden(gtx, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				msg := g.msg
				if g.paused {
					msg = "Paused — tap the garden to glide on."
				}
				l := material.Body1(th, msg)
				l.Color = cream
				l.Alignment = text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				pauseLabel := "Pause"
				if g.paused {
					pauseLabel = "Glide on"
				}
				btn := func(c *widget.Clickable, label string) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background = gold
						b.Color = dark
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(17)
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, b.Layout)
					})
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(pauseBtn, pauseLabel),
					btn(resetBtn, "Reset"),
				)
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

func drawGarden(gtx layout.Context, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	// dusk sky fading to dark grass, in bands
	bands := []color.NRGBA{
		{R: 44, G: 36, B: 84, A: 255},
		{R: 40, G: 44, B: 80, A: 255},
		{R: 34, G: 58, B: 70, A: 255},
		{R: 28, G: 70, B: 56, A: 255},
		{R: 24, G: 80, B: 48, A: 255},
		{R: 22, G: 88, B: 44, A: 255},
	}
	for i, c := range bands {
		y0 := H * float32(i) / float32(len(bands))
		y1 := H * float32(i+1) / float32(len(bands))
		paint.FillShape(gtx.Ops, c, clip.Rect{
			Min: image.Pt(0, int(y0)), Max: image.Pt(size.X, int(y1)+1),
		}.Op())
	}
	// moon + stars
	mr := float32(gtx.Dp(unit.Dp(22)))
	ellipse(gtx, W*0.86, H*0.10, mr, mr, color.NRGBA{R: 250, G: 240, B: 200, A: 255})
	ellipse(gtx, W*0.86-mr*0.45, H*0.10-mr*0.2, mr*0.85, mr*0.85, bands[0])
	stars := []f32.Point{{0.08, 0.06}, {0.22, 0.12}, {0.38, 0.05}, {0.55, 0.10},
		{0.68, 0.05}, {0.14, 0.20}, {0.48, 0.16}, {0.75, 0.18}, {0.30, 0.24}}
	for _, s := range stars {
		r := float32(gtx.Dp(unit.Dp(2)))
		ellipse(gtx, s.X*W, s.Y*H, r, r, color.NRGBA{R: 255, G: 250, B: 220, A: 200})
	}
	// flower silhouettes along the bottom
	flowers := []struct {
		x float32
		c color.NRGBA
	}{
		{0.08, color.NRGBA{R: 190, G: 120, B: 200, A: 255}},
		{0.28, color.NRGBA{R: 240, G: 160, B: 190, A: 255}},
		{0.52, color.NRGBA{R: 250, G: 220, B: 120, A: 255}},
		{0.74, color.NRGBA{R: 170, G: 190, B: 250, A: 255}},
		{0.92, color.NRGBA{R: 240, G: 160, B: 190, A: 255}},
	}
	fr := float32(gtx.Dp(unit.Dp(8)))
	for _, f := range flowers {
		cx, cy := f.x*W, H*0.94
		stroke(gtx, []f32.Point{{cx, H}, {cx, cy}}, 3, color.NRGBA{R: 30, G: 110, B: 60, A: 255})
		for i := 0; i < 5; i++ {
			a := float64(i) * 2 * math.Pi / 5
			ellipse(gtx, cx+float32(math.Cos(a))*fr, cy+float32(math.Sin(a))*fr,
				fr*0.75, fr*0.75, f.c)
		}
		ellipse(gtx, cx, cy, fr*0.5, fr*0.5, gold)
	}

	// dashed silver trail: alternate segments drawn and skipped
	tw := float32(gtx.Dp(unit.Dp(5)))
	for i := 1; i < len(g.trail); i++ {
		if i%2 == 0 {
			continue // the dash gap
		}
		age := float32(i) / float32(len(g.trail)) // newer = brighter
		c := silver
		c.A = uint8(60 + 170*age)
		a := f32.Pt(g.trail[i-1].X*W, g.trail[i-1].Y*H)
		b := f32.Pt(g.trail[i].X*W, g.trail[i].Y*H)
		stroke(gtx, []f32.Point{a, b}, tw, c)
		ellipse(gtx, b.X, b.Y, tw*0.5, tw*0.5, c)
	}

	// dewdrops, gently pulsing
	now := float64(time.Now().UnixMilli()) / 1000
	for _, d := range g.drops {
		cx, cy := d.x*W, d.y*H
		r := float32(gtx.Dp(unit.Dp(11))) * float32(1+0.12*math.Sin(now*3+d.phase))
		ellipse(gtx, cx, cy, r*1.5, r*1.5, color.NRGBA{R: 150, G: 210, B: 255, A: 50})
		ellipse(gtx, cx, cy, r, r*1.15, dewBlue)
		ellipse(gtx, cx-r*0.35, cy-r*0.4, r*0.32, r*0.32,
			color.NRGBA{R: 255, G: 255, B: 255, A: 230})
	}
	// sparkles where a drop was collected
	for _, s := range g.sparks {
		cx, cy := s.x*W, s.y*H
		r := float32(gtx.Dp(unit.Dp(16)))
		for i := 0; i < 6; i++ {
			a := float64(i) * math.Pi / 3
			stroke(gtx, []f32.Point{
				{cx + float32(math.Cos(a))*r*0.4, cy + float32(math.Sin(a))*r*0.4},
				{cx + float32(math.Cos(a))*r, cy + float32(math.Sin(a))*r},
			}, 3, gold)
		}
	}

	drawSlug(gtx, g, W, H, now)
}

func drawSlug(gtx layout.Context, g *game, W, H float32, now float64) {
	cx, cy := g.x*W, g.y*H
	u := float32(gtx.Dp(unit.Dp(1))) // one dp in pixels
	// rotate so +x is the slug's heading
	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), float32(g.heading))).Push(gtx.Ops)
	defer tr.Pop()

	body := color.NRGBA{R: 232, G: 164, B: 92, A: 255} // warm amber slug
	belly := color.NRGBA{R: 246, G: 205, B: 150, A: 255}
	spot := color.NRGBA{R: 196, G: 116, B: 58, A: 255}
	darkC := color.NRGBA{R: 40, G: 28, B: 18, A: 255}

	// rippling foot
	ripple := float32(math.Sin(now*6)) * 2 * u
	ellipse(gtx, cx, cy+8*u+ripple*0.3, 46*u, 13*u, belly)
	// tapered body: a row of shrinking circles toward the tail
	for i := 0; i < 7; i++ {
		t := float32(i) / 6 // 0 head end, 1 tail
		bx := cx + (26-58*t)*u
		br := (17 - 10*t) * u
		by := cy - (4+6*float32(math.Sin(float64(t)*math.Pi)))*u
		ellipse(gtx, bx, by, br*1.25, br, body)
	}
	// mantle (the saddle) and spots
	ellipse(gtx, cx+8*u, cy-10*u, 20*u, 13*u, spot)
	for _, s := range []f32.Point{{-14, -8}, {-24, -5}, {0, -14}, {-6, -4}} {
		ellipse(gtx, cx+s.X*u, cy+s.Y*u, 3.5*u, 3.5*u, spot)
	}
	// head
	ellipse(gtx, cx+34*u, cy-8*u, 14*u, 12*u, body)
	// eye stalks, swaying
	sway := float32(math.Sin(now*2.2)) * 3 * u
	for _, s := range []float32{-1, 1} {
		base := f32.Pt(cx+38*u, cy-16*u)
		tip := f32.Pt(cx+(46+sway)*u, cy+(-38+s*7)*u)
		stroke(gtx, []f32.Point{base, tip}, 4.5*u, body)
		ellipse(gtx, tip.X, tip.Y, 6*u, 6*u, cream)     // eyeball
		ellipse(gtx, tip.X+2*u, tip.Y, 3*u, 3*u, darkC) // pupil
	}
	// smaller feelers
	for _, s := range []float32{-1, 1} {
		stroke(gtx, []f32.Point{
			{cx + 44*u, cy - 4*u},
			{cx + 54*u, cy + (2+s*6)*u},
		}, 3.5*u, body)
	}
	// smile
	var p clip.Path
	p.Begin(gtx.Ops)
	p.MoveTo(f32.Pt(cx+40*u, cy-2*u))
	p.QuadTo(f32.Pt(cx+46*u, cy+3*u), f32.Pt(cx+40*u, cy+6*u))
	paint.FillShape(gtx.Ops, darkC, clip.Stroke{Path: p.End(), Width: 2.5 * u}.Op())
	// rosy cheek
	ellipse(gtx, cx+32*u, cy+1*u, 5*u, 4*u, color.NRGBA{R: 245, G: 150, B: 150, A: 180})
}

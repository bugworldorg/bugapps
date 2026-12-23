// BUGAPP-000 — The Bug Garden.
// The first of a thousand bug apps, now a real Android app written in Go.
// Tap the garden (or the button) to release numbered, named bugs.
// Release 1,000 and the garden is complete. Bugs are free !!!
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
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const goal = 1000

var names = []string{
	"Basil", "Doris", "Cyril", "Mavis", "Pip", "Ruby", "Sid", "Cleo",
	"Bertie", "Dottie", "Marigold", "Buttons", "Nod", "Vera", "Argenta",
	"Beryl", "Olive", "Beatrice", "Fifi", "Geraldine", "Lumen", "Pearl",
	"Tilly", "Stella", "Cedric", "Mabel", "Hopsalot", "Gilly", "Poppy",
	"Barnaby", "Gertie", "Maestro", "Briny", "Sally", "Iris", "Morgiana",
	"Queen Bombus", "Lottie", "Pippa", "Hopworth",
}

var palette = []color.NRGBA{
	{R: 220, G: 50, B: 60, A: 255},   // ladybird red
	{R: 245, G: 160, B: 30, A: 255},  // amber
	{R: 70, G: 170, B: 80, A: 255},   // leaf green
	{R: 60, G: 120, B: 220, A: 255},  // sky blue
	{R: 150, G: 80, B: 200, A: 255},  // violet
	{R: 240, G: 110, B: 170, A: 255}, // pink
	{R: 40, G: 190, B: 190, A: 255},  // teal
	{R: 120, G: 80, B: 40, A: 255},   // acorn brown
}

type bug struct {
	num   int
	name  string
	x, y  float32 // 0..1 in garden
	vx, vy float32
	col   color.NRGBA
	phase float64
}

type garden struct {
	bugs    []bug
	dancing bool
	last    time.Time
	rng     *rand.Rand
}

func (g *garden) release(n int) {
	for i := 0; i < n && len(g.bugs) < goal; i++ {
		num := len(g.bugs)
		ang := g.rng.Float64() * 2 * math.Pi
		sp := float32(0.02 + g.rng.Float64()*0.05)
		g.bugs = append(g.bugs, bug{
			num:   num,
			name:  names[num%len(names)],
			x:     0.1 + g.rng.Float32()*0.8,
			y:     0.15 + g.rng.Float32()*0.7,
			vx:    float32(math.Cos(ang)) * sp,
			vy:    float32(math.Sin(ang)) * sp,
			col:   palette[num%len(palette)],
			phase: g.rng.Float64() * 2 * math.Pi,
		})
	}
}

func (g *garden) step(now time.Time) {
	if g.last.IsZero() {
		g.last = now
		return
	}
	dt := float32(now.Sub(g.last).Seconds())
	g.last = now
	if dt > 0.1 {
		dt = 0.1
	}
	speed := float32(1)
	if g.dancing {
		speed = 2.6
	}
	for i := range g.bugs {
		b := &g.bugs[i]
		// gentle wander
		b.phase += float64(dt) * 2
		wob := float32(math.Sin(b.phase)) * 0.01
		b.x += (b.vx + wob) * dt * speed * 4
		b.y += (b.vy + float32(math.Cos(b.phase*0.9))*0.008) * dt * speed * 4
		if b.x < 0.03 {
			b.x = 0.03
			b.vx = -b.vx
		}
		if b.x > 0.97 {
			b.x = 0.97
			b.vx = -b.vx
		}
		if b.y < 0.05 {
			b.y = 0.05
			b.vy = -b.vy
		}
		if b.y > 0.95 {
			b.y = 0.95
			b.vy = -b.vy
		}
	}
}

func milestone(n int) string {
	switch {
	case n >= goal:
		return "ONE THOUSAND BUGS! The garden is complete. Bugs are free !!!"
	case n >= 500:
		return "Halfway to a thousand!"
	case n >= 250:
		return "A quarter of the way — the hedgerow hums."
	case n >= 100:
		return "One hundred bugs! A proper swarm."
	case n >= 50:
		return "Fifty bugs and counting."
	case n >= 10:
		return "The garden is waking up…"
	case n >= 1:
		return "Every thousand starts with bug 000."
	default:
		return "Tap the garden to release bug 000."
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-000"))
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
	g := &garden{rng: rand.New(rand.NewSource(time.Now().UnixNano()))}
	var release1, release10, danceBtn, resetBtn, gardenTap widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.step(e.Now)
			if release1.Clicked(gtx) || gardenTap.Clicked(gtx) {
				g.release(1)
			}
			if release10.Clicked(gtx) {
				g.release(10)
			}
			if danceBtn.Clicked(gtx) {
				g.dancing = !g.dancing
			}
			if resetBtn.Clicked(gtx) {
				g.bugs = nil
				g.dancing = false
			}
			layoutApp(gtx, th, g, &release1, &release10, &danceBtn, &resetBtn, &gardenTap)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol     = color.NRGBA{R: 24, G: 48, B: 32, A: 255}    // deep hedgerow green
	gardenCol = color.NRGBA{R: 46, G: 92, B: 52, A: 255}    // garden green
	cream     = color.NRGBA{R: 250, G: 243, B: 214, A: 255} // cream text
	gold      = color.NRGBA{R: 245, G: 197, B: 66, A: 255}
	dark      = color.NRGBA{R: 30, G: 26, B: 18, A: 255}
)

func fillRect(gtx layout.Context, size image.Point, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
}

func layoutApp(gtx layout.Context, th *material.Theme, g *garden,
	release1, release10, danceBtn, resetBtn, gardenTap *widget.Clickable) layout.Dimensions {

	fillRect(gtx, gtx.Constraints.Max, bgCol)
	n := len(g.bugs)

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			// Title
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-000")
						l.Color = gold
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Bug Garden — Bugs are free !!!")
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H6(th, fmt.Sprintf("%d of %d bugs released", n, goal))
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			// Progress bar
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				h := gtx.Dp(unit.Dp(18))
				w := gtx.Constraints.Max.X
				paint.FillShape(gtx.Ops, color.NRGBA{R: 20, G: 34, B: 24, A: 255},
					clip.RRect{Rect: image.Rectangle{Max: image.Pt(w, h)}, SE: h / 2, SW: h / 2, NE: h / 2, NW: h / 2}.Op(gtx.Ops))
				fw := w * n / goal
				if fw > 0 {
					paint.FillShape(gtx.Ops, gold,
						clip.RRect{Rect: image.Rectangle{Max: image.Pt(fw, h)}, SE: h / 2, SW: h / 2, NE: h / 2, NW: h / 2}.Op(gtx.Ops))
				}
				return layout.Dimensions{Size: image.Pt(w, h)}
			}),
			// Garden (tap to release)
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				return gardenTap.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					size := gtx.Constraints.Max
					paint.FillShape(gtx.Ops, gardenCol,
						clip.RRect{Rect: image.Rectangle{Max: size}, SE: 24, SW: 24, NE: 24, NW: 24}.Op(gtx.Ops))
					drawFlowers(gtx, size)
					drawBugs(gtx, th, g, size)
					if n == 0 {
						return layout.Center.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
							l := material.H6(th, "Tap here to release bug 000")
							l.Color = cream
							return l.Layout(gtx)
						})
					}
					return layout.Dimensions{Size: size}
				})
			}),
			// Milestone + latest bug
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				msg := milestone(n)
				if n > 0 && n < goal {
					b := g.bugs[n-1]
					msg = fmt.Sprintf("Latest: %s, bug %03d. %s", b.name, b.num, msg)
				}
				l := material.Body1(th, msg)
				l.Color = cream
				l.Alignment = text.Middle
				return l.Layout(gtx)
			}),
			// Buttons
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				danceLabel := "Dance!"
				if g.dancing {
					danceLabel = "Calm down"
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
					btn(release1, "Release 1"),
					btn(release10, "Release 10"),
					btn(danceBtn, danceLabel),
					btn(resetBtn, "Reset"),
				)
			}),
		)
	})
}

// a few fixed flowers and grass tufts so the garden feels alive
func drawFlowers(gtx layout.Context, size image.Point) {
	flowers := []struct {
		x, y float32
		c    color.NRGBA
	}{
		{0.08, 0.12, color.NRGBA{R: 250, G: 220, B: 90, A: 255}},
		{0.9, 0.1, color.NRGBA{R: 245, G: 150, B: 190, A: 255}},
		{0.15, 0.88, color.NRGBA{R: 200, G: 170, B: 250, A: 255}},
		{0.85, 0.9, color.NRGBA{R: 250, G: 240, B: 220, A: 255}},
		{0.5, 0.06, color.NRGBA{R: 245, G: 150, B: 190, A: 255}},
		{0.06, 0.5, color.NRGBA{R: 250, G: 220, B: 90, A: 255}},
		{0.94, 0.55, color.NRGBA{R: 200, G: 170, B: 250, A: 255}},
	}
	r := float32(gtx.Dp(unit.Dp(7)))
	for _, f := range flowers {
		cx, cy := f.x*float32(size.X), f.y*float32(size.Y)
		for i := 0; i < 5; i++ {
			a := float64(i) * 2 * math.Pi / 5
			px, py := cx+float32(math.Cos(a))*r, cy+float32(math.Sin(a))*r
			paint.FillShape(gtx.Ops, f.c, clip.Ellipse{
				Min: image.Pt(int(px-r*0.7), int(py-r*0.7)),
				Max: image.Pt(int(px+r*0.7), int(py+r*0.7)),
			}.Op(gtx.Ops))
		}
		paint.FillShape(gtx.Ops, gold, clip.Ellipse{
			Min: image.Pt(int(cx-r*0.5), int(cy-r*0.5)),
			Max: image.Pt(int(cx+r*0.5), int(cy+r*0.5)),
		}.Op(gtx.Ops))
	}
}

func drawBugs(gtx layout.Context, th *material.Theme, g *garden, size image.Point) {
	n := len(g.bugs)
	// bugs shrink a little as the garden fills, so 1,000 still fit
	radius := float32(gtx.Dp(unit.Dp(16)))
	switch {
	case n > 400:
		radius = float32(gtx.Dp(unit.Dp(6)))
	case n > 150:
		radius = float32(gtx.Dp(unit.Dp(9)))
	case n > 50:
		radius = float32(gtx.Dp(unit.Dp(12)))
	}
	now := float64(time.Now().UnixMilli()) / 1000
	for i := range g.bugs {
		b := &g.bugs[i]
		bob := float32(0)
		if g.dancing {
			bob = float32(math.Sin(now*10+b.phase)) * radius * 0.45
		}
		cx := b.x * float32(size.X)
		cy := b.y*float32(size.Y) + bob
		r := radius
		// legs
		legCol := color.NRGBA{R: 25, G: 20, B: 15, A: 255}
		for _, s := range []float32{-1, 1} {
			for k := 0; k < 3; k++ {
				ly := cy - r*0.5 + float32(k)*r*0.5
				var p clip.Path
				p.Begin(gtx.Ops)
				p.MoveTo(f32.Pt(cx+s*r*0.7, ly))
				wig := float32(0)
				if g.dancing {
					wig = float32(math.Sin(now*14+b.phase+float64(k))) * r * 0.3
				}
				p.LineTo(f32.Pt(cx+s*r*1.5, ly+r*0.45+wig))
				paint.FillShape(gtx.Ops, legCol, clip.Stroke{Path: p.End(), Width: r * 0.16}.Op())
			}
		}
		// body
		paint.FillShape(gtx.Ops, b.col, clip.Ellipse{
			Min: image.Pt(int(cx-r), int(cy-r*0.85)),
			Max: image.Pt(int(cx+r), int(cy+r*0.85)),
		}.Op(gtx.Ops))
		// wing line + spots
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(cx, cy-r*0.85))
		p.LineTo(f32.Pt(cx, cy+r*0.85))
		paint.FillShape(gtx.Ops, legCol, clip.Stroke{Path: p.End(), Width: r * 0.12}.Op())
		for _, s := range []struct{ dx, dy float32 }{{-0.45, -0.3}, {0.45, -0.3}, {-0.4, 0.35}, {0.4, 0.35}} {
			sr := r * 0.2
			paint.FillShape(gtx.Ops, legCol, clip.Ellipse{
				Min: image.Pt(int(cx+s.dx*r-sr), int(cy+s.dy*r-sr)),
				Max: image.Pt(int(cx+s.dx*r+sr), int(cy+s.dy*r+sr)),
			}.Op(gtx.Ops))
		}
		// head + antennae
		paint.FillShape(gtx.Ops, legCol, clip.Ellipse{
			Min: image.Pt(int(cx-r*0.45), int(cy-r*1.35)),
			Max: image.Pt(int(cx+r*0.45), int(cy-r*0.55)),
		}.Op(gtx.Ops))
		for _, s := range []float32{-1, 1} {
			var ap clip.Path
			ap.Begin(gtx.Ops)
			ap.MoveTo(f32.Pt(cx+s*r*0.25, cy-r*1.25))
			ap.LineTo(f32.Pt(cx+s*r*0.8, cy-r*1.8))
			paint.FillShape(gtx.Ops, legCol, clip.Stroke{Path: ap.End(), Width: r * 0.12}.Op())
		}
		// number label for the most recent bugs (keeps 1,000 readable)
		if n <= 60 || i >= n-12 {
			lbl := material.Caption(th, fmt.Sprintf("%03d", b.num))
			lbl.Color = cream
			lbl.TextSize = unit.Sp(11)
			off := op.Offset(image.Pt(int(cx)-gtx.Dp(unit.Dp(14)), int(cy+r))).Push(gtx.Ops)
			lbl.Layout(gtx)
			off.Pop()
		}
	}
}

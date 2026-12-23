// BUGAPP-002 — The Beetle Bandstand.
// Five beetles perform on a park bandstand. Tap a beetle (or its
// instrument) and it plays: it bounces, sparkles burst, and musical
// notes float up into the evening sky. Visual music only — the tune
// is in your imagination, which has perfect pitch.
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

// musician is one beetle in the band.
type musician struct {
	name       string
	instrument string
	x, y       float32 // normalised position on the bandstand stage
	body       color.NRGBA
	shell      color.NRGBA
	noteCol    color.NRGBA
	playedAt   time.Time // last tap; drives the bounce
	plays      int
	phase      float64 // idle sway phase
}

// note is a floating musical note particle.
type note struct {
	x, y  float32
	vx    float32
	born  time.Time
	life  time.Duration
	col   color.NRGBA
	size  float32
	phase float64
	beam  bool // draw a second head + beam (a pair of quavers)
}

// spark is a short-lived sparkle burst fleck.
type spark struct {
	x, y float32
	vx   float32
	vy   float32
	born time.Time
	col  color.NRGBA
}

type band struct {
	musicians []musician
	notes     []note
	sparks    []spark
	total     int
	auto      bool // encore mode: the band plays itself
	lastAuto  time.Time
	msg       string
	rng       *rand.Rand
}

func newBand() *band {
	b := &band{
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		msg: "Tap a beetle to hear… well, to see it play!",
	}
	b.musicians = []musician{
		{name: "Bongo", instrument: "drum", x: 0.16, y: 0.72,
			body:    color.NRGBA{R: 90, G: 60, B: 40, A: 255},
			shell:   color.NRGBA{R: 200, G: 80, B: 60, A: 255},
			noteCol: color.NRGBA{R: 255, G: 170, B: 90, A: 255}, phase: 0.0},
		{name: "Toots", instrument: "trumpet", x: 0.34, y: 0.60,
			body:    color.NRGBA{R: 60, G: 70, B: 110, A: 255},
			shell:   color.NRGBA{R: 70, G: 140, B: 220, A: 255},
			noteCol: color.NRGBA{R: 140, G: 200, B: 255, A: 255}, phase: 1.3},
		{name: "Maestro", instrument: "piano", x: 0.52, y: 0.74,
			body:    color.NRGBA{R: 40, G: 40, B: 48, A: 255},
			shell:   color.NRGBA{R: 30, G: 30, B: 38, A: 255},
			noteCol: color.NRGBA{R: 255, G: 235, B: 170, A: 255}, phase: 2.6},
		{name: "Fiddler", instrument: "violin", x: 0.70, y: 0.60,
			body:    color.NRGBA{R: 80, G: 50, B: 90, A: 255},
			shell:   color.NRGBA{R: 160, G: 90, B: 200, A: 255},
			noteCol: color.NRGBA{R: 220, G: 170, B: 255, A: 255}, phase: 3.9},
		{name: "Plink", instrument: "banjo", x: 0.87, y: 0.72,
			body:    color.NRGBA{R: 50, G: 90, B: 60, A: 255},
			shell:   color.NRGBA{R: 80, G: 190, B: 120, A: 255},
			noteCol: color.NRGBA{R: 170, G: 255, B: 190, A: 255}, phase: 5.2},
	}
	return b
}

func (b *band) reset() { *b = *newBand() }

var cheers = []string{
	"%s plays the %s — the daisies applaud!",
	"%s on %s! A ladybird faints with joy.",
	"Wonderful %s work from %s!",
	"%s gives the %s everything. Encore!",
	"The crowd (three ants) goes wild for %s!",
	"%s's %s solo echoes round the park.",
}

// play makes musician i perform: bounce, notes and sparkles.
func (b *band) play(i int, now time.Time) {
	m := &b.musicians[i]
	m.playedAt = now
	m.plays++
	b.total++
	n := 3 + b.rng.Intn(3)
	for k := 0; k < n; k++ {
		b.notes = append(b.notes, note{
			x:     m.x + (b.rng.Float32()-0.5)*0.07,
			y:     m.y - 0.10,
			vx:    (b.rng.Float32() - 0.5) * 0.03,
			born:  now.Add(time.Duration(k*90) * time.Millisecond),
			life:  2200*time.Millisecond + time.Duration(b.rng.Intn(900))*time.Millisecond,
			col:   m.noteCol,
			size:  0.8 + b.rng.Float32()*0.7,
			phase: b.rng.Float64() * 2 * math.Pi,
			beam:  b.rng.Intn(3) == 0,
		})
	}
	for k := 0; k < 10; k++ {
		a := b.rng.Float64() * 2 * math.Pi
		sp := 0.05 + b.rng.Float32()*0.10
		b.sparks = append(b.sparks, spark{
			x: m.x, y: m.y - 0.06,
			vx: float32(math.Cos(a)) * sp, vy: float32(math.Sin(a))*sp - 0.04,
			born: now, col: m.noteCol,
		})
	}
	b.msg = fmt.Sprintf(cheers[b.rng.Intn(len(cheers))], m.name, m.instrument)
	if b.total%25 == 0 {
		b.msg = fmt.Sprintf("%d notes played! The bandstand glows with pride.", b.total)
	}
}

// tapAt finds the nearest musician to a normalised tap, if close enough.
func (b *band) tapAt(x, y float32, now time.Time) {
	best, bestD := -1, float64(0.16)
	for i, m := range b.musicians {
		d := math.Hypot(float64(x-m.x), float64(y-m.y)*1.4)
		if d < bestD {
			best, bestD = i, d
		}
	}
	if best >= 0 {
		b.play(best, now)
	} else {
		b.msg = "Tap one of the beetles — they love an audience!"
	}
}

func (b *band) step(now time.Time) {
	if b.auto && now.Sub(b.lastAuto) > 650*time.Millisecond {
		b.lastAuto = now
		b.play(b.rng.Intn(len(b.musicians)), now)
		b.msg = "Encore mode! The Beetle Band plays on…"
	}
	keptN := b.notes[:0]
	for _, n := range b.notes {
		if now.Sub(n.born) < n.life {
			keptN = append(keptN, n)
		}
	}
	b.notes = keptN
	keptS := b.sparks[:0]
	for _, s := range b.sparks {
		if now.Sub(s.born) < 650*time.Millisecond {
			keptS = append(keptS, s)
		}
	}
	b.sparks = keptS
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-002"))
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
	b := newBand()
	var encoreBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			b.step(e.Now)
			if encoreBtn.Clicked(gtx) {
				b.auto = !b.auto
				b.lastAuto = time.Time{}
				if !b.auto {
					b.msg = "The band takes a bow. Tap a beetle to play on."
				}
			}
			if resetBtn.Clicked(gtx) {
				b.reset()
			}
			layoutApp(gtx, th, b, &encoreBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol = color.NRGBA{R: 24, G: 34, B: 58, A: 255}    // park at dusk
	cream = color.NRGBA{R: 250, G: 243, B: 214, A: 255} // cream text
	gold  = color.NRGBA{R: 245, G: 197, B: 66, A: 255}
	dark  = color.NRGBA{R: 30, G: 26, B: 18, A: 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, b *band,
	encoreBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-002")
						l.Color = gold
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Beetle Bandstand — Bugs are free !!!")
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H6(th, fmt.Sprintf("%d notes played tonight", b.total))
						l.Color = cream
						l.Alignment = text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				area := clip.RRect{Rect: image.Rectangle{Max: size}, SE: 24, SW: 24, NE: 24, NW: 24}.Push(gtx.Ops)
				event.Op(gtx.Ops, b)
				for {
					ev, ok := gtx.Event(pointer.Filter{
						Target: b,
						Kinds:  pointer.Press,
					})
					if !ok {
						break
					}
					if pe, isPtr := ev.(pointer.Event); isPtr && pe.Kind == pointer.Press {
						b.tapAt(pe.Position.X/float32(size.X),
							pe.Position.Y/float32(size.Y), gtx.Now)
					}
				}
				drawBandstand(gtx, b, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(th, b.msg)
				l.Color = cream
				l.Alignment = text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				encoreLabel := "Encore!"
				if b.auto {
					encoreLabel = "Take a bow"
				}
				btn := func(c *widget.Clickable, label string) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						bb := material.Button(th, c, label)
						bb.Background = gold
						bb.Color = dark
						bb.CornerRadius = unit.Dp(12)
						bb.TextSize = unit.Sp(17)
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, bb.Layout)
					})
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(encoreBtn, encoreLabel),
					btn(resetBtn, "Reset"),
				)
			}),
		)
	})
}

// --- drawing helpers ---------------------------------------------------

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

func drawBandstand(gtx layout.Context, b *band, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000

	// dusk sky in bands, then lawn
	sky := []color.NRGBA{
		{R: 36, G: 44, B: 92, A: 255},
		{R: 52, G: 58, B: 104, A: 255},
		{R: 84, G: 72, B: 110, A: 255},
		{R: 140, G: 92, B: 96, A: 255},
		{R: 196, G: 118, B: 84, A: 255},
	}
	skyH := H * 0.62
	for i, c := range sky {
		rect(gtx, 0, skyH*float32(i)/float32(len(sky)), W,
			skyH*float32(i+1)/float32(len(sky))+1, c)
	}
	rect(gtx, 0, skyH, W, H, color.NRGBA{R: 34, G: 96, B: 52, A: 255})
	rect(gtx, 0, H*0.88, W, H, color.NRGBA{R: 28, G: 80, B: 44, A: 255})
	// stars + moon
	for _, s := range []f32.Point{{0.08, 0.07}, {0.24, 0.04}, {0.42, 0.09},
		{0.63, 0.05}, {0.78, 0.11}, {0.92, 0.06}, {0.55, 0.14}} {
		r := 2 * u
		ellipse(gtx, s.X*W, s.Y*H, r, r, color.NRGBA{R: 255, G: 250, B: 220, A: 210})
	}
	mr := 20 * u
	ellipse(gtx, W*0.90, H*0.10, mr, mr, color.NRGBA{R: 250, G: 240, B: 200, A: 255})
	ellipse(gtx, W*0.90-mr*0.45, H*0.10-mr*0.2, mr*0.85, mr*0.85, sky[1])

	// bandstand: stage floor, pillars, roof
	stageY := H * 0.84
	rect(gtx, W*0.04, stageY, W*0.96, stageY+14*u,
		color.NRGBA{R: 120, G: 84, B: 52, A: 255})
	for i := 0; i < 9; i++ { // floorboards
		x := W * (0.08 + float32(i)*0.105)
		stroke(gtx, []f32.Point{{x, stageY + 2*u}, {x, stageY + 12*u}}, 2*u,
			color.NRGBA{R: 92, G: 62, B: 38, A: 255})
	}
	rect(gtx, W*0.02, stageY+14*u, W*0.98, stageY+22*u,
		color.NRGBA{R: 96, G: 64, B: 40, A: 255})
	pillar := color.NRGBA{R: 238, G: 230, B: 210, A: 255}
	roofBase := H * 0.30
	for _, px := range []float32{0.07, 0.93} {
		rect(gtx, W*px-5*u, roofBase, W*px+5*u, stageY, pillar)
		rect(gtx, W*px-8*u, roofBase-4*u, W*px+8*u, roofBase+4*u, gold)
		rect(gtx, W*px-8*u, stageY-8*u, W*px+8*u, stageY, gold)
	}
	// striped conical roof
	var roof clip.Path
	roof.Begin(gtx.Ops)
	roof.MoveTo(f32.Pt(W*0.50, H*0.10))
	roof.LineTo(f32.Pt(W*0.02, roofBase))
	roof.LineTo(f32.Pt(W*0.98, roofBase))
	roof.Close()
	paint.FillShape(gtx.Ops, color.NRGBA{R: 168, G: 52, B: 62, A: 255},
		clip.Outline{Path: roof.End()}.Op())
	for i := 1; i < 8; i += 2 { // cream stripes fanning from the apex
		x0 := W * (0.02 + float32(i)*0.12)
		x1 := W * (0.02 + float32(i+1)*0.12)
		var s clip.Path
		s.Begin(gtx.Ops)
		s.MoveTo(f32.Pt(W*0.50, H*0.10))
		s.LineTo(f32.Pt(x0, roofBase))
		s.LineTo(f32.Pt(x1, roofBase))
		s.Close()
		paint.FillShape(gtx.Ops, color.NRGBA{R: 246, G: 236, B: 210, A: 255},
			clip.Outline{Path: s.End()}.Op())
	}
	ellipse(gtx, W*0.50, H*0.10, 7*u, 7*u, gold) // finial
	stroke(gtx, []f32.Point{{W * 0.50, H * 0.10}, {W * 0.50, H*0.10 - 16*u}}, 3*u, gold)
	// scalloped valance under the roof
	for i := 0; i < 12; i++ {
		cx := W * (0.06 + float32(i)*0.08)
		ellipse(gtx, cx, roofBase+2*u, W*0.04, 10*u,
			color.NRGBA{R: 168, G: 52, B: 62, A: 255})
	}
	// string of festoon lights, twinkling
	for i := 0; i <= 14; i++ {
		t := float32(i) / 14
		x := W * (0.07 + t*0.86)
		y := roofBase + 16*u + float32(math.Sin(float64(t)*math.Pi))*22*u
		glow := uint8(150 + 100*math.Sin(now*4+float64(i)*1.7))
		ellipse(gtx, x, y, 9*u, 9*u, color.NRGBA{R: 255, G: 210, B: 110, A: glow / 3})
		ellipse(gtx, x, y, 4*u, 4*u, color.NRGBA{R: 255, G: 226, B: 150, A: glow})
	}
	// bunting across the stage front
	for i := 0; i < 10; i++ {
		x0 := W * (0.06 + float32(i)*0.088)
		cols := []color.NRGBA{
			{R: 220, G: 90, B: 90, A: 255}, {R: 245, G: 197, B: 66, A: 255},
			{R: 90, G: 170, B: 220, A: 255}, {R: 110, G: 200, B: 130, A: 255},
		}
		var tri clip.Path
		tri.Begin(gtx.Ops)
		tri.MoveTo(f32.Pt(x0, stageY+22*u))
		tri.LineTo(f32.Pt(x0+W*0.088, stageY+22*u))
		tri.LineTo(f32.Pt(x0+W*0.044, stageY+44*u))
		tri.Close()
		paint.FillShape(gtx.Ops, cols[i%len(cols)], clip.Outline{Path: tri.End()}.Op())
	}

	// the band, back row first
	for _, i := range []int{1, 3, 0, 4, 2} {
		drawMusician(gtx, &b.musicians[i], W, H, u, now)
	}

	// sparkles
	for _, s := range b.sparks {
		age := float32(time.Since(s.born).Seconds())
		x := (s.x + s.vx*age) * W
		y := (s.y + s.vy*age + 0.05*age*age) * H
		c := s.col
		c.A = uint8(255 * (1 - age/0.65))
		r := 5 * u * (1 - age/0.65)
		stroke(gtx, []f32.Point{{x - r, y}, {x + r, y}}, 2.5*u, c)
		stroke(gtx, []f32.Point{{x, y - r}, {x, y + r}}, 2.5*u, c)
	}
	// floating notes
	for _, n := range b.notes {
		age := time.Since(n.born).Seconds()
		if age < 0 {
			continue
		}
		frac := float32(age / n.life.Seconds())
		x := (n.x + n.vx*float32(age) +
			0.012*float32(math.Sin(age*3+n.phase))) * W
		y := (n.y - 0.34*frac) * H
		c := n.col
		if frac > 0.7 {
			c.A = uint8(255 * (1 - (frac-0.7)/0.3))
		}
		drawNote(gtx, x, y, n.size*u, c, n.beam)
	}
	// audience silhouettes: little bug heads along the lawn
	for i := 0; i < 7; i++ {
		x := W * (0.10 + float32(i)*0.135)
		bob := float32(math.Sin(now*3.2+float64(i)*1.1)) * 3 * u
		if b.total == 0 {
			bob *= 0.3
		}
		y := H*0.965 + bob
		ellipse(gtx, x, y, 13*u, 11*u, color.NRGBA{R: 22, G: 40, B: 30, A: 255})
		stroke(gtx, []f32.Point{{x - 5*u, y - 9*u}, {x - 10*u, y - 20*u}}, 2.5*u,
			color.NRGBA{R: 22, G: 40, B: 30, A: 255})
		stroke(gtx, []f32.Point{{x + 5*u, y - 9*u}, {x + 10*u, y - 20*u}}, 2.5*u,
			color.NRGBA{R: 22, G: 40, B: 30, A: 255})
	}
}

// drawNote draws a quaver (or a beamed pair) centred near (x,y).
func drawNote(gtx layout.Context, x, y, s float32, c color.NRGBA, beam bool) {
	ellipse(gtx, x, y, 7*s, 5.5*s, c)
	stroke(gtx, []f32.Point{{x + 6*s, y - 2*s}, {x + 6*s, y - 26*s}}, 3*s, c)
	if beam {
		x2 := x + 24*s
		ellipse(gtx, x2, y-4*s, 7*s, 5.5*s, c)
		stroke(gtx, []f32.Point{{x2 + 6*s, y - 6*s}, {x2 + 6*s, y - 30*s}}, 3*s, c)
		stroke(gtx, []f32.Point{{x + 6*s, y - 26*s}, {x2 + 6*s, y - 30*s}}, 6*s, c)
	} else {
		// flag
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(x+6*s, y-26*s))
		p.QuadTo(f32.Pt(x+18*s, y-22*s), f32.Pt(x+15*s, y-10*s))
		p.QuadTo(f32.Pt(x+12*s, y-18*s), f32.Pt(x+6*s, y-18*s))
		p.Close()
		paint.FillShape(gtx.Ops, c, clip.Outline{Path: p.End()}.Op())
	}
}

func drawMusician(gtx layout.Context, m *musician, W, H, u float32, now float64) {
	cx := m.x * W
	// bounce: a happy hop for half a second after being tapped,
	// plus a gentle idle sway so the band feels alive.
	hop := float32(0)
	if !m.playedAt.IsZero() {
		age := time.Since(m.playedAt).Seconds()
		if age < 0.55 {
			hop = float32(math.Sin(age/0.55*math.Pi)) * 20 * u
		}
	}
	sway := float32(math.Sin(now*2.0+m.phase)) * 3 * u
	cy := m.y*H - hop + sway
	darkC := color.NRGBA{R: 32, G: 24, B: 18, A: 255}

	// shadow on the stage
	ellipse(gtx, cx, m.y*H+34*u, 30*u, 7*u, color.NRGBA{R: 0, G: 0, B: 0, A: 70})
	// legs (six, beetle style), tapping when playing
	tap := float32(0)
	if hop > 0 {
		tap = float32(math.Sin(now*30+m.phase)) * 4 * u
	}
	for i, s := range []float32{-1, 1} {
		for j := 0; j < 3; j++ {
			ly := cy + float32(j*9-4)*u
			foot := cy + 34*u
			if j == 2 {
				foot += tap * s
			}
			_ = i
			stroke(gtx, []f32.Point{
				{cx + s*20*u, ly},
				{cx + s*34*u, ly + 10*u},
				{cx + s*38*u, foot},
			}, 4*u, darkC)
		}
	}
	// instrument first where it sits behind/below the body
	drawInstrument(gtx, m, cx, cy, u, now, hop > 0)
	// shell: two wing cases with a centre line and spots
	ellipse(gtx, cx, cy, 27*u, 31*u, m.shell)
	ellipse(gtx, cx-9*u, cy-10*u, 12*u, 16*u,
		color.NRGBA{R: 255, G: 255, B: 255, A: 55})
	stroke(gtx, []f32.Point{{cx, cy - 28*u}, {cx, cy + 29*u}}, 3*u, darkC)
	for _, s := range []f32.Point{{-14, -6}, {14, -6}, {-16, 12}, {16, 12}, {-9, 22}, {9, 22}} {
		ellipse(gtx, cx+s.X*u, cy+s.Y*u, 4.5*u, 4.5*u, darkC)
	}
	// head with big eyes, antennae and a smile
	hy := cy - 36*u
	ellipse(gtx, cx, hy, 16*u, 14*u, m.body)
	for _, s := range []float32{-1, 1} {
		wig := float32(math.Sin(now*3.4+m.phase+float64(s))) * 4 * u
		if hop > 0 {
			wig *= 2.2
		}
		tip := f32.Pt(cx+s*20*u+wig, hy-26*u)
		stroke(gtx, []f32.Point{{cx + s*7*u, hy - 12*u}, tip}, 3.5*u, darkC)
		ellipse(gtx, tip.X, tip.Y, 5*u, 5*u, gold)
		ellipse(gtx, cx+s*7*u, hy-3*u, 6*u, 7*u, cream)
		ellipse(gtx, cx+s*7*u, hy-2*u, 3*u, 3.5*u, darkC)
		ellipse(gtx, cx+s*12*u, hy+6*u, 4.5*u, 3.5*u,
			color.NRGBA{R: 245, G: 150, B: 150, A: 170})
	}
	var smile clip.Path
	smile.Begin(gtx.Ops)
	smile.MoveTo(f32.Pt(cx-6*u, hy+5*u))
	smile.QuadTo(f32.Pt(cx, hy+11*u), f32.Pt(cx+6*u, hy+5*u))
	paint.FillShape(gtx.Ops, darkC, clip.Stroke{Path: smile.End(), Width: 2.5 * u}.Op())
	// bow tie for the maestro, party hat for everyone else on a hop
	if m.instrument == "piano" {
		for _, s := range []float32{-1, 1} {
			var tri clip.Path
			tri.Begin(gtx.Ops)
			tri.MoveTo(f32.Pt(cx, hy+15*u))
			tri.LineTo(f32.Pt(cx+s*12*u, hy+9*u))
			tri.LineTo(f32.Pt(cx+s*12*u, hy+21*u))
			tri.Close()
			paint.FillShape(gtx.Ops, color.NRGBA{R: 200, G: 50, B: 70, A: 255},
				clip.Outline{Path: tri.End()}.Op())
		}
	}
}

func drawInstrument(gtx layout.Context, m *musician, cx, cy, u float32, now float64, playing bool) {
	wood := color.NRGBA{R: 150, G: 96, B: 52, A: 255}
	brass := color.NRGBA{R: 240, G: 190, B: 80, A: 255}
	darkC := color.NRGBA{R: 32, G: 24, B: 18, A: 255}
	wig := float32(0)
	if playing {
		wig = float32(math.Sin(now*26+m.phase)) * 5 * u
	}
	switch m.instrument {
	case "drum":
		// a big drum in front, sticks up
		rect(gtx, cx-30*u, cy+16*u, cx+30*u, cy+42*u,
			color.NRGBA{R: 190, G: 60, B: 70, A: 255})
		ellipse(gtx, cx, cy+16*u, 30*u, 9*u, cream)
		for i := 0; i < 5; i++ {
			x := cx + float32(i*13-26)*u
			stroke(gtx, []f32.Point{{x, cy + 22*u}, {x + 6*u, cy + 38*u}}, 2.5*u, cream)
		}
		for _, s := range []float32{-1, 1} {
			lift := wig * s
			stroke(gtx, []f32.Point{
				{cx + s*26*u, cy - 6*u},
				{cx + s*12*u, cy + 10*u - lift},
			}, 4*u, wood)
			ellipse(gtx, cx+s*12*u, cy+10*u-lift, 5*u, 5*u, cream)
		}
	case "trumpet":
		// held to the side, bell pointing out
		by := cy - 18*u + wig*0.4
		rect(gtx, cx+8*u, by-4*u, cx+44*u, by+4*u, brass)
		var bell clip.Path
		bell.Begin(gtx.Ops)
		bell.MoveTo(f32.Pt(cx+44*u, by-4*u))
		bell.LineTo(f32.Pt(cx+62*u, by-16*u))
		bell.LineTo(f32.Pt(cx+62*u, by+16*u))
		bell.LineTo(f32.Pt(cx+44*u, by+4*u))
		bell.Close()
		paint.FillShape(gtx.Ops, brass, clip.Outline{Path: bell.End()}.Op())
		ellipse(gtx, cx+62*u, by, 5*u, 16*u, color.NRGBA{R: 200, G: 150, B: 50, A: 255})
		for i := 0; i < 3; i++ {
			x := cx + float32(20+i*9)*u
			rect(gtx, x, by-11*u, x+6*u, by-4*u, brass)
			ellipse(gtx, x+3*u, by-12*u, 4*u, 3*u, cream)
		}
	case "piano":
		// a little grand piano in front of the maestro
		py := cy + 18*u
		rect(gtx, cx-42*u, py, cx+42*u, py+16*u, darkC)
		rect(gtx, cx-38*u, py+3*u, cx+38*u, py+10*u, cream)
		for i := 0; i < 12; i++ {
			x := cx + float32(i*6-33)*u
			rect(gtx, x, py+3*u, x+3*u, py+8*u, darkC)
		}
		// raised lid
		var lid clip.Path
		lid.Begin(gtx.Ops)
		lid.MoveTo(f32.Pt(cx-42*u, py))
		lid.LineTo(f32.Pt(cx+10*u, py-34*u))
		lid.LineTo(f32.Pt(cx+42*u, py))
		lid.Close()
		paint.FillShape(gtx.Ops, color.NRGBA{R: 48, G: 44, B: 58, A: 255},
			clip.Outline{Path: lid.End()}.Op())
		for _, s := range []float32{-1, 1} {
			rect(gtx, cx+s*36*u-3*u, py+16*u, cx+s*36*u+3*u, py+34*u, darkC)
		}
	case "violin":
		// tucked under the chin, bow sawing
		vx, vy := cx+30*u, cy-24*u
		ellipse(gtx, vx, vy, 17*u, 12*u, wood)
		ellipse(gtx, vx+12*u, vy-4*u, 12*u, 9*u, wood)
		stroke(gtx, []f32.Point{{vx + 18*u, vy - 8*u}, {vx + 42*u, vy - 20*u}}, 5*u, darkC)
		bowY := vy - 16*u + wig
		stroke(gtx, []f32.Point{{vx - 16*u, bowY + 14*u}, {vx + 30*u, bowY - 8*u}}, 3*u, cream)
	case "banjo":
		// round body, long neck, strumming arm
		bx, by := cx-26*u, cy+16*u
		ellipse(gtx, bx, by, 20*u, 20*u, cream)
		ellipse(gtx, bx, by, 20*u, 20*u, color.NRGBA{R: 0, G: 0, B: 0, A: 0})
		stroke(gtx, []f32.Point{{bx - 20*u, by}, {bx + 20*u, by}}, 2*u, wood)
		stroke(gtx, []f32.Point{{bx + 10*u, by - 14*u}, {bx + 44*u, by - 44*u}}, 7*u, wood)
		ellipse(gtx, bx+46*u, by-46*u, 7*u, 9*u, darkC)
		stroke(gtx, []f32.Point{
			{cx - 14*u, cy + 2*u},
			{bx + 4*u, by - 6*u + wig},
		}, 5*u, m.body)
	}
}

// BUGAPP-005 — The Ministry of Silly Antennae.
// You are the Minister. Twelve petitioner bugs present silly antennae
// requests; stamp each APPROVED, DENIED or MOONLIT. Petition five is
// That Old Dashed Slug, finally getting her audience.
// Bugs are free !!!
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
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

type petition struct {
	who     string
	kind    string
	request string
	plea    string
	body    color.NRGBA
	style   int // antennae style 0..5
}

var petitions = []petition{
	{"Miss Clover Cricket", "cricket",
		"Antennae that hum in B-flat when it is about to rain.",
		"\"For the choir, Minister. And the washing.\"",
		color.NRGBA{70, 170, 90, 255}, 0},
	{"Sergeant Beetle", "stag beetle",
		"Antennae polished to a parade-ground shine, twice daily.",
		"\"Discipline, Minister! A shiny bug is a happy bug.\"",
		color.NRGBA{90, 70, 160, 255}, 1},
	{"The Moth Twins", "moths",
		"Permission to wear their antennae as tiny scarves in winter.",
		"\"We share everything. Even this petition.\"",
		color.NRGBA{210, 180, 130, 255}, 2},
	{"Professor Ant", "ant",
		"Antennae extended by one (1) centimetre for library shelves.",
		"\"I keep bumping into the poetry section.\"",
		color.NRGBA{170, 80, 50, 255}, 3},
	{"That Old Dashed Slug", "slug",
		"An audience at last — and antennae with little silver dashes, to match her trail.",
		"\"I have glided a long way for this, Minister. A dashed long way.\"",
		color.NRGBA{232, 164, 92, 255}, 4},
	{"Lady Ladybird", "ladybird",
		"Antennae with spots, to match the rest of the outfit.",
		"\"Seven spots, Minister. No more, no less.\"",
		color.NRGBA{205, 55, 65, 255}, 5},
	{"Old Mr Woodlouse", "woodlouse",
		"Antennae that fold away neatly when he rolls into a ball.",
		"\"They keep getting stuck in the door, as it were.\"",
		color.NRGBA{130, 130, 145, 255}, 1},
	{"Princess Dragonfly", "dragonfly",
		"Antennae tipped with dewdrops, refreshed every dawn.",
		"\"A princess must sparkle before breakfast.\"",
		color.NRGBA{60, 170, 190, 255}, 2},
	{"The Earwig Committee", "earwigs",
		"A formal enquiry into why everyone thinks they like ears.",
		"\"We do not. We would like it in writing.\"",
		color.NRGBA{140, 100, 60, 255}, 3},
	{"Brother Bumblebee", "bumblebee",
		"Antennae that point at the nearest flower, politely.",
		"\"I get distracted, Minister. So many flowers.\"",
		color.NRGBA{240, 190, 60, 255}, 0},
	{"The Glow-Worm Night Watch", "glow-worm",
		"Antennae that glow only on Tuesdays, to save on moonlight.",
		"\"The moon does most of the work anyway.\"",
		color.NRGBA{150, 220, 110, 255}, 5},
	{"Nobody In Particular", "mystery bug",
		"Antennae so silly that this Ministry must approve itself.",
		"\"Sign here, Minister. And here. And just here.\"",
		color.NRGBA{190, 110, 200, 255}, 4},
}

type stampKind int

const (
	stampNone stampKind = iota
	stampApproved
	stampDenied
	stampMoonlit
)

func (s stampKind) label() string {
	switch s {
	case stampApproved:
		return "APPROVED"
	case stampDenied:
		return "DENIED"
	case stampMoonlit:
		return "MOONLIT"
	}
	return ""
}

func (s stampKind) col() color.NRGBA {
	switch s {
	case stampApproved:
		return color.NRGBA{40, 150, 70, 255}
	case stampDenied:
		return color.NRGBA{200, 40, 50, 255}
	case stampMoonlit:
		return color.NRGBA{70, 90, 210, 255}
	}
	return color.NRGBA{0, 0, 0, 255}
}

type game struct {
	idx       int // 0..11 current, 12 = end screen
	verdicts  []stampKind
	current   stampKind // stamp on the petition in front of you
	stampedAt time.Time
	bow       float64 // petitioner bowing animation phase seed
	msg       string
}

func newGame() *game {
	return &game{msg: "The Minister will see you now. Stamp wisely — or sillily."}
}

func (g *game) reset() { *g = *newGame() }

func (g *game) stamp(s stampKind) {
	if g.idx >= len(petitions) || g.current != stampNone {
		return
	}
	g.current = s
	g.stampedAt = time.Now()
	p := petitions[g.idx]
	switch {
	case g.idx == 4 && s == stampApproved:
		g.msg = "That Old Dashed Slug bows so low her dashes nearly touch the carpet."
	case g.idx == 4 && s == stampMoonlit:
		g.msg = "Moonlit! She glides home leaving a dashed silver trail of joy."
	case g.idx == 4 && s == stampDenied:
		g.msg = "Denied?! She glides out slowly. Very, very slowly. Dashed slowly."
	case s == stampApproved:
		g.msg = fmt.Sprintf("%s does a little six-legged jig.", p.who)
	case s == stampDenied:
		g.msg = fmt.Sprintf("%s sighs and shuffles out, antennae drooping.", p.who)
	case s == stampMoonlit:
		g.msg = fmt.Sprintf("%s gasps — moonlit! The rarest stamp of all.", p.who)
	}
}

func (g *game) next() {
	if g.current == stampNone || g.idx >= len(petitions) {
		return
	}
	g.verdicts = append(g.verdicts, g.current)
	g.current = stampNone
	g.idx++
	if g.idx == 4 {
		g.msg = "A hush falls. Petition five... That Old Dashed Slug gets her audience."
	} else if g.idx < len(petitions) {
		g.msg = fmt.Sprintf("Petition %d of 12. Next petitioner, please.", g.idx+1)
	} else {
		g.msg = "The Ministry closes for the day. Tea is served."
	}
}

func (g *game) tally(s stampKind) int {
	n := 0
	for _, v := range g.verdicts {
		if v == s {
			n++
		}
	}
	return n
}

func (g *game) verdict() string {
	a, d, m := g.tally(stampApproved), g.tally(stampDenied), g.tally(stampMoonlit)
	switch {
	case m >= 6:
		return "Verdict: A MOONLIT MINISTRY. The moon itself sends its regards."
	case a >= 9:
		return "Verdict: A GENEROUS MINISTRY. Antennae everywhere rejoice."
	case d >= 9:
		return "Verdict: A VERY STERN MINISTRY. The queue outside is muttering."
	case a > d && a > m:
		return "Verdict: A KINDLY MINISTRY, with a dash of moonlight."
	case d > a:
		return "Verdict: A CAREFUL MINISTRY. Forms were filled. Twice."
	default:
		return "Verdict: A PERFECTLY SILLY MINISTRY. As it should be."
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-005"))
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
	var approveBtn, denyBtn, moonBtn, nextBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if approveBtn.Clicked(gtx) {
				g.stamp(stampApproved)
			}
			if denyBtn.Clicked(gtx) {
				g.stamp(stampDenied)
			}
			if moonBtn.Clicked(gtx) {
				g.stamp(stampMoonlit)
			}
			if nextBtn.Clicked(gtx) {
				g.next()
			}
			if resetBtn.Clicked(gtx) {
				g.reset()
			}
			layoutApp(gtx, th, g, &approveBtn, &denyBtn, &moonBtn, &nextBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol = color.NRGBA{48, 42, 78, 255}
	cream = color.NRGBA{250, 243, 214, 255}
	gold  = color.NRGBA{245, 197, 66, 255}
	dark  = color.NRGBA{35, 28, 18, 255}
	paper = color.NRGBA{250, 243, 214, 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	approveBtn, denyBtn, moonBtn, nextBtn, resetBtn *widget.Clickable) layout.Dimensions {
	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	done := g.idx >= len(petitions)
	header := ""
	if done {
		header = "all twelve petitions heard"
	} else {
		header = fmt.Sprintf("petition %d of 12 · approved %d · denied %d · moonlit %d",
			g.idx+1, g.tally(stampApproved), g.tally(stampDenied), g.tally(stampMoonlit))
	}
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-005")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Ministry of Silly Antennae — Bugs are free !!!")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H6(th, header)
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				area := clip.RRect{Rect: image.Rectangle{Max: size}, SE: 24, SW: 24, NE: 24, NW: 24}.Push(gtx.Ops)
				event.Op(gtx.Ops, g)
				for {
					ev, ok := gtx.Event(pointer.Filter{Target: g, Kinds: pointer.Press})
					if !ok {
						break
					}
					if pe, isPtr := ev.(pointer.Event); isPtr && pe.Kind == pointer.Press {
						// tapping the petitioner makes them bow / wiggle
						g.bow = float64(time.Now().UnixMilli()) / 1000
						if !done && g.current == stampNone {
							g.msg = petitions[g.idx].plea
						}
					}
				}
				if done {
					drawEnd(gtx, th, g, size)
				} else {
					drawOffice(gtx, th, g, size)
				}
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(th, g.msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				btn := func(c *widget.Clickable, label string, bg color.NRGBA) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background, b.Color = bg, cream
						if bg == gold {
							b.Color = dark
						}
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(14)
						return layout.UniformInset(unit.Dp(3)).Layout(gtx, b.Layout)
					})
				}
				if done {
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						btn(resetBtn, "Hold another Ministry day", gold))
				}
				if g.current != stampNone {
					label := "Next petitioner"
					if g.idx == len(petitions)-1 {
						label = "Close the Ministry"
					}
					return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
						btn(nextBtn, label, gold), btn(resetBtn, "Reset", color.NRGBA{110, 100, 140, 255}))
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(approveBtn, "APPROVED", stampApproved.col()),
					btn(denyBtn, "DENIED", stampDenied.col()),
					btn(moonBtn, "MOONLIT", stampMoonlit.col()))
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

func textAt(gtx layout.Context, th *material.Theme, x, y float32, s string, c color.NRGBA, sp float32) {
	defer op.Offset(image.Pt(int(x), int(y))).Push(gtx.Ops).Pop()
	l := material.Body1(th, s)
	l.Color = c
	l.TextSize = unit.Sp(sp)
	l.Layout(gtx)
}

func drawOffice(gtx layout.Context, th *material.Theme, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000
	p := petitions[g.idx]

	// office wall, window with moon, carpet
	paint.FillShape(gtx.Ops, color.NRGBA{86, 74, 120, 255}, clip.Rect{Max: size}.Op())
	paint.FillShape(gtx.Ops, color.NRGBA{120, 44, 62, 255}, clip.Rect{
		Min: image.Pt(0, int(H*0.78)), Max: size}.Op())
	// window
	wx, wy := W*0.78, H*0.06
	paint.FillShape(gtx.Ops, color.NRGBA{30, 32, 70, 255}, clip.Rect{
		Min: image.Pt(int(wx), int(wy)), Max: image.Pt(int(wx+W*0.17), int(wy+H*0.24))}.Op())
	ellipse(gtx, wx+W*0.12, wy+H*0.07, 16*u, 16*u, color.NRGBA{250, 240, 200, 255})
	ellipse(gtx, wx+W*0.12-7*u, wy+H*0.07-3*u, 13*u, 13*u, color.NRGBA{30, 32, 70, 255})
	// framed motto on the wall
	paint.FillShape(gtx.Ops, gold, clip.Rect{
		Min: image.Pt(int(W*0.05), int(H*0.05)), Max: image.Pt(int(W*0.52), int(H*0.15))}.Op())
	paint.FillShape(gtx.Ops, paper, clip.Rect{
		Min: image.Pt(int(W*0.05+5*u), int(H*0.05+5*u)), Max: image.Pt(int(W*0.52-5*u), int(H*0.15-5*u))}.Op())
	textAt(gtx, th, W*0.08, H*0.075, "Bugs are free !!!", dark, 15)

	// petitioner, bowing gently (more after a tap)
	bow := float32(math.Sin(now*1.6)) * 4 * u
	if g.bow > 0 {
		if dt := now - g.bow; dt < 0.8 {
			bow += float32(math.Sin(dt/0.8*math.Pi)) * 16 * u
		}
	}
	cx, cy := W*0.5, H*0.46+bow
	drawPetitioner(gtx, p, cx, cy, u, now, g.current)

	// name plate
	textAt(gtx, th, W*0.5-110*u, H*0.62, p.who+" ("+p.kind+")", cream, 16)

	// the petition paper on the desk
	px0, py0 := W*0.07, H*0.68
	px1, py1 := W*0.93, H*0.97
	paint.FillShape(gtx.Ops, color.NRGBA{120, 80, 45, 255}, clip.Rect{ // desk edge
		Min: image.Pt(0, int(py0-8*u)), Max: image.Pt(size.X, int(py0+2*u))}.Op())
	paint.FillShape(gtx.Ops, paper, clip.RRect{
		Rect: image.Rect(int(px0), int(py0), int(px1), int(py1)),
		SE:   10, SW: 10, NE: 10, NW: 10}.Op(gtx.Ops))
	func() {
		defer op.Offset(image.Pt(int(px0+14*u), int(py0+10*u))).Push(gtx.Ops).Pop()
		gtx.Constraints.Max.X = int(px1 - px0 - 28*u)
		l := material.Body1(th, fmt.Sprintf("Petition %d: %s", g.idx+1, p.request))
		l.Color = dark
		l.TextSize = unit.Sp(16)
		l.Layout(gtx)
	}()
	// faint ruled lines
	for i := 0; i < 3; i++ {
		y := py0 + (52+float32(i)*22)*u
		if y < py1-14*u {
			stroke(gtx, []f32.Point{{px0 + 14*u, y}, {px1 - 14*u, y}}, 1.5*u,
				color.NRGBA{200, 190, 160, 255})
		}
	}

	// the stamp, slamming down with a little squash
	if g.current != stampNone {
		age := time.Since(g.stampedAt).Seconds()
		scale := float32(1)
		if age < 0.18 {
			scale = 1.6 - float32(age/0.18)*0.6
		}
		c := g.current.col()
		sx, sy := W*0.5, (py0+py1)/2+16*u
		hw, hh := 105*u*scale, 30*u*scale
		// rotate stamp a touch for authenticity
		tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(sx, sy), -0.10)).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, c, clip.RRect{
			Rect: image.Rect(int(sx-hw), int(sy-hh), int(sx+hw), int(sy+hh)),
			SE:   8, SW: 8, NE: 8, NW: 8}.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, paper, clip.RRect{
			Rect: image.Rect(int(sx-hw+6*u), int(sy-hh+6*u), int(sx+hw-6*u), int(sy+hh-6*u)),
			SE:   6, SW: 6, NE: 6, NW: 6}.Op(gtx.Ops))
		func() {
			defer op.Offset(image.Pt(int(sx-78*u*scale), int(sy-17*u*scale))).Push(gtx.Ops).Pop()
			l := material.H5(th, g.current.label())
			l.Color = c
			l.TextSize = unit.Sp(30 * scale)
			l.Layout(gtx)
		}()
		tr.Pop()
		if g.current == stampMoonlit {
			// moonbeams + sparkles for the rarest stamp
			for i := 0; i < 8; i++ {
				a := float64(i) * math.Pi / 4
				r := (60 + 18*float32(math.Sin(now*5+float64(i)))) * u
				ellipse(gtx, sx+float32(math.Cos(a))*r*1.6, sy+float32(math.Sin(a))*r*0.7,
					4*u, 4*u, gold)
			}
		}
	}
}

func drawPetitioner(gtx layout.Context, p petition, cx, cy, u float32, now float64, verdict stampKind) {
	body := p.body
	droop := float32(0)
	if verdict == stampDenied {
		droop = 14 * u
	}
	if p.kind == "slug" {
		// That Old Dashed Slug herself: amber, dashed silver trail behind
		for i := 0; i < 6; i++ {
			if i%2 == 1 {
				continue
			}
			ellipse(gtx, cx-(70+float32(i)*26)*u, cy+44*u, 11*u, 4*u,
				color.NRGBA{210, 225, 245, 200})
		}
		ellipse(gtx, cx, cy+34*u, 74*u, 20*u, color.NRGBA{246, 205, 150, 255})
		for i := 0; i < 6; i++ {
			t := float32(i) / 5
			ellipse(gtx, cx+(38-76*t)*u, cy+(16-10*float32(math.Sin(float64(t)*math.Pi)))*u,
				(30-14*t)*u, (24-10*t)*u, body)
		}
		ellipse(gtx, cx+52*u, cy+2*u, 24*u, 20*u, body)
		// eye stalks = her antennae, with silver dashes
		for _, s := range []float32{-1, 1} {
			base := f32.Pt(cx+58*u, cy-12*u)
			tip := f32.Pt(cx+72*u, cy+(-52+s*10)*u+droop)
			stroke(gtx, []f32.Point{base, tip}, 6*u, body)
			for d := 1; d <= 3; d++ {
				f := float32(d) / 4
				ellipse(gtx, base.X+(tip.X-base.X)*f, base.Y+(tip.Y-base.Y)*f,
					4*u, 4*u, color.NRGBA{210, 225, 245, 255})
			}
			ellipse(gtx, tip.X, tip.Y, 9*u, 9*u, cream)
			ellipse(gtx, tip.X+3*u, tip.Y, 4*u, 4*u, dark)
		}
		ellipse(gtx, cx+46*u, cy+14*u, 8*u, 6*u, color.NRGBA{245, 150, 150, 180})
		return
	}
	// generic petitioner bug: body, head, legs, silly antennae by style
	for _, s := range []float32{-1, 1} {
		for i := 0; i < 3; i++ {
			y := cy + (8+float32(i)*14)*u
			stroke(gtx, []f32.Point{{cx + s*34*u, y}, {cx + s*58*u, y + 16*u}}, 5*u, body)
		}
	}
	ellipse(gtx, cx, cy+6*u, 48*u, 42*u, body)
	ellipse(gtx, cx, cy-42*u, 30*u, 27*u, body)
	// belly / spots
	ellipse(gtx, cx, cy+18*u, 30*u, 24*u, color.NRGBA{255, 255, 255, 70})
	if p.kind == "ladybird" {
		for _, sp := range []f32.Point{{-22, -4}, {22, -4}, {-14, 20}, {14, 20}, {0, 6}} {
			ellipse(gtx, cx+sp.X*u, cy+sp.Y*u, 7*u, 7*u, dark)
		}
	}
	if p.kind == "bumblebee" {
		for _, yy := range []float32{-12, 8, 28} {
			ellipse(gtx, cx, cy+yy*u, 46*u, 8*u, dark)
		}
	}
	// wings for moths / dragonfly / bee
	if p.kind == "moths" || p.kind == "dragonfly" || p.kind == "bumblebee" {
		flap := float32(math.Sin(now*10)) * 8 * u
		ellipse(gtx, cx-58*u, cy-24*u-flap, 34*u, 14*u, color.NRGBA{220, 235, 255, 150})
		ellipse(gtx, cx+58*u, cy-24*u-flap, 34*u, 14*u, color.NRGBA{220, 235, 255, 150})
	}
	// eyes: hopeful, or droopy if denied
	eyeY := cy - 46*u + droop*0.4
	ellipse(gtx, cx-11*u, eyeY, 8*u, 10*u, cream)
	ellipse(gtx, cx+11*u, eyeY, 8*u, 10*u, cream)
	ellipse(gtx, cx-11*u, eyeY+2*u, 4*u, 5*u, dark)
	ellipse(gtx, cx+11*u, eyeY+2*u, 4*u, 5*u, dark)
	// smile or wobble
	var path clip.Path
	path.Begin(gtx.Ops)
	if verdict == stampDenied {
		path.MoveTo(f32.Pt(cx-10*u, cy-22*u))
		path.QuadTo(f32.Pt(cx, cy-30*u), f32.Pt(cx+10*u, cy-22*u))
	} else {
		path.MoveTo(f32.Pt(cx-10*u, cy-26*u))
		path.QuadTo(f32.Pt(cx, cy-16*u), f32.Pt(cx+10*u, cy-26*u))
	}
	paint.FillShape(gtx.Ops, dark, clip.Stroke{Path: path.End(), Width: 3 * u}.Op())

	// silly antennae, six styles
	wig := float32(math.Sin(now*2.6)) * 5 * u
	for _, s := range []float32{-1, 1} {
		base := f32.Pt(cx+s*12*u, cy-66*u)
		switch p.style {
		case 0: // musical curls
			var pts []f32.Point
			for i := 0; i <= 16; i++ {
				t := float32(i) / 16
				pts = append(pts, f32.Pt(
					base.X+s*(10+44*t)*u+wig*t,
					base.Y-(52*t)*u+droop*t+float32(math.Sin(float64(t)*9))*7*u))
			}
			stroke(gtx, pts, 4*u, dark)
			ellipse(gtx, pts[16].X, pts[16].Y, 8*u, 8*u, gold)
		case 1: // parade-straight with pom-poms
			tip := f32.Pt(base.X+s*26*u+wig, base.Y-62*u+droop)
			stroke(gtx, []f32.Point{base, tip}, 4.5*u, dark)
			ellipse(gtx, tip.X, tip.Y, 11*u, 11*u, color.NRGBA{230, 80, 110, 255})
		case 2: // scarf loops
			var pts []f32.Point
			for i := 0; i <= 20; i++ {
				t := float32(i) / 20
				a := float64(t) * math.Pi * 2
				pts = append(pts, f32.Pt(
					base.X+s*30*u+float32(math.Cos(a))*20*u+wig*0.5,
					base.Y-44*u+float32(math.Sin(a))*20*u+droop))
			}
			stroke(gtx, pts, 5*u, color.NRGBA{200, 60, 90, 255})
		case 3: // extra-long, with a bend
			mid := f32.Pt(base.X+s*34*u, base.Y-58*u+droop*0.5)
			tip := f32.Pt(base.X+s*66*u+wig, base.Y-44*u+droop)
			stroke(gtx, []f32.Point{base, mid, tip}, 4*u, dark)
			ellipse(gtx, tip.X, tip.Y, 7*u, 7*u, gold)
		case 4: // dashed antennae (in honour of petition five)
			tip := f32.Pt(base.X+s*40*u+wig, base.Y-58*u+droop)
			for d := 0; d < 5; d++ {
				if d%2 == 1 {
					continue
				}
				f0, f1 := float32(d)/5, float32(d+1)/5
				stroke(gtx, []f32.Point{
					{base.X + (tip.X-base.X)*f0, base.Y + (tip.Y-base.Y)*f0},
					{base.X + (tip.X-base.X)*f1, base.Y + (tip.Y-base.Y)*f1},
				}, 5*u, color.NRGBA{210, 225, 245, 255})
			}
			ellipse(gtx, tip.X, tip.Y, 8*u, 8*u, color.NRGBA{210, 225, 245, 255})
		default: // glowing tips
			tip := f32.Pt(base.X+s*36*u+wig, base.Y-56*u+droop)
			stroke(gtx, []f32.Point{base, tip}, 4*u, dark)
			glow := 13 + float32(math.Sin(now*4))*4
			ellipse(gtx, tip.X, tip.Y, glow*u, glow*u, color.NRGBA{255, 240, 150, 90})
			ellipse(gtx, tip.X, tip.Y, 8*u, 8*u, color.NRGBA{255, 240, 150, 255})
		}
	}
}

func drawEnd(gtx layout.Context, th *material.Theme, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000
	paint.FillShape(gtx.Ops, color.NRGBA{86, 74, 120, 255}, clip.Rect{Max: size}.Op())
	// big moon + stars
	ellipse(gtx, W*0.82, H*0.13, 34*u, 34*u, color.NRGBA{250, 240, 200, 255})
	ellipse(gtx, W*0.82-14*u, H*0.13-6*u, 28*u, 28*u, color.NRGBA{86, 74, 120, 255})
	for i := 0; i < 14; i++ {
		x := W * float32((i*37)%90+5) / 100
		y := H * float32((i*23)%40+4) / 100
		r := (2 + float32(math.Sin(now*3+float64(i)))*1.2) * u
		ellipse(gtx, x, y, r, r, cream)
	}
	// certificate paper
	px0, py0, px1, py1 := W*0.06, H*0.24, W*0.94, H*0.94
	paint.FillShape(gtx.Ops, gold, clip.RRect{
		Rect: image.Rect(int(px0), int(py0), int(px1), int(py1)),
		SE:   14, SW: 14, NE: 14, NW: 14}.Op(gtx.Ops))
	paint.FillShape(gtx.Ops, paper, clip.RRect{
		Rect: image.Rect(int(px0+7*u), int(py0+7*u), int(px1-7*u), int(py1-7*u)),
		SE:   10, SW: 10, NE: 10, NW: 10}.Op(gtx.Ops))
	lines := []struct {
		s  string
		sp float32
		c  color.NRGBA
	}{
		{"The Ministry has spoken.", 20, dark},
		{"", 10, dark},
		{fmt.Sprintf("APPROVED:  %d", g.tally(stampApproved)), 19, stampApproved.col()},
		{fmt.Sprintf("DENIED:  %d", g.tally(stampDenied)), 19, stampDenied.col()},
		{fmt.Sprintf("MOONLIT:  %d", g.tally(stampMoonlit)), 19, stampMoonlit.col()},
		{"", 10, dark},
	}
	y := py0 + 26*u
	for _, ln := range lines {
		if ln.s != "" {
			textAt(gtx, th, px0+26*u, y, ln.s, ln.c, ln.sp)
		}
		y += (ln.sp + 12) * u
	}
	func() {
		defer op.Offset(image.Pt(int(px0+26*u), int(y))).Push(gtx.Ops).Pop()
		gtx.Constraints.Max.X = int(px1 - px0 - 52*u)
		l := material.Body1(th, g.verdict())
		l.Color = dark
		l.TextSize = unit.Sp(17)
		l.Layout(gtx)
	}()
	// slug's verdict remembered specially
	if len(g.verdicts) >= 5 {
		textAt(gtx, th, px0+26*u, py1-64*u,
			"That Old Dashed Slug was: "+g.verdicts[4].label(), dark, 15)
	}
	textAt(gtx, th, px0+26*u, py1-36*u, "Bugs are free !!!", stampMoonlit.col(), 16)
	// a row of the twelve stamps as dots
	for i, v := range g.verdicts {
		x := px0 + 34*u + float32(i)*(px1-px0-68*u)/11
		ellipse(gtx, x, py1-92*u, 9*u, 9*u, v.col())
	}
}

// BUGAPP-004 — The Bug Orchestra.
// You are the conductor. Tap a section of the orchestra to bring it
// in or hush it, set the tempo, and watch the notes float up.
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

type section struct {
	name    string
	players string
	on      bool
	body    color.NRGBA
	accent  color.NRGBA
	note    color.NRGBA
}

type noteP struct {
	x, y  float32 // normalised stage coords
	vy    float32
	drift float32
	born  time.Time
	c     color.NRGBA
	big   bool
}

type game struct {
	sections [3]section
	tempo    int // beats per minute
	playing  bool
	beat     float64 // fractional beats elapsed
	lastBeat int
	notes    []noteP
	bar      int
	msg      string
	last     time.Time
	rng      *rand.Rand
}

func newGame() *game {
	return &game{
		sections: [3]section{
			{"STRINGS", "cricket violins", true,
				color.NRGBA{70, 170, 90, 255}, color.NRGBA{160, 90, 40, 255},
				color.NRGBA{150, 255, 180, 255}},
			{"BRASS", "beetle trumpets", false,
				color.NRGBA{90, 80, 190, 255}, color.NRGBA{245, 197, 66, 255},
				color.NRGBA{255, 220, 110, 255}},
			{"PERCUSSION", "ladybird drums", false,
				color.NRGBA{205, 55, 65, 255}, color.NRGBA{250, 240, 210, 255},
				color.NRGBA{255, 170, 180, 255}},
		},
		tempo:   96,
		playing: true,
		msg:     "Tap a section to bring it in or hush it, Maestro.",
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (g *game) reset() { *g = *newGame() }

func (g *game) active() int {
	n := 0
	for _, s := range g.sections {
		if s.on {
			n++
		}
	}
	return n
}

func (g *game) toggle(i int) {
	g.sections[i].on = !g.sections[i].on
	s := g.sections[i]
	switch {
	case s.on && g.active() == 3:
		g.msg = "TUTTI! The whole Bug Orchestra roars (politely)."
	case s.on:
		g.msg = fmt.Sprintf("%s in — the %s join the music.", s.name, s.players)
	case g.active() == 0:
		g.msg = "Silence. A very avant-garde piece. Tap a section."
	default:
		g.msg = fmt.Sprintf("%s hushed. The %s rest their wings.", s.name, s.players)
	}
	if s.on {
		g.playing = true
	}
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
	if g.playing && g.active() > 0 {
		g.beat += dt * float64(g.tempo) / 60.0
		if int(g.beat) != g.lastBeat {
			g.lastBeat = int(g.beat)
			g.bar = g.lastBeat/4 + 1
			// spawn a note from each active section on the beat
			for i, s := range g.sections {
				if !s.on {
					continue
				}
				count := 1
				if i == 2 {
					count = 2 // percussion is enthusiastic
				}
				for k := 0; k < count; k++ {
					g.notes = append(g.notes, noteP{
						x:     0.15 + g.rng.Float32()*0.7,
						y:     0.16 + float32(i)*0.30,
						vy:    0.10 + g.rng.Float32()*0.08,
						drift: (g.rng.Float32() - 0.5) * 0.05,
						born:  now, c: s.note, big: g.rng.Intn(4) == 0,
					})
				}
			}
		}
	}
	kept := g.notes[:0]
	for _, n := range g.notes {
		age := now.Sub(n.born).Seconds()
		n.y -= n.vy * float32(dt)
		n.x += n.drift * float32(dt)
		if age < 2.6 && n.y > -0.05 {
			kept = append(kept, n)
		}
	}
	g.notes = kept
	if len(g.notes) > 120 {
		g.notes = g.notes[len(g.notes)-120:]
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-004"))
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
	var slowBtn, fastBtn, tuttiBtn, hushBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.step(e.Now)
			if slowBtn.Clicked(gtx) && g.tempo > 40 {
				g.tempo -= 8
				g.msg = fmt.Sprintf("Tempo %d — a stately garden stroll.", g.tempo)
			}
			if fastBtn.Clicked(gtx) && g.tempo < 184 {
				g.tempo += 8
				g.msg = fmt.Sprintf("Tempo %d — the beetles are puffing!", g.tempo)
			}
			if tuttiBtn.Clicked(gtx) {
				for i := range g.sections {
					g.sections[i].on = true
				}
				g.playing = true
				g.msg = "TUTTI! Everybody in. Mind the ladybirds."
			}
			if hushBtn.Clicked(gtx) {
				for i := range g.sections {
					g.sections[i].on = false
				}
				g.msg = "Hush... the hall holds its breath."
			}
			if resetBtn.Clicked(gtx) {
				g.reset()
			}
			layoutApp(gtx, th, g, &slowBtn, &fastBtn, &tuttiBtn, &hushBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol = color.NRGBA{52, 18, 34, 255}
	cream = color.NRGBA{250, 243, 214, 255}
	gold  = color.NRGBA{245, 197, 66, 255}
	dark  = color.NRGBA{35, 20, 16, 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	slowBtn, fastBtn, tuttiBtn, hushBtn, resetBtn *widget.Clickable) layout.Dimensions {
	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	beatInBar := g.lastBeat%4 + 1
	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-004")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Bug Orchestra — Bugs are free !!!")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H6(th, fmt.Sprintf("tempo %d bpm · bar %d · beat %d of 4 · %d section(s) playing",
							g.tempo, g.bar, beatInBar, g.active()))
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
						// top strip is the conductor; below it, three section rows
						relY := pe.Position.Y / float32(size.Y)
						if relY > 0.14 {
							idx := int((relY - 0.14) / 0.86 * 3)
							if idx > 2 {
								idx = 2
							}
							g.toggle(idx)
						} else {
							g.playing = !g.playing
							if g.playing {
								g.msg = "And... play! Tap the conductor to pause."
							} else {
								g.msg = "Paused. Baton down. Tap the conductor to resume."
							}
						}
					}
				}
				drawStage(gtx, th, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(th, g.msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				btn := func(c *widget.Clickable, label string) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background, b.Color = gold, dark
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(15)
						return layout.UniformInset(unit.Dp(3)).Layout(gtx, b.Layout)
					})
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(slowBtn, "Slower"), btn(fastBtn, "Faster"),
					btn(tuttiBtn, "Tutti!"), btn(hushBtn, "Hush"),
					btn(resetBtn, "Reset"))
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

func dim(c color.NRGBA) color.NRGBA {
	return color.NRGBA{c.R / 3, c.G / 3, c.B / 3, 255}
}

func drawStage(gtx layout.Context, th *material.Theme, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000
	// stage floor bands + curtain sides
	paint.FillShape(gtx.Ops, color.NRGBA{74, 44, 34, 255},
		clip.Rect{Max: size}.Op())
	for i := 0; i < 3; i++ {
		y0 := H * (0.14 + float32(i)*0.86/3)
		y1 := H * (0.14 + float32(i+1)*0.86/3)
		c := color.NRGBA{92, 58, 40, 255}
		if i%2 == 1 {
			c = color.NRGBA{82, 50, 36, 255}
		}
		if g.sections[i].on {
			c = color.NRGBA{118, 76, 46, 255}
		}
		paint.FillShape(gtx.Ops, c, clip.Rect{
			Min: image.Pt(0, int(y0)), Max: image.Pt(size.X, int(y1)+1)}.Op())
		stroke(gtx, []f32.Point{{0, y0}, {W, y0}}, 2*u, gold)
	}
	for _, x := range []float32{0, W - 18*u} {
		paint.FillShape(gtx.Ops, color.NRGBA{130, 26, 48, 255}, clip.Rect{
			Min: image.Pt(int(x), 0), Max: image.Pt(int(x+18*u), size.Y)}.Op())
	}

	// conductor (top centre): a beetle maestro with a swinging baton
	cx, cy := W/2, H*0.075
	ellipse(gtx, cx, cy+10*u, 30*u, 22*u, color.NRGBA{40, 40, 70, 255}) // tails
	ellipse(gtx, cx, cy-12*u, 17*u, 15*u, color.NRGBA{90, 170, 90, 255})
	ellipse(gtx, cx-6*u, cy-14*u, 4*u, 5*u, cream)
	ellipse(gtx, cx+6*u, cy-14*u, 4*u, 5*u, cream)
	ellipse(gtx, cx-6*u, cy-13*u, 2*u, 2.5*u, dark)
	ellipse(gtx, cx+6*u, cy-13*u, 2*u, 2.5*u, dark)
	// bow tie
	ellipse(gtx, cx-7*u, cy+3*u, 7*u, 4*u, color.NRGBA{205, 55, 65, 255})
	ellipse(gtx, cx+7*u, cy+3*u, 7*u, 4*u, color.NRGBA{205, 55, 65, 255})
	// baton swings with the beat; still when paused / silent
	swing := 0.0
	if g.playing && g.active() > 0 {
		swing = math.Sin(g.beat * math.Pi) // down-up each beat
	}
	hand := f32.Pt(cx+26*u, cy+6*u)
	tip := f32.Pt(cx+(58+float32(swing)*16)*u, cy+(-26+float32(math.Abs(swing))*30)*u)
	stroke(gtx, []f32.Point{{cx + 14*u, cy + 8*u}, hand}, 6*u, color.NRGBA{90, 170, 90, 255})
	stroke(gtx, []f32.Point{hand, tip}, 3*u, cream)
	ellipse(gtx, tip.X, tip.Y, 4*u, 4*u, gold)
	// other arm raised for expression
	stroke(gtx, []f32.Point{{cx - 14*u, cy + 8*u},
		{cx - 40*u, cy - 8*u + float32(swing)*8*u}}, 6*u, color.NRGBA{90, 170, 90, 255})

	// the three sections, four bugs each
	for i, s := range g.sections {
		rowY := H * (0.14 + (float32(i)+0.58)*0.86/3)
		labelY := H * (0.14 + (float32(i)+0.16)*0.86/3)
		// section label, drawn as material text offset into place
		func() {
			defer op.Offset(image.Pt(int(26*u), int(labelY-12*u))).Push(gtx.Ops).Pop()
			state := " — tap to bring in"
			if s.on {
				state = " — PLAYING (tap to hush)"
			}
			l := material.Body1(th, s.name+" · "+s.players+state)
			if s.on {
				l.Color = gold
			} else {
				l.Color = color.NRGBA{200, 180, 160, 255}
			}
			l.TextSize = unit.Sp(14)
			l.Layout(gtx)
		}()
		for k := 0; k < 4; k++ {
			bx := W * (0.20 + float32(k)*0.20)
			bob := float32(0)
			if s.on && g.playing {
				bob = float32(math.Abs(math.Sin(g.beat*math.Pi+float64(k)*0.7))) * -7 * u
			}
			drawPlayer(gtx, i, bx, rowY+bob, u, s, now, k)
		}
	}

	// floating music notes
	for _, n := range g.notes {
		age := float32(time.Since(n.born).Seconds())
		c := n.c
		alpha := 255 - int(age/2.6*200)
		if alpha < 0 {
			alpha = 0
		}
		c.A = uint8(alpha)
		nx, ny := n.x*W, n.y*H
		r := 8 * u
		if n.big {
			r = 12 * u
		}
		ellipse(gtx, nx, ny, r, r*0.75, c)                                         // note head
		stroke(gtx, []f32.Point{{nx + r*0.9, ny}, {nx + r*0.9, ny - r*3}}, 3*u, c) // stem
		ellipse(gtx, nx+r*1.5, ny-r*2.8, r*0.7, r*0.45, c)                         // flag
	}
}

func drawPlayer(gtx layout.Context, sectionIdx int, cx, cy, u float32, s section, now float64, k int) {
	body, accent := s.body, s.accent
	if !s.on {
		body, accent = dim(body), dim(accent)
	}
	// music stand
	stroke(gtx, []f32.Point{{cx, cy + 34*u}, {cx, cy + 12*u}}, 3*u, dark)
	paint.FillShape(gtx.Ops, cream, clip.Rect{
		Min: image.Pt(int(cx-16*u), int(cy+2*u)),
		Max: image.Pt(int(cx+16*u), int(cy+18*u))}.Op())
	// body + head
	ellipse(gtx, cx, cy-8*u, 20*u, 17*u, body)
	ellipse(gtx, cx, cy-30*u, 12*u, 11*u, body)
	ellipse(gtx, cx-4.5*u, cy-32*u, 3.5*u, 4.5*u, cream)
	ellipse(gtx, cx+4.5*u, cy-32*u, 3.5*u, 4.5*u, cream)
	ellipse(gtx, cx-4.5*u, cy-31*u, 1.8*u, 2.2*u, dark)
	ellipse(gtx, cx+4.5*u, cy-31*u, 1.8*u, 2.2*u, dark)
	// antennae
	wig := float32(math.Sin(now*3+float64(k))) * 3 * u
	if s.on {
		wig *= 2
	}
	stroke(gtx, []f32.Point{{cx - 5*u, cy - 40*u}, {cx - 14*u + wig, cy - 54*u}}, 2.5*u, body)
	stroke(gtx, []f32.Point{{cx + 5*u, cy - 40*u}, {cx + 14*u - wig, cy - 54*u}}, 2.5*u, body)
	ellipse(gtx, cx-14*u+wig, cy-54*u, 3.5*u, 3.5*u, accent)
	ellipse(gtx, cx+14*u-wig, cy-54*u, 3.5*u, 3.5*u, accent)

	switch sectionIdx {
	case 0: // strings: violin + bow sawing
		ellipse(gtx, cx-24*u, cy-18*u, 15*u, 10*u, accent)
		ellipse(gtx, cx-36*u, cy-22*u, 8*u, 7*u, accent)
		saw := float32(math.Sin(now*7+float64(k)*1.3)) * 8 * u
		if !s.on {
			saw = 0
		}
		stroke(gtx, []f32.Point{{cx + 2*u + saw, cy - 34*u}, {cx - 30*u + saw, cy - 6*u}}, 2.5*u, cream)
	case 1: // brass: trumpet with a big bell
		stroke(gtx, []f32.Point{{cx + 8*u, cy - 24*u}, {cx + 34*u, cy - 24*u}}, 6*u, accent)
		ellipse(gtx, cx+40*u, cy-24*u, 10*u, 14*u, accent)
		ellipse(gtx, cx+42*u, cy-24*u, 5*u, 9*u, gold)
		for v := 0; v < 3; v++ {
			ellipse(gtx, cx+(16+float32(v)*7)*u, cy-31*u, 3*u, 4*u, accent)
		}
	case 2: // percussion: drum + sticks
		ellipse(gtx, cx, cy+22*u, 24*u, 10*u, accent)
		paint.FillShape(gtx.Ops, color.NRGBA{170, 40, 50, 255}, clip.Rect{
			Min: image.Pt(int(cx-24*u), int(cy+22*u)),
			Max: image.Pt(int(cx+24*u), int(cy+36*u))}.Op())
		ellipse(gtx, cx, cy+36*u, 24*u, 8*u, color.NRGBA{140, 32, 42, 255})
		hit := float32(math.Abs(math.Sin(now*6+float64(k)))) * 10 * u
		if !s.on {
			hit = 0
		}
		stroke(gtx, []f32.Point{{cx - 18*u, cy - 6*u}, {cx - 10*u, cy + 14*u - hit}}, 3*u, accent)
		stroke(gtx, []f32.Point{{cx + 18*u, cy - 6*u}, {cx + 10*u, cy + 14*u - (10*u - hit)}}, 3*u, accent)
		// ladybird spots
		for _, sp := range []f32.Point{{-9, -12}, {9, -12}, {0, -4}} {
			ellipse(gtx, cx+sp.X*u, cy+sp.Y*u, 3.5*u, 3.5*u, dark)
		}
	}
}

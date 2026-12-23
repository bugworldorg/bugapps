// BUGAPP-009 — The Ninth Leg.
// A little bug has woken up with a ninth leg — a golden one, right in
// the middle. Tap the flashing leg in time with the beat to help them
// walk, then switch on DANCE mode and keep all nine legs in time.
// Mind the wobble meter! Bugs are free !!!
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

// Leg layout: 1-4 down the left, 5-8 down the right, 9 the golden
// newcomer in the middle.
var legNames = [9]string{
	"one", "two", "three", "four", "five", "six", "seven", "eight", "NINE",
}

type note struct {
	x, y float32
	born time.Time
	gold bool
}

type game struct {
	playing  bool
	dance    bool
	paused   bool
	phase    float64 // 0..1 through the current beat
	leg      int     // leg that must step this beat, 0..8
	tapped   bool
	lastLeg  int
	score    int
	combo    int
	best     int
	steps    int
	perfects int
	wobble   float64 // 0..100
	topple   float64 // seconds spent upside down
	distance float64 // metres walked/danced
	judge    string  // last judgement flash
	judgeT   float64
	msg      string
	notes    []note
	rng      *rand.Rand
	last     time.Time
	beatN    int
}

func newGame() *game {
	return &game{
		leg: 8, lastLeg: -1,
		rng: rand.New(rand.NewSource(time.Now().UnixNano())),
		msg: "Tap START, then tap the flashing leg as the ring closes!",
	}
}

func (g *game) reset() {
	dance := g.dance
	ng := newGame()
	ng.dance = dance
	*g = *ng
}

func (g *game) interval() float64 {
	if g.dance {
		return 0.62
	}
	return 0.95
}

func (g *game) nextLeg() int {
	// The ninth leg is the star: it comes up often, but never twice
	// in a row, and the other eight all get their turn.
	for {
		var n int
		if g.rng.Float64() < 0.30 {
			n = 8
		} else {
			n = g.rng.Intn(8)
		}
		if n != g.lastLeg {
			return n
		}
	}
}

func (g *game) start() {
	if g.playing {
		return
	}
	g.playing = true
	g.paused = false
	g.phase = 0
	g.tapped = false
	g.lastLeg = -1
	g.leg = g.nextLeg()
	g.msg = "Here we go — leg " + legNames[g.leg] + " first!"
}

func (g *game) toggleDance() {
	g.dance = !g.dance
	if g.dance {
		g.msg = "DANCE MODE! Faster beat, disco lights, nine-legged boogie!"
	} else {
		g.msg = "Back to a gentle walk. The ninth leg approves."
	}
}

func (g *game) tapLeg(i int, now time.Time) {
	if !g.playing || g.paused || g.topple > 0 {
		return
	}
	if g.tapped {
		return
	}
	if i != g.leg {
		g.combo = 0
		g.wobble += 9
		g.judge, g.judgeT = "Wrong leg!", 0.7
		g.msg = fmt.Sprintf("That was leg %s — we needed leg %s!",
			legNames[i], legNames[g.leg])
		g.checkTopple()
		return
	}
	g.tapped = true
	g.steps++
	// The ring closes at phase 0.82 — tap right then for PERFECT.
	err := math.Abs(g.phase - 0.82)
	mult := 1
	if g.dance {
		mult = 2
	}
	switch {
	case err < 0.13:
		g.perfects++
		g.combo++
		g.score += (100 + g.combo*10) * mult
		g.wobble -= 12
		g.judge, g.judgeT = "PERFECT!", 0.7
		if g.leg == 8 {
			g.msg = "The ninth leg lands PERFECTLY. Poetry in motion."
		} else {
			g.msg = "Perfect step! All nine legs in time."
		}
		g.notes = append(g.notes, note{
			x: 0.3 + g.rng.Float32()*0.4, y: 0.35,
			born: now, gold: g.leg == 8,
		})
	case err < 0.30:
		g.combo++
		g.score += (50 + g.combo*5) * mult
		g.wobble -= 6
		g.judge, g.judgeT = "Good!", 0.7
		g.msg = "Good step — keep the rhythm going."
	default:
		g.combo = 0
		g.score += 10 * mult
		g.wobble += 6
		g.judge, g.judgeT = "Wobbly…", 0.7
		g.msg = "A bit early/late — watch the ring close, then tap!"
	}
	if g.combo > g.best {
		g.best = g.combo
	}
	g.distance += 0.4
	if g.wobble < 0 {
		g.wobble = 0
	}
	g.checkTopple()
}

func (g *game) checkTopple() {
	if g.wobble >= 100 && g.topple <= 0 {
		g.topple = 1.6
		g.wobble = 45
		g.combo = 0
		g.score -= 150
		if g.score < 0 {
			g.score = 0
		}
		g.judge, g.judgeT = "TOPPLED!", 1.2
		g.msg = "Nine legs, one tumble! Up we get — shake it off."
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
	if g.judgeT > 0 {
		g.judgeT -= dt
	}
	kept := g.notes[:0]
	for _, n := range g.notes {
		if now.Sub(n.born) < 1400*time.Millisecond {
			n.y -= float32(dt) * 0.12
			kept = append(kept, n)
		}
	}
	g.notes = kept

	if !g.playing || g.paused {
		return
	}
	if g.topple > 0 {
		g.topple -= dt
		if g.topple <= 0 {
			g.phase = 0
			g.tapped = false
			g.leg = g.nextLeg()
			g.msg = "Back on all nine feet! Leg " + legNames[g.leg] + "…"
		}
		return
	}

	g.phase += dt / g.interval()
	g.wobble -= dt * 2.2 // steadiness returns between steps
	if g.wobble < 0 {
		g.wobble = 0
	}
	if g.phase >= 1 {
		g.phase -= 1
		g.beatN++
		if !g.tapped {
			g.combo = 0
			g.wobble += 17
			g.judge, g.judgeT = "Missed!", 0.7
			g.msg = "Leg " + legNames[g.leg] + " never stepped — wobble!"
			g.checkTopple()
			if g.topple > 0 {
				return
			}
		}
		g.lastLeg = g.leg
		g.leg = g.nextLeg()
		g.tapped = false
		if g.steps > 0 && g.steps%25 == 0 && g.tapped == false {
			// gentle encouragement, not every beat
		}
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-009"))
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
	var legBtns [9]widget.Clickable
	var startBtn, danceBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.step(e.Now)
			for i := range legBtns {
				if legBtns[i].Clicked(gtx) {
					if !g.playing {
						g.start()
					}
					g.tapLeg(i, e.Now)
				}
			}
			if startBtn.Clicked(gtx) {
				if g.playing {
					g.paused = !g.paused
				} else {
					g.start()
				}
			}
			if danceBtn.Clicked(gtx) {
				g.toggleDance()
			}
			if resetBtn.Clicked(gtx) {
				g.reset()
			}
			layoutApp(gtx, th, g, &legBtns, &startBtn, &danceBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol = color.NRGBA{R: 34, G: 24, B: 54, A: 255}    // plum night
	cream = color.NRGBA{R: 250, G: 243, B: 214, A: 255} // cream text
	gold  = color.NRGBA{R: 245, G: 197, B: 66, A: 255}  // the ninth leg
	dark  = color.NRGBA{R: 30, G: 26, B: 18, A: 255}    // dark on gold
	btnBg = color.NRGBA{R: 74, G: 58, B: 110, A: 255}   // leg buttons
	hotBg = color.NRGBA{R: 220, G: 90, B: 140, A: 255}  // flashing leg
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	legBtns *[9]widget.Clickable, startBtn, danceBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	mode := "Walking"
	if g.dance {
		mode = "DANCING"
	}
	status := fmt.Sprintf("Score %d · combo x%d (best x%d) · %d steps · %.0fm · %s",
		g.score, g.combo, g.best, g.steps, g.distance, mode)
	prompt := "Nine legs to keep in time — one of them is brand new."
	if g.playing && !g.paused {
		prompt = "Step leg " + legNames[g.leg] + " when the ring closes!"
		if g.leg == 8 {
			prompt = "THE NINTH LEG! Step it when the ring closes!"
		}
	}
	if g.paused {
		prompt = "Paused — the ninth leg is having a little rest."
	}

	return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-009")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Ninth Leg — Bugs are free !!!")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body1(th, status)
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body1(th, prompt)
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			// the stage (tap the bug to step the flashing leg)
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				area := clip.RRect{Rect: image.Rectangle{Max: size}, SE: 24, SW: 24, NE: 24, NW: 24}.Push(gtx.Ops)
				event.Op(gtx.Ops, g)
				for {
					ev, ok := gtx.Event(pointer.Filter{
						Target: g,
						Kinds:  pointer.Press,
					})
					if !ok {
						break
					}
					if _, isPtr := ev.(pointer.Event); isPtr {
						if !g.playing {
							g.start()
						} else {
							g.tapLeg(g.leg, time.Now())
						}
					}
				}
				drawStage(gtx, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(th, g.msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			// nine leg buttons: 1-4 | 9 | 5-8, the golden one in the middle
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				order := [9]int{0, 1, 2, 3, 8, 4, 5, 6, 7}
				kids := make([]layout.FlexChild, 9)
				for j, i := range order {
					i := i
					kids[j] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						label := fmt.Sprintf("%d", i+1)
						b := material.Button(th, &legBtns[i], label)
						b.CornerRadius = unit.Dp(10)
						b.TextSize = unit.Sp(16)
						switch {
						case g.playing && i == g.leg && !g.tapped:
							b.Background, b.Color = hotBg, cream
						case i == 8:
							b.Background, b.Color = gold, dark
						default:
							b.Background, b.Color = btnBg, cream
						}
						return layout.UniformInset(unit.Dp(2)).Layout(gtx, b.Layout)
					})
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				btn := func(c *widget.Clickable, label string, bg, fg color.NRGBA) layout.FlexChild {
					return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background, b.Color = bg, fg
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(16)
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, b.Layout)
					})
				}
				startLabel := "START"
				if g.playing && !g.paused {
					startLabel = "Pause"
				} else if g.paused {
					startLabel = "Resume"
				}
				danceLabel := "Dance mode"
				if g.dance {
					danceLabel = "Walk mode"
				}
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(startBtn, startLabel, gold, dark),
					btn(danceBtn, danceLabel, hotBg, cream),
					btn(resetBtn, "Reset", btnBg, cream),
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

func ring(gtx layout.Context, cx, cy, r, width float32, c color.NRGBA) {
	paint.FillShape(gtx.Ops, c, clip.Stroke{
		Path:  clip.Ellipse{Min: image.Pt(int(cx-r), int(cy-r)), Max: image.Pt(int(cx+r), int(cy+r))}.Path(gtx.Ops),
		Width: width,
	}.Op())
}

// legFoot returns where leg i's foot lands, relative to the bug centre.
// Legs 0-3 fan down the left, 4-7 down the right, 8 straight down.
func legFoot(i int, u float32) f32.Point {
	switch {
	case i < 4:
		return f32.Pt(float32(-58+i*17)*u, float32(74-i*7)*u)
	case i < 8:
		j := i - 4
		return f32.Pt(float32(58-j*17)*u, float32(74-j*7)*u)
	default:
		return f32.Pt(0, 88*u)
	}
}

func drawStage(gtx layout.Context, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000

	// backdrop
	bands := []color.NRGBA{
		{44, 30, 78, 255}, {52, 36, 84, 255}, {58, 44, 86, 255},
		{54, 56, 80, 255}, {46, 70, 70, 255}, {40, 82, 60, 255},
	}
	if g.dance {
		bands = []color.NRGBA{
			{58, 20, 80, 255}, {70, 24, 92, 255}, {80, 30, 96, 255},
			{66, 36, 92, 255}, {52, 44, 84, 255}, {44, 52, 74, 255},
		}
	}
	for i, c := range bands {
		y0 := H * float32(i) / float32(len(bands))
		y1 := H * float32(i+1) / float32(len(bands))
		paint.FillShape(gtx.Ops, c, clip.Rect{
			Min: image.Pt(0, int(y0)), Max: image.Pt(size.X, int(y1)+1),
		}.Op())
	}

	floorY := H * 0.82
	if g.dance {
		// disco spotlights sweeping
		cols := []color.NRGBA{
			{255, 120, 180, 60}, {120, 200, 255, 60}, {250, 220, 100, 60},
		}
		for k := 0; k < 3; k++ {
			sx := W * float32(0.2+0.3*float64(k))
			sway := float32(math.Sin(now*1.6+float64(k)*2.1)) * W * 0.22
			var p clip.Path
			p.Begin(gtx.Ops)
			p.MoveTo(f32.Pt(sx, 0))
			p.LineTo(f32.Pt(sx+sway-W*0.13, floorY))
			p.LineTo(f32.Pt(sx+sway+W*0.13, floorY))
			p.Close()
			paint.FillShape(gtx.Ops, cols[k], clip.Outline{Path: p.End()}.Op())
			ellipse(gtx, sx, 8*u, 7*u, 7*u, cols[k])
		}
		// chequered dance floor
		sq := W / 8
		for r := 0; r < 2; r++ {
			for c := 0; c < 8; c++ {
				col := color.NRGBA{90, 60, 140, 255}
				if (r+c)%2 == 0 {
					col = color.NRGBA{60, 40, 100, 255}
				}
				y0 := floorY + float32(r)*(H-floorY)/2
				paint.FillShape(gtx.Ops, col, clip.Rect{
					Min: image.Pt(int(float32(c)*sq), int(y0)),
					Max: image.Pt(int(float32(c+1)*sq)+1, int(y0+(H-floorY)/2)+1),
				}.Op())
			}
		}
	} else {
		// scrolling meadow: grass tufts drift past as the bug walks
		paint.FillShape(gtx.Ops, color.NRGBA{46, 110, 64, 255}, clip.Rect{
			Min: image.Pt(0, int(floorY)), Max: size,
		}.Op())
		off := float32(math.Mod(g.distance*46, 90))
		for x := -off; x < W; x += 90 * u {
			for _, dx := range []float32{0, 7, 14} {
				stroke(gtx, []f32.Point{
					{x + dx*u, floorY + 26*u},
					{x + (dx-4)*u, floorY + 6*u},
				}, 3*u, color.NRGBA{70, 160, 90, 255})
			}
			// a flower every other tuft
			ellipse(gtx, x+40*u, floorY+14*u, 5*u, 5*u, color.NRGBA{245, 170, 200, 255})
			ellipse(gtx, x+40*u, floorY+14*u, 2.2*u, 2.2*u, gold)
		}
		// sun/moon and a cloud
		ellipse(gtx, W*0.86, H*0.12, 24*u, 24*u, color.NRGBA{250, 232, 170, 255})
		for _, c := range []f32.Point{{0.18, 0.12}, {0.24, 0.10}, {0.30, 0.12}} {
			ellipse(gtx, c.X*W, c.Y*H, 26*u, 14*u, color.NRGBA{240, 238, 250, 200})
		}
	}

	// wobble meter across the top of the stage
	barW := W * 0.72
	bx, by := (W-barW)/2, 12*u
	paint.FillShape(gtx.Ops, color.NRGBA{255, 255, 255, 55}, clip.RRect{
		Rect: image.Rect(int(bx), int(by), int(bx+barW), int(by+11*u)),
		SE:   int(5 * u), SW: int(5 * u), NE: int(5 * u), NW: int(5 * u),
	}.Op(gtx.Ops))
	wobCol := color.NRGBA{110, 220, 130, 255}
	if g.wobble > 55 {
		wobCol = color.NRGBA{250, 200, 80, 255}
	}
	if g.wobble > 80 {
		wobCol = color.NRGBA{240, 90, 90, 255}
	}
	if g.wobble > 1 {
		paint.FillShape(gtx.Ops, wobCol, clip.RRect{
			Rect: image.Rect(int(bx), int(by), int(bx+barW*float32(g.wobble/100)), int(by+11*u)),
			SE:   int(5 * u), SW: int(5 * u), NE: int(5 * u), NW: int(5 * u),
		}.Op(gtx.Ops))
	}
	// steady marker at the left of the meter
	ellipse(gtx, bx-14*u, by+5.5*u, 6*u, 6*u, color.NRGBA{110, 220, 130, 255})
	ellipse(gtx, bx+barW+14*u, by+5.5*u, 6*u, 6*u, color.NRGBA{240, 90, 90, 255})

	drawBug(gtx, g, W, H, floorY, u, now)

	// floating music notes from perfect steps
	for _, n := range g.notes {
		c := cream
		if n.gold {
			c = gold
		}
		cx, cy := n.x*W, n.y*H
		ellipse(gtx, cx, cy, 7*u, 5.5*u, c)
		stroke(gtx, []f32.Point{{cx + 6*u, cy}, {cx + 6*u, cy - 22*u}}, 3*u, c)
		stroke(gtx, []f32.Point{{cx + 6*u, cy - 22*u}, {cx + 15*u, cy - 17*u}}, 4*u, c)
	}

	// judgement flash
	if g.judgeT > 0 && g.judge != "" {
		// a soft halo behind the bug, colour-coded by judgement
		c := color.NRGBA{245, 197, 66, 70}
		if g.judge == "Missed!" || g.judge == "Wrong leg!" || g.judge == "TOPPLED!" {
			c = color.NRGBA{240, 90, 90, 70}
		}
		ellipse(gtx, W/2, H*0.40, 95*u, 95*u, c)
	}
}

func drawBug(gtx layout.Context, g *game, W, H, floorY, u float32, now float64) {
	cx := W / 2
	// bounce with the beat; lean with the wobble; spin when toppled
	bounce := float32(0)
	lean := float32(math.Sin(now*3.1)) * float32(g.wobble) * 0.0016
	if g.playing && g.topple <= 0 {
		bounce = float32(math.Abs(math.Sin(g.phase*math.Pi))) * 7 * u
		if g.dance {
			bounce *= 1.8
			lean += float32(math.Sin(now*4.2)) * 0.07
		}
	}
	cy := floorY - 96*u - bounce

	if g.topple > 0 {
		// upside down, legs in the air, stars circling
		tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy+30*u), math.Pi)).Push(gtx.Ops)
		drawBugBody(gtx, g, cx, cy+30*u, u, now, 0)
		tr.Pop()
		for k := 0; k < 5; k++ {
			a := now*3 + float64(k)*2*math.Pi/5
			ellipse(gtx, cx+float32(math.Cos(a))*46*u, cy-58*u+float32(math.Sin(a))*12*u,
				4*u, 4*u, gold)
		}
		return
	}

	tr := op.Affine(f32.Affine2D{}.Rotate(f32.Pt(cx, cy), lean)).Push(gtx.Ops)
	defer tr.Pop()
	drawBugBody(gtx, g, cx, cy, u, now, bounce)
}

func drawBugBody(gtx layout.Context, g *game, cx, cy, u float32, now float64, bounce float32) {
	body := color.NRGBA{96, 190, 150, 255}
	belly := color.NRGBA{170, 235, 200, 255}
	darkC := color.NRGBA{35, 40, 34, 255}
	legCol := color.NRGBA{52, 120, 92, 255}

	// beat ring around the flashing leg's foot: shrinks to the target
	foot := legFoot(g.leg, u)
	fx, fy := cx+foot.X, cy+foot.Y
	if g.playing && !g.tapped && g.topple <= 0 {
		ring(gtx, fx, fy, 17*u, 3.5*u, color.NRGBA{255, 255, 255, 200}) // target
		r := (17 + float32(1-g.phase/0.82)*46) * u
		if g.phase > 0.82 {
			r = 17 * u
		}
		ring(gtx, fx, fy, r, 4*u, hotBg) // closing ring
		ellipse(gtx, fx, fy, 8*u, 8*u, color.NRGBA{220, 90, 140, 110})
	}

	// nine legs, each stepping in its own rhythm
	for i := 0; i < 9; i++ {
		f := legFoot(i, u)
		hip := f32.Pt(cx+f.X*0.42, cy+26*u)
		footP := f32.Pt(cx+f.X, cy+f.Y)
		lift := float32(0)
		if g.playing {
			lift = float32(math.Max(0, math.Sin(now*5.2+float64(i)*1.35))) * 9 * u
		}
		if i == g.leg && g.playing && !g.tapped {
			lift += 12 * u // the leg that must step is raised, ready
		}
		footP.Y -= lift
		knee := f32.Pt((hip.X+footP.X)/2+f.X*0.18, (hip.Y+footP.Y)/2-10*u)
		col := legCol
		width := 6.5 * u
		if i == 8 {
			col = gold // THE ninth leg
			width = 8 * u
		}
		stroke(gtx, []f32.Point{hip, knee, footP}, width, col)
		// shoe: golden for leg nine, plum for the rest
		shoe := color.NRGBA{120, 70, 160, 255}
		if i == 8 {
			shoe = color.NRGBA{255, 215, 60, 255}
		}
		ellipse(gtx, footP.X, footP.Y, 10*u, 6*u, shoe)
		ellipse(gtx, footP.X, footP.Y-3*u, 6*u, 4*u, shoe)
	}

	// arms: waving in dance mode, swinging gently when walking
	for _, s := range []float32{-1, 1} {
		wave := float32(math.Sin(now*3.4)) * 8 * u
		handY := cy - 6*u + wave*s
		if g.dance {
			handY = cy - 52*u + float32(math.Sin(now*7+float64(s)))*12*u
		}
		stroke(gtx, []f32.Point{
			{cx + s*34*u, cy - 14*u},
			{cx + s*56*u, cy - 24*u},
			{cx + s*66*u, handY},
		}, 6*u, legCol)
		ellipse(gtx, cx+s*66*u, handY, 7*u, 7*u, body)
	}

	// body, belly, spots
	ellipse(gtx, cx, cy, 42*u, 50*u, body)
	ellipse(gtx, cx, cy+14*u, 28*u, 34*u, belly)
	for _, s := range []f32.Point{{-30, -22}, {30, -16}, {-34, 8}, {34, 14}} {
		ellipse(gtx, cx+s.X*u, cy+s.Y*u, 6*u, 6*u, color.NRGBA{70, 160, 120, 255})
	}
	// a little gold star badge where the ninth leg joins
	ellipse(gtx, cx, cy+44*u, 9*u, 9*u, gold)
	ellipse(gtx, cx, cy+44*u, 4.5*u, 4.5*u, color.NRGBA{255, 240, 180, 255})

	// head
	hy := cy - 66*u
	ellipse(gtx, cx, hy, 34*u, 30*u, body)
	// antennae with bobbles (golden bobble on the right — new-leg luck)
	for _, s := range []float32{-1, 1} {
		sway := float32(math.Sin(now*2.6+float64(s))) * 5 * u
		tip := f32.Pt(cx+s*24*u+sway, hy-44*u)
		stroke(gtx, []f32.Point{{cx + s*12*u, hy - 24*u}, tip}, 4.5*u, legCol)
		c := hotBg
		if s > 0 {
			c = gold
		}
		ellipse(gtx, tip.X, tip.Y, 7*u, 7*u, c)
	}
	// eyes: wide with wonder at having nine legs
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+s*13*u, hy-6*u, 9*u, 11*u, cream)
		look := float32(0)
		if g.playing {
			look = legFoot(g.leg, 1).X * 0.05 * u // glancing at the leg
		}
		ellipse(gtx, cx+s*13*u+look, hy-3*u, 4.5*u, 5.5*u, darkC)
		ellipse(gtx, cx+s*13*u+look+1.6*u, hy-6*u, 1.7*u, 1.7*u, cream)
	}
	// smile (or a wobbly "o" when the meter is high)
	if g.wobble > 75 && g.playing {
		ellipse(gtx, cx, hy+14*u, 6*u, 7.5*u, darkC)
	} else {
		var p clip.Path
		p.Begin(gtx.Ops)
		p.MoveTo(f32.Pt(cx-12*u, hy+10*u))
		p.QuadTo(f32.Pt(cx, hy+22*u), f32.Pt(cx+12*u, hy+10*u))
		paint.FillShape(gtx.Ops, darkC, clip.Stroke{Path: p.End(), Width: 3.5 * u}.Op())
	}
	// rosy cheeks
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+s*24*u, hy+8*u, 7*u, 5*u, color.NRGBA{245, 150, 160, 170})
	}
}

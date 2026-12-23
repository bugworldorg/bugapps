// BUGAPP-008 — The Infinity 8 Grand Prix.
// Eight bugs race a figure-eight (infinity) track under the moon.
// Pick a racer, tap CHEER to boost them, and mind the banana skins!
// Bugs are free !!!
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"os"
	"sort"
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

const lapsTotal = 3

var finishS = float64(lapsTotal) * 2 * math.Pi

type racer struct {
	name  string // full name
	short string // chip label
	body  color.NRGBA
	trim  color.NRGBA
	snail bool
	s     float64 // distance along track, in radians of the figure-eight
	base  float64 // base speed, rad/s
	phase float64 // speed-wobble phase
	freq  float64
	lane  float64 // -0.7 .. 0.7 across the track
	spin  float64 // seconds of banana-spin remaining
	cool  float64 // banana immunity seconds
	place int     // 0 = not finished
}

type banana struct {
	s    float64 // position round the loop, 0..2pi
	lane float64
	age  float64
}

type confetti struct {
	x, y, vx, vy float32
	c            color.NRGBA
	born         time.Time
}

type raceState int

const (
	statePicking raceState = iota
	stateCountdown
	stateRacing
	stateFinished
)

type game struct {
	racers   [8]racer
	pick     int
	state    raceState
	countT   float64 // countdown timer
	bananas  []banana
	spawnT   float64
	boost    float64 // player's cheer boost, decays
	cheers   int
	finished int
	elapsed  float64
	msg      string
	stars    []f32.Point
	confetti []confetti
	rng      *rand.Rand
	last     time.Time
}

func newGame() *game {
	g := &game{
		pick: 0,
		rng:  rand.New(rand.NewSource(time.Now().UnixNano())),
		msg:  "Pick your racer, then tap START. Turbo Trevor believes in you.",
	}
	defs := []struct {
		name, short string
		body, trim  color.NRGBA
		snail       bool
		base        float64
	}{
		{"Turbo Trevor the snail", "Trevor", color.NRGBA{120, 210, 170, 255}, color.NRGBA{20, 140, 150, 255}, true, 0.545},
		{"Ladybird Lola", "Lola", color.NRGBA{220, 50, 50, 255}, color.NRGBA{40, 30, 30, 255}, false, 0.560},
		{"Beetle Bruno", "Bruno", color.NRGBA{140, 90, 210, 255}, color.NRGBA{70, 40, 130, 255}, false, 0.555},
		{"Grasshopper Gus", "Gus", color.NRGBA{90, 200, 80, 255}, color.NRGBA{40, 120, 50, 255}, false, 0.570},
		{"Ant Antonia", "Antonia", color.NRGBA{245, 140, 50, 255}, color.NRGBA{160, 80, 30, 255}, false, 0.550},
		{"Moth Maisie", "Maisie", color.NRGBA{245, 220, 180, 255}, color.NRGBA{200, 130, 170, 255}, false, 0.565},
		{"Spider Sid", "Sid", color.NRGBA{70, 90, 180, 255}, color.NRGBA{30, 40, 90, 255}, false, 0.552},
		{"Firefly Flo", "Flo", color.NRGBA{250, 220, 80, 255}, color.NRGBA{230, 160, 40, 255}, false, 0.558},
	}
	for i, d := range defs {
		g.racers[i] = racer{
			name: d.name, short: d.short, body: d.body, trim: d.trim,
			snail: d.snail, base: d.base,
			s:     -float64(i) * 0.09, // staggered grid behind the line
			phase: g.rng.Float64() * 2 * math.Pi,
			freq:  0.5 + g.rng.Float64()*0.7,
			lane:  -0.7 + float64(i)*0.2,
		}
	}
	for i := 0; i < 70; i++ {
		g.stars = append(g.stars, f32.Pt(g.rng.Float32(), g.rng.Float32()))
	}
	return g
}

func (g *game) reset() {
	pick := g.pick
	ng := newGame()
	ng.pick = pick
	ng.msg = fmt.Sprintf("Back to the grid. %s is limbering up.", ng.racers[pick].name)
	*g = *ng
}

func (g *game) start() {
	if g.state != statePicking {
		return
	}
	g.state = stateCountdown
	g.countT = 2.4
	g.msg = "On your marks… get set…"
}

func (g *game) cheer() {
	if g.state != stateRacing {
		return
	}
	if g.racers[g.pick].place > 0 {
		g.msg = "Your racer is home — cheer the others in!"
		return
	}
	g.cheers++
	g.boost += 0.09
	if g.boost > 0.34 {
		g.boost = 0.34
	}
}

func (g *game) order() []int {
	idx := make([]int, 8)
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool {
		ra, rb := g.racers[idx[a]], g.racers[idx[b]]
		if ra.place > 0 && rb.place > 0 {
			return ra.place < rb.place
		}
		if ra.place > 0 {
			return true
		}
		if rb.place > 0 {
			return false
		}
		return ra.s > rb.s
	})
	return idx
}

func (g *game) positionOf(i int) int {
	for pos, idx := range g.order() {
		if idx == i {
			return pos + 1
		}
	}
	return 8
}

func angDiff(a, b float64) float64 {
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

	// confetti always drifts
	kept := g.confetti[:0]
	for _, c := range g.confetti {
		if now.Sub(c.born) < 2600*time.Millisecond {
			c.x += c.vx * float32(dt)
			c.y += c.vy * float32(dt)
			c.vy += 0.35 * float32(dt)
			kept = append(kept, c)
		}
	}
	g.confetti = kept

	switch g.state {
	case stateCountdown:
		g.countT -= dt
		if g.countT <= 0 {
			g.state = stateRacing
			g.msg = "GO! Tap CHEER to boost " + g.racers[g.pick].short + "!"
		}
		return
	case stateRacing:
	default:
		return
	}

	g.elapsed += dt
	g.boost *= math.Pow(0.45, dt) // cheer fades fast — keep tapping!

	// banana skins appear ahead of the leader
	g.spawnT -= dt
	if g.spawnT <= 0 && len(g.bananas) < 5 {
		g.spawnT = 3.2 + g.rng.Float64()*2.4
		lead := g.racers[g.order()[0]].s
		bs := math.Mod(lead+1.2+g.rng.Float64()*3.4, 2*math.Pi)
		g.bananas = append(g.bananas, banana{s: bs, lane: -0.7 + g.rng.Float64()*1.4})
	}

	for i := range g.racers {
		r := &g.racers[i]
		if r.place > 0 {
			continue
		}
		if r.spin > 0 {
			r.spin -= dt
		}
		if r.cool > 0 {
			r.cool -= dt
		}
		speed := r.base * (1 + 0.16*math.Sin(g.elapsed*r.freq+r.phase))
		if i == g.pick {
			speed += g.boost
		}
		if r.spin > 0 {
			speed *= 0.18
		}
		if g.racers[g.pick].place > 0 {
			speed *= 1.7 // bring the rest home briskly
		}
		r.s += speed * dt

		// banana collision
		if r.cool <= 0 && r.spin <= 0 {
			smod := math.Mod(r.s, 2*math.Pi)
			for bi := range g.bananas {
				b := g.bananas[bi]
				if math.Abs(angDiff(smod, b.s)) < 0.07 && math.Abs(r.lane-b.lane) < 0.55 {
					g.bananas = append(g.bananas[:bi], g.bananas[bi+1:]...)
					r.spin = 1.3
					r.cool = 3
					if i == g.pick {
						g.msg = "Banana skin! " + r.short + " is spinning! CHEER!"
						g.boost = 0
					} else {
						g.msg = "Banana skin! " + r.name + " spins out!"
					}
					break
				}
			}
		}

		if r.s >= finishS && r.place == 0 {
			g.finished++
			r.place = g.finished
			r.s = finishS
			if r.place == 1 {
				g.msg = r.name + " wins the Infinity 8 Grand Prix!"
				g.burst(now)
			} else if i == g.pick {
				g.msg = fmt.Sprintf("%s finishes P%d! What a race!", r.name, r.place)
				g.burst(now)
			}
			if g.finished == 8 {
				g.state = stateFinished
				winner := g.racers[g.order()[0]]
				g.msg = fmt.Sprintf("Chequered flag! %s wins — your %s came P%d.",
					winner.name, g.racers[g.pick].short, g.racers[g.pick].place)
			}
		}
	}
	for i := range g.bananas {
		g.bananas[i].age += dt
	}
}

func (g *game) burst(now time.Time) {
	cols := []color.NRGBA{
		{245, 197, 66, 255}, {220, 50, 50, 255}, {90, 200, 80, 255},
		{120, 180, 255, 255}, {245, 160, 200, 255},
	}
	for i := 0; i < 70; i++ {
		g.confetti = append(g.confetti, confetti{
			x: 0.15 + g.rng.Float32()*0.7, y: 0.05 + g.rng.Float32()*0.2,
			vx: (g.rng.Float32() - 0.5) * 0.25, vy: 0.05 + g.rng.Float32()*0.2,
			c: cols[i%len(cols)], born: now,
		})
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-008"))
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
	var chips [8]widget.Clickable
	var startBtn, cheerBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			g.step(e.Now)
			for i := range chips {
				if chips[i].Clicked(gtx) {
					if g.state == statePicking {
						g.pick = i
						g.msg = "You are backing " + g.racers[i].name + ". Tap START!"
					} else {
						g.msg = "Too late to switch — " + g.racers[g.pick].short + " needs you!"
					}
				}
			}
			if startBtn.Clicked(gtx) {
				g.start()
			}
			if cheerBtn.Clicked(gtx) {
				g.cheer()
			}
			if resetBtn.Clicked(gtx) {
				g.reset()
			}
			layoutApp(gtx, th, g, &chips, &startBtn, &cheerBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	bgCol  = color.NRGBA{R: 16, G: 18, B: 44, A: 255}    // night indigo
	cream  = color.NRGBA{R: 250, G: 243, B: 214, A: 255} // cream text
	gold   = color.NRGBA{R: 245, G: 197, B: 66, A: 255}  // gold
	dark   = color.NRGBA{R: 30, G: 26, B: 18, A: 255}    // dark on gold
	chipBg = color.NRGBA{R: 52, G: 56, B: 96, A: 255}    // unpicked chip
)

func layoutApp(gtx layout.Context, th *material.Theme, g *game,
	chips *[8]widget.Clickable, startBtn, cheerBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, bgCol, clip.Rect{Max: gtx.Constraints.Max}.Op())
	me := g.racers[g.pick]
	lap := int(me.s/(2*math.Pi)) + 1
	if lap < 1 {
		lap = 1
	}
	if lap > lapsTotal {
		lap = lapsTotal
	}
	status := fmt.Sprintf("Your racer: %s · P%d · Lap %d/%d",
		me.name, g.positionOf(g.pick), lap, lapsTotal)
	if g.state == statePicking {
		status = "Eight bugs · three laps of infinity · one champion"
	}
	board := ""
	for pos, idx := range g.order() {
		if pos > 0 {
			board += "  ·  "
		}
		board += fmt.Sprintf("%d %s", pos+1, g.racers[idx].short)
	}

	return layout.UniformInset(unit.Dp(14)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.H4(th, "BUGAPP-008")
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Subtitle1(th, "The Infinity 8 Grand Prix — Bugs are free !!!")
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Body1(th, status)
						l.Color, l.Alignment = cream, text.Middle
						return l.Layout(gtx)
					}),
					layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						l := material.Caption(th, board)
						l.Color, l.Alignment = gold, text.Middle
						return l.Layout(gtx)
					}),
				)
			}),
			// racer picker: two rows of four chips
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				row := func(from int) layout.FlexChild {
					kids := make([]layout.FlexChild, 4)
					for j := 0; j < 4; j++ {
						i := from + j
						kids[j] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
							label := g.racers[i].short
							if i == g.pick {
								label = "★ " + label
							}
							b := material.Button(th, &chips[i], label)
							b.CornerRadius = unit.Dp(10)
							b.TextSize = unit.Sp(14)
							if i == g.pick {
								b.Background, b.Color = gold, dark
							} else {
								b.Background, b.Color = chipBg, cream
							}
							return layout.UniformInset(unit.Dp(3)).Layout(gtx, b.Layout)
						})
					}
					return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
						return layout.Flex{Axis: layout.Horizontal}.Layout(gtx, kids...)
					})
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx, row(0), row(4))
			}),
			// the track (tap it to cheer, too)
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
						g.cheer()
					}
				}
				drawTrack(gtx, g, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body1(th, g.msg)
				l.Color, l.Alignment = cream, text.Middle
				return l.Layout(gtx)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				btn := func(c *widget.Clickable, label string, flex float32, bg, fg color.NRGBA) layout.FlexChild {
					return layout.Flexed(flex, func(gtx layout.Context) layout.Dimensions {
						b := material.Button(th, c, label)
						b.Background, b.Color = bg, fg
						b.CornerRadius = unit.Dp(12)
						b.TextSize = unit.Sp(17)
						return layout.UniformInset(unit.Dp(4)).Layout(gtx, b.Layout)
					})
				}
				startLabel := "START"
				if g.state != statePicking {
					startLabel = fmt.Sprintf("%d:%02d", int(g.elapsed)/60, int(g.elapsed)%60)
				}
				cheerLabel := fmt.Sprintf("CHEER! (%d)", g.cheers)
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					btn(startBtn, startLabel, 1, chipBg, cream),
					btn(cheerBtn, cheerLabel, 1.6, gold, dark),
					btn(resetBtn, "Reset", 1, chipBg, cream),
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

// trackPoint maps a figure-eight parameter t (plus lane offset) to pixels.
func trackPoint(t, lane float64, W, H float32) (f32.Point, float64) {
	A := float64(W) * 0.415
	B := float64(H) * 0.74
	cx, cy := float64(W)/2, float64(H)/2
	x := cx + A*math.Cos(t)
	y := cy + B*math.Sin(t)*math.Cos(t)
	// tangent
	dx := -A * math.Sin(t)
	dy := B * math.Cos(2*t)
	heading := math.Atan2(dy, dx)
	// perpendicular for the lane offset
	l := math.Hypot(dx, dy)
	px, py := -dy/l, dx/l
	off := lane * float64(W) * 0.028
	return f32.Pt(float32(x+px*off), float32(y+py*off)), heading
}

func drawTrack(gtx layout.Context, g *game, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	// night sky bands
	bands := []color.NRGBA{
		{20, 22, 58, 255}, {24, 28, 66, 255}, {28, 36, 70, 255},
		{26, 48, 66, 255}, {24, 60, 58, 255}, {22, 70, 50, 255},
	}
	for i, c := range bands {
		y0 := H * float32(i) / float32(len(bands))
		y1 := H * float32(i+1) / float32(len(bands))
		paint.FillShape(gtx.Ops, c, clip.Rect{
			Min: image.Pt(0, int(y0)), Max: image.Pt(size.X, int(y1)+1),
		}.Op())
	}
	for _, s := range g.stars {
		r := 1.6 * u
		ellipse(gtx, s.X*W, s.Y*H*0.85, r, r, color.NRGBA{255, 250, 220, 190})
	}
	// moon
	mr := 20 * u
	ellipse(gtx, W*0.90, H*0.11, mr, mr, color.NRGBA{250, 240, 200, 255})
	ellipse(gtx, W*0.90-mr*0.45, H*0.11-mr*0.2, mr*0.85, mr*0.85, bands[0])

	// the infinity track: dark tarmac, pale edge, dashed centre line
	const seg = 160
	pts := make([]f32.Point, seg+1)
	for i := 0; i <= seg; i++ {
		p, _ := trackPoint(float64(i)/seg*2*math.Pi, 0, W, H)
		pts[i] = p
	}
	stroke(gtx, pts, 34*u, color.NRGBA{210, 215, 230, 255}) // edge
	stroke(gtx, pts, 29*u, color.NRGBA{52, 54, 72, 255})    // tarmac
	for i := 0; i < seg; i += 4 {                           // dashes
		stroke(gtx, pts[i:i+3], 2.5*u, color.NRGBA{250, 240, 200, 220})
	}
	// start/finish chequers at t=0 (right-hand tip of the eight)
	sp, shead := trackPoint(0, 0, W, H)
	for k := -2; k <= 2; k++ {
		for m := 0; m < 2; m++ {
			c := cream
			if (k+m)%2 == 0 {
				c = dark
			}
			off := float64(k) * 0.32
			p, _ := trackPoint(float64(m)*0.035, off, W, H)
			_ = shead
			ellipse(gtx, p.X, p.Y, 4.2*u, 4.2*u, c)
		}
	}
	_ = sp

	// banana skins
	for _, b := range g.bananas {
		p, head := trackPoint(b.s, b.lane, W, H)
		drawBanana(gtx, p, head, u)
	}

	// racers, back marker first so the leader sits on top
	order := g.order()
	for oi := len(order) - 1; oi >= 0; oi-- {
		i := order[oi]
		r := g.racers[i]
		t := math.Mod(r.s, 2*math.Pi)
		weave := r.lane + 0.12*math.Sin(g.elapsed*1.7+r.phase)
		p, head := trackPoint(t, weave, W, H)
		if r.spin > 0 {
			head += (1.3 - r.spin) * 9 // whirling!
		}
		drawRacer(gtx, &r, p, head, u, i == g.pick, g.elapsed)
	}

	// countdown numerals as big dots + ring
	if g.state == stateCountdown {
		n := int(math.Ceil(g.countT / 0.8)) // 3,2,1
		if n > 3 {
			n = 3
		}
		cx, cy := W/2, H/2
		ellipse(gtx, cx, cy, 44*u, 44*u, color.NRGBA{16, 18, 44, 200})
		for k := 0; k < n; k++ {
			ellipse(gtx, cx+float32(k-(n-1)/2)*26*u, cy, 9*u, 9*u, gold)
		}
	}

	// cheer-boost meter along the bottom of the track
	barW := W * 0.7
	bx, by := (W-barW)/2, H-16*u
	paint.FillShape(gtx.Ops, color.NRGBA{255, 255, 255, 60}, clip.RRect{
		Rect: image.Rect(int(bx), int(by), int(bx+barW), int(by+8*u)),
		SE:   int(4 * u), SW: int(4 * u), NE: int(4 * u), NW: int(4 * u),
	}.Op(gtx.Ops))
	frac := float32(g.boost / 0.34)
	if frac > 0 {
		paint.FillShape(gtx.Ops, gold, clip.RRect{
			Rect: image.Rect(int(bx), int(by), int(bx+barW*frac), int(by+8*u)),
			SE:   int(4 * u), SW: int(4 * u), NE: int(4 * u), NW: int(4 * u),
		}.Op(gtx.Ops))
	}

	// confetti
	for _, c := range g.confetti {
		ellipse(gtx, c.x*W, c.y*H, 4*u, 2.6*u, c.c)
	}
}

func drawBanana(gtx layout.Context, p f32.Point, head float64, u float32) {
	tr := op.Affine(f32.Affine2D{}.Rotate(p, float32(head))).Push(gtx.Ops)
	defer tr.Pop()
	yel := color.NRGBA{250, 215, 60, 255}
	for _, s := range []float32{-1, 0, 1} {
		var path clip.Path
		path.Begin(gtx.Ops)
		path.MoveTo(f32.Pt(p.X, p.Y))
		path.QuadTo(f32.Pt(p.X+9*u, p.Y+s*9*u), f32.Pt(p.X+13*u, p.Y+s*15*u))
		paint.FillShape(gtx.Ops, yel, clip.Stroke{Path: path.End(), Width: 4.5 * u}.Op())
	}
	ellipse(gtx, p.X, p.Y, 3.5*u, 3.5*u, color.NRGBA{180, 140, 40, 255})
}

func drawRacer(gtx layout.Context, r *racer, p f32.Point, head float64, u float32, isPick bool, t float64) {
	// glow under your racer / firefly
	if isPick {
		pulse := float32(1 + 0.15*math.Sin(t*6))
		ellipse(gtx, p.X, p.Y, 21*u*pulse, 21*u*pulse, color.NRGBA{245, 197, 66, 90})
	}
	if r.short == "Flo" {
		ellipse(gtx, p.X, p.Y, 17*u, 17*u, color.NRGBA{250, 230, 120, 80})
	}
	tr := op.Affine(f32.Affine2D{}.Rotate(p, float32(head))).Push(gtx.Ops)
	defer tr.Pop()
	darkC := color.NRGBA{35, 28, 22, 255}
	bob := float32(math.Sin(t*10+r.phase)) * 1.2 * u

	if r.snail {
		// Turbo Trevor: body, big teal shell, determined eye stalks
		ellipse(gtx, p.X+2*u, p.Y+5*u, 17*u, 7*u, r.body)
		ellipse(gtx, p.X-4*u, p.Y-4*u+bob, 12*u, 12*u, r.trim)
		ellipse(gtx, p.X-4*u, p.Y-4*u+bob, 8*u, 8*u, color.NRGBA{60, 190, 190, 255})
		ellipse(gtx, p.X-4*u, p.Y-4*u+bob, 4*u, 4*u, r.trim)
		ellipse(gtx, p.X+15*u, p.Y-2*u, 7*u, 6*u, r.body) // head
		for _, s := range []float32{-1, 1} {
			tip := f32.Pt(p.X+21*u, p.Y+(-13+s*5)*u)
			stroke(gtx, []f32.Point{{p.X + 17*u, p.Y - 6*u}, tip}, 3*u, r.body)
			ellipse(gtx, tip.X, tip.Y, 3.6*u, 3.6*u, cream)
			ellipse(gtx, tip.X+1.4*u, tip.Y, 1.8*u, 1.8*u, darkC)
		}
		// racing stripe
		stroke(gtx, []f32.Point{{p.X - 14*u, p.Y + 5*u}, {p.X + 12*u, p.Y + 5*u}}, 3*u, gold)
		return
	}

	// legs, scuttling
	for k := 0; k < 3; k++ {
		for _, s := range []float32{-1, 1} {
			lx := p.X + float32(k-1)*8*u
			swing := float32(math.Sin(t*14+r.phase+float64(k)*2)) * 3 * u
			stroke(gtx, []f32.Point{
				{lx, p.Y + s*6*u},
				{lx + swing, p.Y + s*14*u},
			}, 3*u, darkC)
		}
	}
	// wings for Maisie the moth
	if r.short == "Maisie" {
		flap := float32(math.Abs(math.Sin(t*16))) * 6 * u
		for _, s := range []float32{-1, 1} {
			ellipse(gtx, p.X-3*u, p.Y+s*(11*u+flap*0.4), 11*u, 6*u, r.trim)
		}
	}
	// body + head
	ellipse(gtx, p.X-2*u, p.Y+bob, 14*u, 10*u, r.body)
	ellipse(gtx, p.X+11*u, p.Y+bob, 7.5*u, 7*u, r.trim)
	// ladybird spots / beetle shine
	if r.short == "Lola" {
		for _, s := range []f32.Point{{-8, -4}, {-3, 4}, {2, -5}, {-10, 3}} {
			ellipse(gtx, p.X+s.X*u, p.Y+(s.Y)*u+bob, 2.6*u, 2.6*u, darkC)
		}
		stroke(gtx, []f32.Point{{p.X - 15*u, p.Y + bob}, {p.X + 5*u, p.Y + bob}}, 2.4*u, darkC)
	} else {
		ellipse(gtx, p.X-6*u, p.Y-4*u+bob, 5*u, 3*u, color.NRGBA{255, 255, 255, 110})
	}
	// eyes, looking at the road ahead
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, p.X+15*u, p.Y+s*3.4*u+bob, 2.8*u, 2.8*u, cream)
		ellipse(gtx, p.X+16.2*u, p.Y+s*3.4*u+bob, 1.5*u, 1.5*u, darkC)
	}
	// antennae streaming back
	for _, s := range []float32{-1, 1} {
		stroke(gtx, []f32.Point{
			{p.X + 14*u, p.Y + s*4*u + bob},
			{p.X + 22*u, p.Y + s*9*u + bob},
		}, 2.4*u, darkC)
	}
}

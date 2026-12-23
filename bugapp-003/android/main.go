// BUGAPP-003 — Department of Unnecessary Bug Inventions.
// The Department's official workbench. Combine a power source, a
// mechanism and a purpose, press INVENT!, and the Department issues
// your gadget a name, a model number and a purpose. Then stamp it
// APPROVED (or, very rarely, rejected) and file it in the ledger.
// No invention is too unnecessary. Bugs are free !!!
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand"
	"os"
	"strings"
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

// part is one selectable component in a slot.
type part struct {
	name string
	col  color.NRGBA
}

var powerSources = []part{
	{"Hamster Wheel", color.NRGBA{R: 220, G: 140, B: 70, A: 255}},
	{"Solar Leaf", color.NRGBA{R: 90, G: 190, B: 90, A: 255}},
	{"Puddle Dynamo", color.NRGBA{R: 80, G: 160, B: 220, A: 255}},
	{"Crumb Reactor", color.NRGBA{R: 200, G: 170, B: 90, A: 255}},
	{"Moonlight Battery", color.NRGBA{R: 150, G: 140, B: 220, A: 255}},
	{"Sneeze Engine", color.NRGBA{R: 230, G: 120, B: 160, A: 255}},
	{"Wiggle Springs", color.NRGBA{R: 240, G: 200, B: 80, A: 255}},
	{"Dewdrop Boiler", color.NRGBA{R: 120, G: 210, B: 200, A: 255}},
}

var mechanisms = []part{
	{"Whirlygig Rotor", color.NRGBA{R: 220, G: 90, B: 90, A: 255}},
	{"Accordion Legs", color.NRGBA{R: 170, G: 110, B: 200, A: 255}},
	{"Bubble Blower", color.NRGBA{R: 130, G: 200, B: 240, A: 255}},
	{"Tiny Umbrella", color.NRGBA{R: 240, G: 160, B: 190, A: 255}},
	{"Springy Antennae", color.NRGBA{R: 110, G: 200, B: 130, A: 255}},
	{"Velvet Pincers", color.NRGBA{R: 190, G: 90, B: 140, A: 255}},
	{"Periscope Eyes", color.NRGBA{R: 240, G: 180, B: 80, A: 255}},
	{"Polka-Dot Wings", color.NRGBA{R: 250, G: 130, B: 90, A: 255}},
}

var purposes = []string{
	"polishing moonbeams",
	"counting raindrops twice",
	"giving snails a head start",
	"untying knots in spider silk",
	"warming cold ladybirds",
	"translating ant gossip",
	"straightening crooked twigs",
	"hiding crumbs from pigeons",
	"teaching worms to whistle",
	"measuring puddle depth",
	"folding fallen leaves neatly",
	"tickling grumpy beetles",
}

var nameHeads = []string{
	"Whizzle", "Bumble", "Snizzle", "Wobble", "Doodle", "Fizzle",
	"Gumble", "Puddle", "Twizzle", "Noggle", "Bramble", "Zizzle",
}
var nameTails = []string{
	"tron", "matic", "whacker", "gadget", "sprocket", "doodad",
	"contraption", "widget", "machine", "apparatus", "thingamajig", "gizmo",
}
var verdicts = []string{
	"Utterly unnecessary. Approved!",
	"The Minister wept with joy.",
	"No bug asked for this. Perfect.",
	"Filed under: gloriously pointless.",
	"Approved. Twice, for safety.",
	"The Department salutes you.",
}

// invention is one filed gadget in the ledger.
type invention struct {
	name     string
	model    string
	purpose  string
	approved bool
}

type dept struct {
	powerIdx, mechIdx, purpIdx int
	current                    *invention
	stamped                    bool
	stampAt                    time.Time
	ledger                     []invention
	approvedN                  int
	msg                        string
	rng                        *rand.Rand
	serial                     int
}

func newDept() *dept {
	return &dept{
		rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
		msg:    "Choose your parts, then press INVENT!",
		serial: 100,
	}
}

func (d *dept) reset() { *d = *newDept() }

func cycle(idx, delta, n int) int {
	idx = (idx + delta) % n
	if idx < 0 {
		idx += n
	}
	return idx
}

// invent combines the chosen parts into a named, numbered gadget.
func (d *dept) invent(now time.Time) {
	d.serial++
	name := "The " + nameHeads[d.rng.Intn(len(nameHeads))] +
		nameTails[d.rng.Intn(len(nameTails))]
	d.current = &invention{
		name:  name,
		model: fmt.Sprintf("Model BUG-%d", d.serial),
		purpose: fmt.Sprintf("Powered by %s, fitted with %s, for %s.",
			strings.ToLower(powerSources[d.powerIdx].name),
			strings.ToLower(mechanisms[d.mechIdx].name),
			purposes[d.purpIdx]),
	}
	d.stamped = false
	d.msg = "A new invention! Stamp it APPROVED to file it."
}

// stamp slams the official stamp down. One time in eight the
// Department, in a fit of seriousness, rejects it instead.
func (d *dept) stamp(now time.Time) {
	if d.current == nil {
		d.msg = "Nothing to stamp — press INVENT! first."
		return
	}
	if d.stamped {
		d.msg = "Already stamped and filed. Invent another!"
		return
	}
	d.stamped = true
	d.stampAt = now
	d.current.approved = d.rng.Intn(8) != 0
	d.ledger = append([]invention{*d.current}, d.ledger...)
	if len(d.ledger) > 30 {
		d.ledger = d.ledger[:30]
	}
	if d.current.approved {
		d.approvedN++
		d.msg = verdicts[d.rng.Intn(len(verdicts))]
	} else {
		d.msg = "REJECTED?! Too useful, apparently. Try again!"
	}
}

func main() {
	go func() {
		w := new(app.Window)
		w.Option(app.Title("BUGAPP-003"))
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
	d := newDept()
	var powerBtn, mechBtn, purpBtn widget.Clickable
	var inventBtn, stampBtn, resetBtn widget.Clickable
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			if powerBtn.Clicked(gtx) {
				d.powerIdx = cycle(d.powerIdx, 1, len(powerSources))
			}
			if mechBtn.Clicked(gtx) {
				d.mechIdx = cycle(d.mechIdx, 1, len(mechanisms))
			}
			if purpBtn.Clicked(gtx) {
				d.purpIdx = cycle(d.purpIdx, 1, len(purposes))
			}
			if inventBtn.Clicked(gtx) {
				d.invent(e.Now)
			}
			if stampBtn.Clicked(gtx) {
				d.stamp(e.Now)
			}
			if resetBtn.Clicked(gtx) {
				d.reset()
			}
			layoutApp(gtx, th, d, &powerBtn, &mechBtn, &purpBtn,
				&inventBtn, &stampBtn, &resetBtn)
			gtx.Execute(op.InvalidateCmd{})
			e.Frame(gtx.Ops)
		}
	}
}

var (
	paper = color.NRGBA{R: 240, G: 231, B: 205, A: 255} // departmental paper
	ink   = color.NRGBA{R: 58, G: 48, B: 38, A: 255}
	red   = color.NRGBA{R: 178, G: 52, B: 52, A: 255}
	green = color.NRGBA{R: 30, G: 140, B: 70, A: 255}
	brass = color.NRGBA{R: 176, G: 132, B: 52, A: 255}
	cream = color.NRGBA{R: 252, G: 248, B: 232, A: 255}
)

func layoutApp(gtx layout.Context, th *material.Theme, d *dept,
	powerBtn, mechBtn, purpBtn, inventBtn, stampBtn, resetBtn *widget.Clickable) layout.Dimensions {

	paint.FillShape(gtx.Ops, paper, clip.Rect{Max: gtx.Constraints.Max}.Op())

	slotBtn := func(c *widget.Clickable, label string, col color.NRGBA) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return layout.Inset{Top: unit.Dp(3), Bottom: unit.Dp(3)}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					b := material.Button(th, c, label)
					b.Background = col
					b.Color = cream
					b.CornerRadius = unit.Dp(12)
					b.TextSize = unit.Sp(16)
					return b.Layout(gtx)
				})
		})
	}
	bigBtn := func(c *widget.Clickable, label string, col color.NRGBA) layout.FlexChild {
		return layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			b := material.Button(th, c, label)
			b.Background = col
			b.Color = cream
			b.CornerRadius = unit.Dp(14)
			b.TextSize = unit.Sp(19)
			return layout.UniformInset(unit.Dp(4)).Layout(gtx, b.Layout)
		})
	}
	centred := func(txt string, col color.NRGBA, style func(*material.Theme, string) material.LabelStyle) layout.FlexChild {
		return layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := style(th, txt)
			l.Color = col
			l.Alignment = text.Middle
			return l.Layout(gtx)
		})
	}

	ledgerText := "Ledger is empty — no inventions filed yet."
	if len(d.ledger) > 0 {
		var lines []string
		for i, inv := range d.ledger {
			if i >= 4 {
				break
			}
			mark := "APPROVED"
			if !inv.approved {
				mark = "rejected"
			}
			lines = append(lines, fmt.Sprintf("• %s (%s) — %s", inv.name, inv.model, mark))
		}
		ledgerText = strings.Join(lines, "\n")
	}

	return layout.UniformInset(unit.Dp(16)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical, Spacing: layout.SpaceBetween}.Layout(gtx,
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
					centred("BUGAPP-003", red, material.H4),
					centred("Dept. of Unnecessary Bug Inventions", ink, material.Subtitle1),
					centred("Bugs are free !!!", brass, material.Subtitle1),
					centred(fmt.Sprintf("%d filed · %d approved", len(d.ledger), d.approvedN),
						ink, material.H6),
				)
			}),
			// the blueprint bench: tap it to invent too
			layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
				size := gtx.Constraints.Max
				area := clip.RRect{Rect: image.Rectangle{Max: size}, SE: 20, SW: 20, NE: 20, NW: 20}.Push(gtx.Ops)
				event.Op(gtx.Ops, d)
				for {
					ev, ok := gtx.Event(pointer.Filter{Target: d, Kinds: pointer.Press})
					if !ok {
						break
					}
					if pe, isPtr := ev.(pointer.Event); isPtr && pe.Kind == pointer.Press {
						if d.current == nil || d.stamped {
							d.invent(gtx.Now)
						} else {
							d.stamp(gtx.Now)
						}
					}
				}
				drawBench(gtx, th, d, size)
				area.Pop()
				return layout.Dimensions{Size: size}
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					slotBtn(powerBtn, "⚡ Power: "+powerSources[d.powerIdx].name+"  ›",
						powerSources[d.powerIdx].col),
					slotBtn(mechBtn, "⚙ Mechanism: "+mechanisms[d.mechIdx].name+"  ›",
						mechanisms[d.mechIdx].col),
					slotBtn(purpBtn, "★ Purpose: "+purposes[d.purpIdx]+"  ›",
						color.NRGBA{R: 110, G: 100, B: 160, A: 255}),
				)
			}),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layout.Flex{Axis: layout.Horizontal}.Layout(gtx,
					bigBtn(inventBtn, "INVENT!", red),
					bigBtn(stampBtn, "STAMP IT", green),
					bigBtn(resetBtn, "Reset", brass),
				)
			}),
			centred(d.msg, ink, material.Body1),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				l := material.Body2(th, ledgerText)
				l.Color = ink
				l.Alignment = text.Middle
				return l.Layout(gtx)
			}),
		)
	})
}

// --- drawing -----------------------------------------------------------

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

// drawBench draws the blueprint, the gadget assembled from the chosen
// parts, its name plate, and the big rubber stamp when stamped.
func drawBench(gtx layout.Context, th *material.Theme, d *dept, size image.Point) {
	W, H := float32(size.X), float32(size.Y)
	u := float32(gtx.Dp(unit.Dp(1)))
	now := float64(time.Now().UnixMilli()) / 1000

	// blueprint paper with grid
	rect(gtx, 0, 0, W, H, color.NRGBA{R: 46, G: 84, B: 128, A: 255})
	grid := color.NRGBA{R: 90, G: 130, B: 170, A: 120}
	step := 28 * u
	for x := step; x < W; x += step {
		stroke(gtx, []f32.Point{{x, 0}, {x, H}}, 1, grid)
	}
	for y := step; y < H; y += step {
		stroke(gtx, []f32.Point{{0, y}, {W, y}}, 1, grid)
	}
	// corner screws
	for _, c := range []f32.Point{{16, 16}, {W/u - 16, 16}, {16, H/u - 16}, {W/u - 16, H/u - 16}} {
		ellipse(gtx, c.X*u, c.Y*u, 6*u, 6*u, brass)
		stroke(gtx, []f32.Point{{c.X*u - 4*u, c.Y * u}, {c.X*u + 4*u, c.Y * u}}, 2*u, ink)
	}

	cx, cy := W*0.5, H*0.42
	powCol := powerSources[d.powerIdx].col
	mechCol := mechanisms[d.mechIdx].col
	bob := float32(math.Sin(now*2.4)) * 4 * u
	cy += bob

	// gear behind the gadget, slowly turning (drawn as teeth + ring)
	gearCol := color.NRGBA{R: 200, G: 215, B: 235, A: 90}
	gr := 86 * u
	for k := 0; k < 10; k++ {
		a := now*0.35 + float64(k)*2*math.Pi/10
		ellipse(gtx, cx+float32(math.Cos(a))*gr, cy+float32(math.Sin(a))*gr,
			17*u, 17*u, gearCol)
	}
	ellipse(gtx, cx, cy, gr, gr, gearCol)
	ellipse(gtx, cx, cy, gr*0.72, gr*0.72, color.NRGBA{R: 46, G: 84, B: 128, A: 255})

	// mechanism: rotor blades / umbrella / wings, by slot parity of name
	switch d.mechIdx % 4 {
	case 0: // whirlygig rotor on top
		for k := 0; k < 3; k++ {
			a := now*5 + float64(k)*2*math.Pi/3
			tip := f32.Pt(cx+float32(math.Cos(a))*58*u, cy-64*u+float32(math.Sin(a))*16*u)
			stroke(gtx, []f32.Point{{cx, cy - 64*u}, tip}, 9*u, mechCol)
			ellipse(gtx, tip.X, tip.Y, 11*u, 8*u, mechCol)
		}
		stroke(gtx, []f32.Point{{cx, cy - 64*u}, {cx, cy - 34*u}}, 6*u, ink)
	case 1: // tiny umbrella
		var um clip.Path
		um.Begin(gtx.Ops)
		um.MoveTo(f32.Pt(cx-72*u, cy-40*u))
		um.QuadTo(f32.Pt(cx, cy-118*u), f32.Pt(cx+72*u, cy-40*u))
		um.QuadTo(f32.Pt(cx+36*u, cy-56*u), f32.Pt(cx, cy-40*u))
		um.QuadTo(f32.Pt(cx-36*u, cy-56*u), f32.Pt(cx-72*u, cy-40*u))
		um.Close()
		paint.FillShape(gtx.Ops, mechCol, clip.Outline{Path: um.End()}.Op())
		stroke(gtx, []f32.Point{{cx, cy - 78*u}, {cx, cy - 30*u}}, 5*u, ink)
	case 2: // polka-dot wings, flapping
		flap := float32(math.Sin(now*7)) * 14 * u
		for _, s := range []float32{-1, 1} {
			ellipse(gtx, cx+s*62*u, cy-18*u-flap, 42*u, 20*u,
				color.NRGBA{R: mechCol.R, G: mechCol.G, B: mechCol.B, A: 190})
			for _, dot := range []f32.Point{{48, -24}, {70, -12}, {58, -4}} {
				ellipse(gtx, cx+s*dot.X*u, cy+dot.Y*u-flap, 6*u, 6*u, cream)
			}
		}
	case 3: // springy antennae with bells
		for _, s := range []float32{-1, 1} {
			var pts []f32.Point
			for i := 0; i <= 12; i++ {
				t := float32(i) / 12
				pts = append(pts, f32.Pt(
					cx+s*(14+34*t)*u+float32(math.Sin(float64(t)*9+now*6))*5*u,
					cy-(52+40*t)*u))
			}
			stroke(gtx, pts, 4*u, mechCol)
			tip := pts[len(pts)-1]
			ellipse(gtx, tip.X, tip.Y, 9*u, 9*u, color.NRGBA{R: 245, G: 197, B: 66, A: 255})
		}
	}

	// power source: a glowing core the gadget sits on
	glow := uint8(90 + 60*math.Sin(now*4))
	ellipse(gtx, cx, cy+52*u, 58*u, 20*u,
		color.NRGBA{R: powCol.R, G: powCol.G, B: powCol.B, A: glow})
	rect(gtx, cx-46*u, cy+40*u, cx+46*u, cy+58*u, powCol)
	for i := 0; i < 5; i++ { // vents
		x := cx + float32(i*18-36)*u
		stroke(gtx, []f32.Point{{x, cy + 44*u}, {x, cy + 54*u}}, 4*u, ink)
	}
	// little wheels
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+s*38*u, cy+66*u, 13*u, 13*u, ink)
		ellipse(gtx, cx+s*38*u, cy+66*u, 5*u, 5*u, brass)
	}

	// the bug operator: body, shell, head, proud expression
	for _, s := range []float32{-1, 1} {
		for j := 0; j < 3; j++ {
			stroke(gtx, []f32.Point{
				{cx + s*26*u, cy + float32(j*12)*u},
				{cx + s*46*u, cy + float32(j*12+14)*u},
				{cx + s*50*u, cy + 42*u},
			}, 5*u, ink)
		}
	}
	ellipse(gtx, cx, cy+8*u, 34*u, 38*u, mechCol)
	ellipse(gtx, cx-11*u, cy-6*u, 14*u, 19*u, color.NRGBA{R: 255, G: 255, B: 255, A: 60})
	stroke(gtx, []f32.Point{{cx, cy - 28*u}, {cx, cy + 44*u}}, 3*u, ink)
	for _, s := range []f32.Point{{-17, 0}, {17, 0}, {-15, 22}, {15, 22}} {
		ellipse(gtx, cx+s.X*u, cy+8*u+s.Y*u, 5*u, 5*u, ink)
	}
	hy := cy - 42*u
	ellipse(gtx, cx, hy, 19*u, 16*u, color.NRGBA{R: 90, G: 64, B: 44, A: 255})
	for _, s := range []float32{-1, 1} {
		ellipse(gtx, cx+s*8*u, hy-3*u, 7*u, 8*u, cream)
		ellipse(gtx, cx+s*8*u, hy-2*u, 3.5*u, 4*u, ink)
		// safety goggles strap
		stroke(gtx, []f32.Point{{cx + s*15*u, hy - 6*u}, {cx + s*19*u, hy - 8*u}}, 4*u, brass)
	}
	ellipse(gtx, cx, hy-4*u, 17*u, 10*u, color.NRGBA{R: 160, G: 220, B: 240, A: 90})
	var smile clip.Path
	smile.Begin(gtx.Ops)
	smile.MoveTo(f32.Pt(cx-7*u, hy+6*u))
	smile.QuadTo(f32.Pt(cx, hy+13*u), f32.Pt(cx+7*u, hy+6*u))
	paint.FillShape(gtx.Ops, ink, clip.Stroke{Path: smile.End(), Width: 3 * u}.Op())

	// name plate
	plateY := H * 0.80
	rect(gtx, W*0.08, plateY-34*u, W*0.92, plateY+52*u, cream)
	rect(gtx, W*0.08, plateY-34*u, W*0.92, plateY-28*u, brass)
	name, sub := "??? — press INVENT!", "tap the blueprint, or the big red button"
	if d.current != nil {
		name = d.current.name + " · " + d.current.model
		sub = d.current.purpose
	}
	drawPlateText(gtx, th, name, sub, size, plateY)

	// the stamp, slamming down with a squash
	if d.stamped && d.current != nil {
		age := time.Since(d.stampAt).Seconds()
		scale := float32(1)
		if age < 0.22 {
			scale = 1.7 - float32(age/0.22)*0.7
		}
		label, col := "APPROVED", green
		if !d.current.approved {
			label, col = "REJECTED", red
		}
		sx, sy := W*0.68, H*0.30
		// rotate -12 degrees about the stamp centre, scaled for the slam
		tr := op.Affine(f32.Affine2D{}.
			Scale(f32.Pt(sx, sy), f32.Pt(scale, scale)).
			Rotate(f32.Pt(sx, sy), -0.21)).Push(gtx.Ops)
		bw, bh := 104*u, 34*u
		rr := clip.RRect{
			Rect: image.Rectangle{
				Min: image.Pt(int(sx-bw), int(sy-bh)),
				Max: image.Pt(int(sx+bw), int(sy+bh)),
			}, SE: 12, SW: 12, NE: 12, NW: 12,
		}
		paint.FillShape(gtx.Ops, color.NRGBA{R: col.R, G: col.G, B: col.B, A: 36}, rr.Op(gtx.Ops))
		paint.FillShape(gtx.Ops, col, clip.Stroke{Path: rr.Path(gtx.Ops), Width: 6 * u}.Op())
		// stamp text, laid out centred in the box
		gtx2 := gtx
		gtx2.Constraints = layout.Exact(image.Pt(int(bw*2), int(bh*2)))
		off := op.Offset(image.Pt(int(sx-bw), int(sy-bh))).Push(gtx.Ops)
		layout.Center.Layout(gtx2, func(gtx layout.Context) layout.Dimensions {
			l := material.H5(th, label)
			l.Color = col
			l.Alignment = text.Middle
			return l.Layout(gtx)
		})
		off.Pop()
		tr.Pop()
	}
}

func drawPlateText(gtx layout.Context, th *material.Theme, name, sub string,
	size image.Point, plateY float32) {
	u := float32(gtx.Dp(unit.Dp(1)))
	w := int(float32(size.X) * 0.84)
	x := int(float32(size.X) * 0.08)
	off := op.Offset(image.Pt(x, int(plateY-26*u))).Push(gtx.Ops)
	gtx2 := gtx
	gtx2.Constraints = layout.Constraints{Max: image.Pt(w, int(80*u))}
	layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx2,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.H6(th, name)
			l.Color = ink
			l.Alignment = text.Middle
			return l.Layout(gtx)
		}),
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			l := material.Body2(th, sub)
			l.Color = ink
			l.Alignment = text.Middle
			return l.Layout(gtx)
		}),
	)
	off.Pop()
}

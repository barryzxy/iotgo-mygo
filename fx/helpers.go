// Package fx holds backdrops, particles, borders and text fills.
package fx

import (
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// scene is a clipped backdrop that content sits on.
func scene(content func()) ui.Element {
	c := ui.Current()
	if content == nil {
		panic("fx: a backdrop needs content")
	}
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(style.Fill), style.MinHeight(t.Space(40)), style.Radius(t.Radius), style.Overflow(style.Clip))
}

// // mounted marks the frame the component was built in. A component body runs
// // once in 1.0, so this is the mount rather than a reading taken
// // each frame, which is what 0.11.1's keyed loop meant: a drawing counts from
// // the frame it appeared, so a recorded clip opens where the loop began
// // instead of wherever the wall clock happened to be.
func mounted() time.Time { return ui.Current().Now() }

// // phase is a loop's place from 0 to 1 in the frame being
// // painted, for a drawing that moves with time. 0.11.1 kept the loop on
// // the element and returned this frame's value, so effects read it where they
// // stood; 1.0 has the Draw pace itself with p.Now and p.AnimationFrame (docs/ui/motion.md), which
// // also parks a backdrop scrolled out of view instead of asking for frames.
// // Reduced motion rests at 0: callers compare the phase, so resting at 1
// // as an animated loop does would flip them.
func phase(p *ui.Painter, start time.Time, period time.Duration) float32 {
	if p.ReduceMotion() {
		return 0
	}
	p.AnimationFrame()
	return float32(p.Now().Sub(start)%period) / float32(period)
}

// // spin cycles 0 to 1 every period for as long as the component
// // lasts, for the cases a Draw cannot pace: a value a style needs,
// // such as a gradient's angle. Read it with Get inside s.Dynamic or an
// // attribute given a function, so the binding runs each frame and not the
// // component. ui.Loop rests at 1 while the desktop asks for less motion, which
// // for a turning gradient lands on the same stop as 0.
func spin(period time.Duration) *ui.Animated { return ui.Loop(period, ui.Linear) }

// rnd is a fixed pseudo-random fraction for i and salt.
func rnd(i int, salt uint32) float32 {
	s := uint32(i)*747796405 + 2891336453 + salt*2654435761
	w := ((s >> ((s >> 28) + 4)) ^ s) * 277803737
	return float32((w>>22)^w) / float32(math.MaxUint32+1.0)
}

// fract is the part of v after its floor.
func fract(v float32) float32 { return v - float32(math.Floor(float64(v))) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// palette is the theme's four signal colors.
func palette(t *ui.Theme) []style.Color {
	return []style.Color{t.Accent, t.Success, t.Warning, t.Danger}
}

// at is a gradient stop of col at place.
func at(col style.Color, place float32) ui.GradientStop {
	return ui.GradientStop{Color: col, At: place}
}

// segment strokes a straight line at any angle.
func segment(p *ui.Painter, x0, y0, x1, y1, width float32, col style.Color) {
	var l ui.Path
	p.StrokePath(l.MoveTo(x0, y0).LineTo(x1, y1), width, col)
}

// glow paints a soft disc fading out from its center.
func glow(p *ui.Painter, x, y, radius float32, col style.Color, alpha float32) {
	const rings = 12
	for i := range rings {
		var disc ui.Path
		p.FillPath(disc.Circle(x, y, radius*(1-float32(i)/rings)), col.Alpha(alpha/rings))
	}
}

// // pointer is what follow keeps: where the pointer is in the box, eased,
// // and how far the hover has faded in.
type pointer struct {
	x, y, a *ui.Animated
	over    *ui.Signal[bool]
}

// follow eases toward the pointer and fades with hover. 1.0 has no PointerPosition to ask
// each frame: OnPointerMove reports where in the element's box the pointer is and OnHover
// // when it left, so each writes a signal and the animated values follow
// // it. A Draw reads them with move, which peeks — a tracked read
// // there has no binding to subscribe — and asks for the next frame
// // while the light still moves.
func follow(root ui.Element) pointer {
	pos := ui.NewSignal(ui.Point{})
	over := ui.NewSignal(false)
	p := pointer{
		x:    ui.AnimateTo(func() float32 { return pos.Get().X }, ui.Smooth),
		y:    ui.AnimateTo(func() float32 { return pos.Get().Y }, ui.Smooth),
		a:    ui.AnimateTo(func() float32 { return unit(over.Get()) }, ui.Smooth),
		over: over,
	}
	root.OnPointerMove(func(x, y float32) {
		pos.Set(ui.Point{X: x, Y: y})
		if !over.Peek() {
			p.x.Jump(x)
			p.y.Jump(y)
		}
		over.Set(true)
	})
	// Entering snaps the light onto the pointer instead of drifting it from where it was
	// left, which is what 0.11.1's "just entered" test did before each Jump.
	root.OnHover(func(in bool) {
		if in {
			p.x.Jump(pos.Peek().X)
			p.y.Jump(pos.Peek().Y)
			over.Set(true)
			return
		}
		over.Set(false)
	})
	return p
}

// // move is where the light is in the frame being painted. It asks
// // for the next frame while the pointer is still over the element or
// // a value has yet to settle, because nothing here binds: the drawing is
// // what makes the frames happen (docs/ui/motion.md).
func (p pointer) move(pt *ui.Painter) (x, y, a float32) {
	x, y, a = p.x.Peek(), p.y.Peek(), p.a.Peek()
	if p.over.Peek() || !p.x.Settled() || !p.y.Settled() || !p.a.Settled() {
		pt.AnimationFrame()
	}
	return
}

// // burst returns a reading of 0 to 1 that starts over each time
// // run moves on, and calls fire then. It rests at 1 before the
// // first change, which is how 0.11.1 read as well: a burst is something
// // the caller asked for by bumping run, not something that greets the first
// // frame, and 1 is what every caller already reads as "nothing left to
// // draw".
//
// // A burst needs no animated value: it is the time since one moment,
// // so the moment goes in a signal and the reading subtracts it from
// // the frame's own time, asking for the next frame while it is still
// // in the air (docs/ui/motion.md). Once it is over it stops asking. fire carries
// // the sound and the log that belong to the same beat, so they
// // need no watch of their own and no skip of Watch's first apply
// // — that one runs now, with prev as the zero value, whether or
// // not run ever moved.
func burst(run *ui.Signal[uint64], d time.Duration, fire func(v uint64)) func(p *ui.Painter) float32 {
	c := ui.Current()
	at := ui.NewSignal[time.Time](time.Time{})
	ui.Watch(run.Get, func(v, prev uint64) {
		if v == prev {
			return
		}
		at.Set(c.Now())
		if fire != nil {
			fire(v)
		}
	})
	return func(p *ui.Painter) float32 {
		start := at.Peek()
		if start.IsZero() || p.ReduceMotion() {
			return 1
		}
		k := float32(p.Now().Sub(start)) / float32(d)
		if k >= 1 {
			return 1
		}
		p.AnimationFrame()
		return k
	}
}

// tap is a click's place in its box, and when.
type tap struct {
	x, y float32
	at   time.Time
}

// // taps cues each press on root, kept for life. 1.0 gives no position
// // to poll beside a click, so the press comes through OnPointer with where
// // in the box it landed: a click the keyboard makes paints no burst,
// // which is the honest reading for an effect that follows a pointer. The
// // list is a signal of a slice, so NewSignalFunc; handlers write it and
// // repaint. What comes back is a reading taken in the frame being painted,
// // as with burst: it drops what has aged out and asks for the
// // next frame while anything is left to fade, so the drawing paces itself
// // and rests once the last tap has gone.
func taps(root ui.Element, name string, cue sound.Cue, life time.Duration) func(p *ui.Painter) []tap {
	c := ui.Current()
	list := ui.NewSignalFunc[[]tap](nil, nil)
	press := ui.NewSignal(ui.Point{X: -1, Y: -1})
	record := func(x, y float32) {
		if c.Preferences().ReduceMotion {
			return
		}
		now := c.Now()
		keep := fading(list.Peek(), now, life)
		next := append(slices.Clone(keep), tap{x: x, y: y, at: now})
		list.Set(next)
		sound.Play(cue)
		kit.Log(name, "tap", "count", len(next))
		root.Repaint()
	}
	root.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerPress {
			press.Set(ui.Point{X: ev.X, Y: ev.Y})
		}
	})
	root.OnClick(func() {
		pt := press.Peek()
		if pt.X < 0 {
			b := root.LayoutBounds()
			pt = ui.Point{X: b.W / 2, Y: b.H / 2}
		}
		record(pt.X, pt.Y)
	})
	return func(p *ui.Painter) []tap {
		keep := fading(list.Peek(), p.Now(), life)
		if len(keep) > 0 {
			p.AnimationFrame()
		}
		return keep
	}
}

// // fading drops the entries older than life from a list kept in time
// // order, as of now. The lists are appended as things happen, so what
// // is still alive is a suffix: this takes no allocation in a frame.
// // Trail's marks are the same shape, so they share the type.
func fading(list []tap, now time.Time, life time.Duration) []tap {
	i := slices.IndexFunc(list, func(v tap) bool { return now.Sub(v.at) < life })
	if i < 0 {
		return nil
	}
	return list[i:]
}

// paint fills A to B; Flow waves stops by Shift.
var paint = shader.MustCompile(`package main

var A vec4
var B vec4
var Shift float
var Flow float

func Fragment(dst vec4, pos vec2) vec4 {
	x := pos.x / rectSize().x
	f := mix(x, 0.5+0.5*sin(6.2832*(x-Shift)), Flow)
	c := mix(A, B, f)
	return vec4(c.rgb*c.a, c.a)
}
`)

// headline is the bold span the text fills draw.
func headline(text string) ui.Span {
	c := ui.Current()
	if text == "" {
		panic("fx: text effects need text")
	}
	return ui.Span{Text: text, Style: style.Of(style.FontSize(ui.Untrack(c.Theme).Rem(1.5)), style.FontWeight(700))}
}

// filled is a labeled box sized to s. 1.0 measures spans outside a painter with
// ui.ShapeRichText, which lays them out as a RichText of one would; the shader fills then
// have a box of the text's own size to paint into.
func filled(s ui.Span) ui.Element {
	l := ui.ShapeRichText([]ui.Span{s}, style.Of(), 0)
	return ui.Box().Style(style.Width(l.Width), style.Height(l.Height)).Style(style.NoShrink(true)).Role(ui.RoleText).Label(s.Text)
}

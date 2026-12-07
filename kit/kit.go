// Package kit holds helpers three or more components share.
package kit

import (
	"log/slog"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Press shrinks e while it is pressed.
func Press(e ui.Element) ui.Element {
	p := style.Transform{}
	if e.Pressed() {
		p.Scale = 0.97
	}
	return e.AnimatePose(p, ui.Snappy)
}

// Lift raises e 2 DIP while it is hovered.
func Lift(e ui.Element) ui.Element {
	p := style.Transform{}
	if e.Hovered() {
		p.Y = -2
	}
	return e.AnimatePose(p, ui.Snappy)
}

// Arrive eases from a pose to rest on first build.
func Arrive(e ui.Element, from style.Transform, delay time.Duration) ui.Element {
	p := e.Keyframes("crychic.arrive", []ui.Keyframe{{Value: 1}, {At: 200 * time.Millisecond, Value: 0, Ease: ui.EaseOut}},
		ui.KeyframeOptions{Delay: delay})
	s := from.Scale
	if s == 0 {
		s = 1
	}
	k := 1 + (s-1)*p
	return e.Translate(from.X*p, from.Y*p).Scale(k, k).Style(ui.LiveOpacity(1 - from.Fade*p))
}

var popSpring = ui.Bouncy

// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
var (
	// Enter fades an element in from 4 DIP below.
	Enter = ui.ElementTransition{
		Duration: 160 * time.Millisecond,
		Enter:    &ui.Motion{Y: 4},
		Exit:     &ui.Motion{Y: 4},
	}
	// Pop scales an element in and out with a bounce.
	Pop = ui.ElementTransition{
		Animation: &popSpring,
		Enter:     &ui.Motion{Scale: 0.9},
		Exit:      &ui.Motion{Scale: 0.9},
	}
)

// Clicked reports e.Clicked and plays cue when true.
func Clicked(e ui.Element, cue sound.Cue) bool {
	if !e.Clicked() {
		return false
	}
	sound.Play(cue)
	return true
}

// Changed reports e.Changed and plays cue when true.
func Changed(e ui.Element, cue sound.Cue) bool {
	if !e.Changed() {
		return false
	}
	sound.Play(cue)
	return true
}

// Card returns the shared card surface.
//
// 只给表面，不给内衬：满幅内容的卡（代码块、文件卡、商品卡）故意贴着边框排布，
// 在这里装默认 Padding 会把它们撑开。要留白由调用方取档位
// theme.InsetCard.Pad(c)，这样同一个角色在各包里仍是一个数。
func Card() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(Shade(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Radius(t.Radius), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: Shade(0.06)}))
}

// Settle rebuilds when e's laid-out read differs from used.
func Settle(e ui.Element, used []float32, read func() []float32) {
	c := ui.Current()
	e.DrawOver(func(*ui.Painter, ui.Rect) {
		if !slices.Equal(read(), used) {
			// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
			c.Invalidate()
		}
	})
}

// Resting reports e let go and still.
func Resting(e ui.Element) bool {
	_, _, held := e.Dragged()
	return !held && !e.Dragging() && !e.Transitioning()
}

// Slide keys content, sliding in toward the side moved to.
func Slide(key int, content func()) {
	c := ui.Current()
	t := c.Theme()
	box := ui.Box().Style(style.Overflow(style.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(box, "key", func() int { return key })
	dir := ui.Local(box, "dir", func() float32 { return 1 })
	if key != *last {
		*dir = 1
		if key < *last {
			*dir = -1
		}
		*last = key
	}
	shift := *dir * t.Space(8)
	if c.Direction() == ui.RightToLeft {
		shift = -shift
	}
	box.Children(func() {
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		ui.Column().Key(key).Transition(ui.ElementTransition{Enter: &ui.Motion{X: shift}, Exit: &ui.Motion{X: -shift}}).
			Children(content)
	})
}

// Inside clips fn to its box rounded by radius.
func Inside(radius float32, fn func(p *ui.Painter, r ui.Rect)) func(p *ui.Painter, r ui.Rect) {
	return func(p *ui.Painter, r ui.Rect) { p.Clip(r, min(radius, r.W/2, r.H/2), func() { fn(p, r) }) }
}

// Shade is black at alpha a, for shadows.
func Shade(a float32) style.Color { return style.RGBA(0, 0, 0, a) }

// Muted returns secondary text.
func Muted(s string) ui.Element {
	return ui.Text(s).Style(style.TextColor(style.Palette.TextMuted))
}

// Numeric returns text whose digits roll on change.
func Numeric(s string) ui.Element {
	return ui.Text(s).ContentTransition(ui.ContentTransition{Numeric: true})
}

// Log records a component state change at debug level.
func Log(component, event string, args ...any) {
	slog.Debug("crychic: "+component+" "+event, args...)
}

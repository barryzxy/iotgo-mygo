package input

import (
	"math"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberInputOptions tune a NumberInput.
type NumberInputOptions struct {
	// Min, Max and Step bound what is typed and what an arrow moves by.
	// A Max of zero reads as the hundred the other number fields stop at.
	Min, Max, Step float64
	// NoStepper drops the arrows, for a cell with no room for them.
	NoStepper bool
	// Placeholder is what an empty field shows; caller copy.
	Placeholder string
	// Suffix is a unit painted inside the box, after the number.
	// The ms of a wait, the percent of a share. It is caller copy
	// and names nothing of its own: the value stays the number alone, so
	// what is typed, stepped and written back is not the unit's business.
	// An empty suffix draws nothing.
	Suffix string
}

// NumberInput types a number, and steps it by arrow or key.
//
// NumberField only rolls between its arrows. This one takes what is typed,
// which is what a port, a baud rate or a scaling factor needs. Label names
// the field and both arrows for assistive technology; it is caller copy,
// and nothing is drawn for it.
//
// Usage:
//
//	box := input.NumberInput("Slave ID", app.slave, input.NumberInputOptions{
//		Min: 1, Max: 247, Step: 1,
//	})
//	box.Style(style.Width(110))
//	box.OnChange(func() {
//		s.dirty = true
//	})
//
// Text that parses inside the bounds lands at once. A half-typed draft stays
// while the field holds the focus and goes back to the value when it loses
// it. A value the app sets replaces the draft either way.
func NumberInput(label string, value *ui.Signal[float64], o NumberInputOptions) ui.Element {
	c := ui.Current()
	if value == nil || !finite(value.Peek()) {
		panic("input: NumberInput needs a finite value")
	}
	if o.Max == 0 && o.Min == 0 {
		o.Max = 100
	}
	if !finite(o.Min) || !finite(o.Max) || o.Min > o.Max || !finite(o.Step) || o.Step < 0 {
		panic("input: NumberInput needs ordered bounds and a step that is not negative")
	}
	if o.Step == 0 {
		o.Step = 1
	}
	t := c.Theme()
	format := func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	root := numberBase()
	border := style.Palette.Border
	if root.FocusWithin() {
		border = style.Palette.Accent
	}
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return border }, ui.Snappy).Get))
	text := ui.NewSignal(format(value.Peek()))
	// carried is the number the field's own text last stood for, so a value the
	// app sets replaces a draft while the field's own writing does not.
	carried := ui.NewSignal(value.Peek())
	ui.Watch(value.Get, func(v, was float64) {
		if v == was || v == carried.Peek() {
			return
		}
		carried.Set(v)
		text.Set(format(v))
	})
	set := func(v float64) {
		v = min(o.Max, max(o.Min, v))
		if v == value.Peek() {
			return
		}
		carried.Set(v)
		value.Set(v)
		root.SetChanged()
	}
	advance := func(delta float64) {
		// Rounding through the decimals the value and the step need keeps a
		// step of a tenth from leaving binary tails behind.
		now := value.Peek()
		v := now + delta
		p := math.Pow10(max(digits(now), digits(o.Step)))
		if finite(v * p) {
			v = math.Round(v*p) / p
		}
		set(v)
		text.Set(format(value.Peek()))
	}
	root.Children(func() {
		arrow := func(word, glyph string, delta float64, atBound func() bool) {
			b := ui.ButtonBase().Label(word+" "+label).
				Style(style.Padding(theme.ControlPadY(), t.Space(1)), style.TextColor(style.Palette.TextMuted))
			// Whether an arrow is spent is read with every step rather than once as
			// the row was made.
			b.Disabled(func() bool { return atBound() })
			kit.Press(b).Children(func() { ui.Text(glyph) })
			b.OnClick(func() {
				advance(delta)
				sound.Play(sound.Tick)
				kit.Log("NumberInput", "stepped", "value", value.Peek())
			})
		}
		if !o.NoStepper {
			arrow("Decrease", "−", -o.Step, func() bool { return value.Get() <= o.Min })
		}
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.TextInputBase(text)
		field.Placeholder(o.Placeholder)
		field.Style(style.Grow(1), style.MinWidth(0), style.Padding(theme.ControlPadY(), t.Space(2)))
		field.Label(label)
		field.Range(o.Min, o.Max, value)
		field.Step(o.Step)
		wireChanged(root, field, func() {
			// Only text that reads as a number inside the bounds lands; a draft
			// stays in the box until the field lets go of it.
			if v, err := strconv.ParseFloat(strings.TrimSpace(text.Get()), 64); err == nil && finite(v) && v >= o.Min && v <= o.Max {
				set(v)
			}
		})
		// The arrows are the field's own keys, so they ride its shortcuts.
		field.OnShortcut(0, ui.KeyUp, func() { advance(o.Step) })
		field.OnShortcut(0, ui.KeyDown, func() { advance(-o.Step) })
		// The draft is replaced by the value it settled on when the field lets go
		// of the focus or submits, which were polled every frame before.
		field.OnSubmit(func() { text.Set(format(value.Peek())) })
		field.OnFocus(func(on bool) {
			if !on {
				text.Set(format(value.Peek()))
			}
		})
		if o.Suffix != "" {
			// Inside the box rather than beside it: the box keeps whatever width
			// the row leaves it, and the unit does not have to fight the number
			// for room. It holds its own width, so a tight box clips the number
			// the person can still read in the arrows, not the word that says
			// what the number means. It is padded rather than left flush, since the
			// number it follows and the arrow that comes after it are both drawn
			// without a gap of their own.
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Suffix).Style(style.NoShrink(true), style.Padding(0, t.Space(1), 0, t.Space(1)))
		}
		if !o.NoStepper {
			arrow("Increase", "+", o.Step, func() bool { return value.Get() >= o.Max })
		}
	})
	return root
}

// digits counts the decimals a number is shown with.
func digits(v float64) int {
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if i := strings.IndexByte(s, '.'); i >= 0 {
		return len(s) - i - 1
	}
	return 0
}

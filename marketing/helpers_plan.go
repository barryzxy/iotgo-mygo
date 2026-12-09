package marketing

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	t := theme()
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	t := theme()
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// action is a pill button; room caps its label.
func action[V style.LengthValue](label, mark string, solid bool, room V) ui.Element {
	t := theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.NoShrink(true), style.Padding(t.Space(2.25), t.Space(4)), style.Radius(999)))
	bHot := kit.Hover(b)
	// The hover is read inside each binding: a value taken once here would
	// paint the frame the view was made on and never move again.
	hot := func() float32 { return unit(bHot.Get()) }
	if solid {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Text, 0.12*hot()) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	} else {
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, hot()) }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}
	shift := ui.AnimateTo(hot, ui.Snappy)
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
			if mark != "" {
				// LivePose reads the animated value at paint time, so the
				// nudge follows the spring without rebuilding the style.
				glyph(mark, 16).Style(ui.LivePose(func() style.Transform { return style.Transform{X: t.Space(0.75) * shift.Get()} }))
			}
		})
	})
}

// emailField is a bordered email input; it returns the input.
func emailField(label string, email *ui.Signal[string]) *ui.TextInputElement {
	return fieldIn(ui.Row().Style(style.Grow(1), style.Basis(theme().Space(40)), style.MinWidth(0)), label, "mail", email)
}

// fieldIn fills frame with a mark and an input. The value is a signal: the
// field edits it in place, and the component's bindings follow it. It
// returns the input itself, so the caller can wire its submit.
func fieldIn(frame ui.Element, label, mark string, value *ui.Signal[string]) *ui.TextInputElement {
	t := theme()
	frame.Style(style.Gap(t.Space(2))).Style(style.Align(style.Center)).Style(style.Padding(t.Space(2), t.Space(3))).Style(style.Radius(999)).Style(style.Background(style.Palette.Background))
	frame.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
	var in *ui.TextInputElement
	frame.Children(func() {
		glyph(mark, 16).Style(style.TextColor(style.Palette.TextMuted))
		in = ui.TextInputBase(value).Placeholder(label)
		in.Label(label)
		in.Style(style.FontSize(t.Rem(0.86)), style.Grow(1), style.MinWidth(0))
	})
	return in
}

// heading is a centered section title and line.
func heading(title, text string) {
	t := theme()
	if title == "" && text == "" {
		return
	}
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
		if title != "" {
			kit.Arrive(ui.Text(title).Style(style.FontSize(t.Rem(1.3)), style.FontWeight(style.Bold), style.Width(style.Fill), style.TextAlign(style.Center)), style.Transform{Y: t.Space(2)}, 0)
		}
		if text != "" {
			kit.Muted(text).Style(style.FontSize(t.Rem(0.86)), style.Width(style.Fill), style.MaxWidth(t.Space(110)), style.TextAlign(style.Center), style.Wrap(true))
		}
	})
}

// price shows whole amounts bare and others with cents.
func price(v float64) string {
	if v == math.Trunc(v) {
		return decimal(v, 0)
	}
	return decimal(v, 2)
}

// Plan is a pricing plan; Yearly is billed yearly.
type Plan struct {
	Name, Text      string
	Monthly, Yearly float64
	Features        []string
	Highlight       bool
	Badge           string
}

// PlanWords word a plan card; Choose takes the name.
type PlanWords struct{ Currency, Per, Free, Choose, Start, Current string }

func (w *PlanWords) fill() {
	def(&w.Currency, "$")
	def(&w.Per, "/ month")
	def(&w.Free, "Free")
	def(&w.Choose, "Choose %s")
	def(&w.Start, "Get started")
	def(&w.Current, "Current plan")
}

func validPlan(component string, p Plan) {
	if strings.TrimSpace(p.Name) == "" || !(p.Monthly >= 0 && p.Monthly <= 1e9) || !(p.Yearly >= 0 && p.Yearly <= 1e9) {
		panic(fmt.Sprintf("marketing: %s plan %q needs a name and prices of 0 to 1e9", component, p.Name))
	}
	unique(component, p.Features)
}

// planCard draws one plan; current disables its button.
func planCard(p Plan, yearly bool, current func() bool, w PlanWords) (root, button ui.Element) {
	t := theme()
	root = card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(5)))
	if p.Highlight {
		root.Style(style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Accent)).Style(style.Background(t.Background.Mix(t.Accent, 0.04)))
	}
	root.Children(func() {
		if p.Badge != "" {
			ui.Row().Children(func() {
				kit.Arrive(kit.Chip(p.Badge, style.Palette.Accent), style.Transform{Scale: 0.8}, 200*time.Millisecond)
			})
		}
		ui.Text(p.Name).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
		if p.Text != "" {
			kit.Muted(p.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
		}
		amount := p.Monthly
		if yearly {
			amount = p.Yearly
		}
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
			if amount == 0 {
				ui.Text(w.Free).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.NoShrink(true))
				return
			}
			kit.Numeric(w.Currency+price(amount)).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			kit.Muted(w.Per).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true), style.Padding(0, 0, t.Space(1), 0))
		})
		// The label and the child text follow current, so a table that moves
		// the choice updates the card without a rebuild.
		label := func() string {
			if current() {
				return w.Current
			}
			return fmt.Sprintf(w.Choose, p.Name)
		}
		shown := func() string {
			if current() {
				return w.Current
			}
			return w.Start
		}
		button = kit.Press(ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.Padding(t.Space(2.25), t.Space(3)), style.Radius(999)).Disabled(current)).Key("choose")
		bHot := kit.Hover(button)
		if p.Highlight {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Accent.Mix(t.Text, 0.12*unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
		} else {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		}
		button.Children(func() {
			ui.Text(shown).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
		})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.75)), style.Padding(t.Space(1), 0, 0, 0))
		list.Children(func() {
			for i, f := range p.Features {
				r := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
				kit.Stagger(list, r, i).Children(func() {
					glyph("check", 14).Style(style.TextColor(style.Palette.Success))
					ui.Text(f).Style(style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	})
	return root, button
}

// arrow is a round outlined icon button.
func arrow(label, mark string) ui.Element {
	t := theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)))
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() { glyph(mark, 16) })
}

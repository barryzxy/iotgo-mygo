// Package marketing holds landing page components.
package marketing

import (
	"fmt"
	"math"
	"net/mail"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

// glyph is a Lucide icon size DIP square.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(surface(), style.Transform{Y: c.Theme().Space(2)}, 0)
}

// surface is a card that leaves arrival to its caller.
func surface() ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Shadow(style.Palette.Text.Alpha(0.06)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Column().Style(style.Width(style.Fill), style.Radius(t.Radius*1.5), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Background), style.Shadow(style.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: style.Palette.Text.Alpha(0.06)}))
}

// tile is a tinted icon square.
func tile(mark string, ink style.Color, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink))
	return box.Children(func() { glyph(mark, size*0.5) })
}

// unique panics when items repeat or are blank.
func unique(component string, items []string) {
	seen := map[string]bool{}
	for _, s := range items {
		if strings.TrimSpace(s) == "" || seen[s] {
			panic(fmt.Sprintf("marketing: %s item %q is blank or repeated", component, s))
		}
		seen[s] = true
	}
}

// number groups an integer for the current locale.
func number(n any) string {
	c := ui.Current()
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), n, i18n.NumberOptions{Integer: true})
}

// avatar is a photo or initials circle units wide.
func avatar(name string, photo *ui.Bitmap, units float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(units * 0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return display.Avatar(name, photo).Style(style.Width(t.Space(units)), style.Height(t.Space(units))).Style(style.FontSize(t.Rem(units*0.08)), style.NoShrink(true), style.AlignSelf(style.Center))
}

// action is a pill button; room caps its label.
func action(label, mark string, solid bool, room float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.NoShrink(true), style.Padding(t.Space(2.25), t.Space(4)), style.Radius(999)))
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	hover := unit(b.Hovered())
	if solid {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Text, 0.12*hover) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, hover) }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	shift := b.AnimateTo("nudge", hover, ui.Snappy)
	return b.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
			if mark != "" {
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				glyph(mark, 16).Translate(t.Space(0.75)*shift, 0)
			}
		})
	})
}

func validEmail(s string) bool {
	_, err := mail.ParseAddress(s)
	return err == nil
}

// emailField is a bordered email input; it returns the input.
func emailField(label string, email *string) ui.Element {
	c := ui.Current()
	// TODO(mygo 1.0): .Basis(c.Theme().Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return fieldIn(ui.Row().Style(style.Grow(1), style.Basis(c.Theme().Space(40)), style.MinWidth(0)), label, "mail", email)
}

// fieldIn fills frame with a mark and an input.
func fieldIn(frame ui.Element, label, mark string, value *string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	var in ui.Element
	frame.Style(style.Gap(t.Space(2))).Style(style.Align(style.Center)).Style(style.Padding(t.Space(2), t.Space(3))).Style(style.Radius(999)).Style(style.Background(style.Palette.Background))
	frame.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
	frame.Children(func() {
		glyph(mark, 16).Style(style.TextColor(style.Palette.TextMuted))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		in = ui.TextInputBase(value).Placeholder(label).Label(label).Style(style.FontSize(t.Rem(0.86)), style.Grow(1), style.MinWidth(0))
	})
	return in
}

// heading is a centered section title and line.
func heading(title, text string) {
	c := ui.Current()
	t := c.Theme()
	if title == "" && text == "" {
		return
	}
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
		if title != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(title).Style(style.FontSize(t.Rem(1.3)), style.FontWeight(style.Bold), style.Width(style.Fill), style.TextAlign(style.Center)), style.Transform{Y: t.Space(2)}, 0)
		}
		if text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(110)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(text).Style(style.FontSize(t.Rem(0.86)), style.Width(style.Fill), style.MaxWidth(t.Space(110)), style.TextAlign(style.Center), style.Wrap(true))
		}
	})
}

// decimal formats v with digits places for the current locale.
func decimal(v float64, digits int) string {
	c := ui.Current()
	if digits == 0 {
		return number(v)
	}
	return i18n.FormatNumber(c.Region().FormatLocale(c.Locale()), v, i18n.NumberOptions{MinFractionDigits: digits, MaxFractionDigits: digits})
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
func planCard(p Plan, yearly, current bool, w PlanWords) (root, button ui.Element) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(style.Gap(t.Space(3)), style.Padding(t.Space(5)))
	if p.Highlight {
		root.Style(style.BorderWidth(t.Space(0.5)), style.BorderColor(style.Palette.Accent)).Style(style.Background(t.Background.Mix(t.Accent, 0.04)))
	}
	root.Children(func() {
		if p.Badge != "" {
			ui.Row().Children(func() {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(p.Badge, style.Palette.Accent), style.Transform{Scale: 0.8}, 200*time.Millisecond)
			})
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(p.Name).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.SingleLine(true))
		if p.Text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(p.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
		}
		amount := p.Monthly
		if yearly {
			amount = p.Yearly
		}
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Align(style.End)).Children(func() {
			if amount == 0 {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(w.Free).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.NoShrink(true))
				return
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(1.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(w.Currency+price(amount)).Style(style.FontSize(t.Rem(1.8)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(w.Per).Style(style.FontSize(t.Rem(0.78)), style.NoShrink(true), style.Padding(0, 0, t.Space(1), 0))
		})
		label, shown := fmt.Sprintf(w.Choose, p.Name), w.Start
		if current {
			label, shown = w.Current, w.Current
		}
		button = kit.Press(ui.ButtonBase().Label(label).Style(style.Width(style.Fill), style.Padding(t.Space(2.25), t.Space(3)), style.Radius(999)).Disabled(current)).Key("choose")
		if p.Highlight {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Accent.Mix(t.Text, 0.12*unit(button.Hovered())) }, ui.Snappy).Get)).Style(style.TextColor(style.Palette.AccentText))
		} else {
			button.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(button.Hovered())) }, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(style.Palette.Border))
		}
		button.Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(shown).Style(style.FontSize(t.Rem(0.84)), style.FontWeight(style.Bold), style.MinWidth(0), style.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.75)), style.Padding(t.Space(1), 0, 0, 0))
		list.Children(func() {
			for i, f := range p.Features {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				r := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
				kit.Stagger(list, r, i).Children(func() {
					glyph("check", 14).Style(style.TextColor(style.Palette.Success))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(f).Style(style.FontSize(t.Rem(0.8)), style.Grow(1), style.MinWidth(0))
				})
			}
		})
	})
	return root, button
}

// arrow is a round outlined icon button.
func arrow(label, mark string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(9)), style.Height(t.Space(9))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Border)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.SurfaceHover, unit(b.Hovered())) }, ui.Snappy).Get))
	return b.Children(func() { glyph(mark, 16) })
}

// circle is a round path centered on cx, cy.
func circle(cx, cy, r float32) *ui.Path {
	const k = 0.5522847498
	var p ui.Path
	p.MoveTo(cx, cy-r)
	p.CubeTo(cx+r*k, cy-r, cx+r, cy-r*k, cx+r, cy)
	p.CubeTo(cx+r, cy+r*k, cx+r*k, cy+r, cx, cy+r)
	p.CubeTo(cx-r*k, cy+r, cx-r, cy+r*k, cx-r, cy)
	p.CubeTo(cx-r, cy-r*k, cx-r*k, cy-r, cx, cy-r)
	return p.Close()
}

// star is a filled five-point star inside r.
func star(r ui.Rect) *ui.Path {
	var p ui.Path
	cx, cy := r.X+r.W/2, r.Y+r.H*0.54
	outer, inner := min(r.W, r.H)/2, min(r.W, r.H)/5
	for i := range 10 {
		rad := outer
		if i%2 == 1 {
			rad = inner
		}
		th := float64(i) * math.Pi / 5
		x, y := cx+rad*float32(math.Sin(th)), cy-rad*float32(math.Cos(th))
		if i == 0 {
			p.MoveTo(x, y)
		} else {
			p.LineTo(x, y)
		}
	}
	return p.Close()
}

// rating draws five stars filled to score of 5.
func rating(score float64, size float32) {
	ui.Row().Style(style.Gap(size*0.15), style.NoShrink(true)).Children(func() {
		for i := range 5 {
			fill := float32(max(0, min(1, score-float64(i))))
			ui.Box().Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillPath(star(r), style.Palette.TextMuted.Alpha(0.25))
				if fill > 0 {
					p.Clip(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, 0, func() { p.FillPath(star(r), style.Palette.Warning) })
				}
			})
		}
	})
}

// countdown is whole seconds left; it wakes each second.
func countdown(until time.Time) int64 {
	c := ui.Current()
	now := c.Now()
	// Unix seconds: Sub saturates past 292 years.
	secs := until.Unix() - now.Unix()
	if until.Nanosecond() > now.Nanosecond() {
		secs++
	}
	if secs <= 0 {
		return 0
	}
	frac := time.Duration((until.Nanosecond() - now.Nanosecond() + 1e9) % 1e9)
	if frac == 0 {
		frac = time.Second
	}
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(frac + time.Millisecond)
	return secs
}

// counted picks one or many by n.
func counted(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf(one, n)
	}
	return fmt.Sprintf(many, n)
}

// dot joins two meta texts with a drawn dot.
func dot() {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(style.Width(t.Space(0.75)), style.Height(t.Space(0.75))).Style(style.NoShrink(true), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.6)))
}

// track is a switch drawing with a sliding knob.
func track(on, hover bool) {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Style(style.Width(t.Space(9)), style.Height(t.Space(5))).Style(style.NoShrink(true), style.Radius(999))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Border, 0.6*unit(hover)).Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	x := b.AnimateTo("knob", unit(on), ui.Snappy)
	pad := t.Space(0.5)
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		d := r.H - 2*pad
		p.Fill(ui.Rect{X: r.X + pad + x*(r.W-r.H), Y: r.Y + pad, W: d, H: d}, style.Palette.Background, d/2)
	})
}

// Post is a blog post; zero Minutes hides read time.
type Post struct {
	Title, Excerpt, Tag, Author string
	Photo, Cover                *ui.Bitmap
	Date                        time.Time
	Minutes                     int
}

// PostWords word a post; Date is a layout, Read minutes.
type PostWords struct{ Date, Read string }

func (w *PostWords) fill() {
	def(&w.Date, "Jan 2, 2006")
	def(&w.Read, "%d min read")
}

func validPost(component string, p Post) {
	if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.Author) == "" || p.Date.IsZero() || p.Minutes < 0 || p.Minutes > 600 {
		panic(fmt.Sprintf("marketing: %s post %q needs an author, a date and 0 to 600 minutes", component, p.Title))
	}
}

// meta is read time then the date, which truncates.
func meta(p Post, w PostWords) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(t.Space(1.5)), style.Align(style.Center))
	seen := row.LayoutBounds().W
	kit.Settle(row, []float32{seen}, func() []float32 { return []float32{row.LayoutBounds().W} })
	// Read time gets at most half the line.
	room := t.Space(20)
	if seen > 0 {
		room = max(t.Space(6), seen/2)
	}
	row.Children(func() {
		if p.Minutes > 0 {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(room) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(w.Read, p.Minutes)).Style(style.FontSize(t.Rem(0.72)), style.NoShrink(true), style.MaxWidth(room), style.SingleLine(true))
			dot()
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(p.Date.Format(w.Date)).Style(style.FontSize(t.Rem(0.72)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
	})
}

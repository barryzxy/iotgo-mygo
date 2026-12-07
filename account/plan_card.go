package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Plan is one billing plan; Period and Note are optional.
type Plan struct {
	Name, Price, Period, Note string
	Features                  []string
}

// PlanCardOptions word the card.
type PlanCardOptions struct{ Current, Change string }

// PlanCard shows the current plan with change; cue Tap.
func PlanCard(plan Plan, current bool, change *bool, o PlanCardOptions) ui.Element {
	c := ui.Current()
	if plan.Name == "" || plan.Price == "" || change == nil {
		panic(fmt.Sprintf("account: PlanCard %q needs a name, price and state", plan.Name))
	}
	def(&o.Current, "Current plan")
	def(&o.Change, "Change plan")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5)))
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	root.Border(1, root.AnimateColor("line", t.Border.Mix(t.Accent, unit(current)), ui.Snappy))
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			tile("sparkles", s.Palette.Accent, t.Space(9))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(plan.Name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			if current {
				kit.Chip(o.Current, s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.End)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(plan.Price).Style(s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.NoShrink(true))
				if plan.Period != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(plan.Period).Style(s.FontSize(t.Rem(0.85)), s.Padding(0, 0, t.Space(1), 0), s.NoShrink(true))
				}
			})
			if plan.Note != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(plan.Note).Style(s.FontSize(t.Rem(0.78)), s.Wrap(true), s.Width(s.Fill))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
		list.Children(func() {
			for i, feature := range plan.Features {
				if feature == "" {
					panic(fmt.Sprintf("account: PlanCard %q feature must not be empty", plan.Name))
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(5), t.Space(5)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.14)), s.TextColor(s.Palette.
						Success)).Children(func() { glyph("check", 12) })
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(feature).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0))
				})
			}
		})
		b := outline(o.Change, o.Change, "arrow-right-left", s.Palette.Text).Style(s.Width(s.Fill))
		// TODO(mygo 1.0): this handler changes *change, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		b.OnClick(func() {
			*change = true
			root.SetChanged()
			sound.Play(sound.Tap)
			kit.Log("PlanCard", "change")
		})
	})
	return root
}

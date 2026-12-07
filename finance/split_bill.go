package finance

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SplitBillOptions word the card.
type SplitBillOptions struct{ Title, People, Each, Decrease, Increase string }

// SplitBill splits a total among people; cue Tick.
func SplitBill(total float64, people *int, currency string, o SplitBillOptions) ui.Element {
	c := ui.Current()
	if total < 0 || !finite(total) || people == nil || *people < 1 || *people > 100 || currency == "" {
		panic("finance: SplitBill has invalid data")
	}
	def(&o.Title, "Split the bill")
	def(&o.People, "People")
	def(&o.Each, "Per person")
	def(&o.Decrease, "Decrease")
	def(&o.Increase, "Increase")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("receipt", o.Title, func() { money(total, currency).Style(s.FontWeight(s.Bold), s.NoShrink(true)) })
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.People).Style(s.FontSize(t.Rem(0.8)))
					ui.Row().Children(func() {
						shown := min(*people, 6)
						// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						for i := range shown {
							// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
							c.Key(i)
							// TODO(mygo 1.0): .Background(palette(t, i).Mix(t.Background, 0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							face := ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(palette(t, i).Mix(t.Background, 0.8)), s.TextColor(palette(t, i)), s.BorderWidth(2), s.BorderColor(s.Palette.
								Background))
							if i > 0 {
								// TODO(mygo 1.0): .MarginStart is an attribute now: put s.MarginStart(…) in the element's Style, given a signal or a function of the state
								face.MarginStart(-t.Space(2))
							}
							// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
							// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
							// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
							face.Transition(ui.ElementTransition{Animation: &ui.Bouncy, Enter: &ui.Motion{Scale: 0.4},
								Exit: &ui.Motion{Scale: 0.4}})
							face.Children(func() { ui.Icon(icon.Must("user")).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
						}
						// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
						if *people > shown {
							c.Key("more")
							// TODO(mygo 1.0): .MarginStart(-t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MarginStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.MarginStart(-t.Space(2)), s.Background(s.Palette.
								SurfaceHover), s.BorderWidth(2), s.BorderColor(s.Palette.
								Background)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric("+"+strconv.Itoa(*people-shown)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
									ContentTransition(ui.ContentTransition{Numeric: true})
							})
						}
					})
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).
					Children(func() {
						for _, step := range []struct {
							name, glyph string
							delta       int
						}{{o.Decrease, "minus", -1}, {o.Increase, "plus", 1}} {
							can := *people+step.delta >= 1 && *people+step.delta <= 100
							b := kit.Press(ui.ButtonBase().Label(step.name).Tooltip(step.name).Size(t.Space(8), t.Space(8)).
								Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Disabled(!can)
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							b.Background(b.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy))
							b.Children(func() { ui.Icon(icon.Must(step.glyph)).Size(theme.IconSizeSmallPx, theme.IconSizeSmallPx) })
							if step.delta < 0 {
								// TODO(mygo 1.0): .MinWidth(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(fmt.Sprint(*people)).Style(s.FontWeight(s.Bold), s.MinWidth(t.Space(6)), s.TextAlign(s.Center)).
									ContentTransition(ui.ContentTransition{Numeric: true})
							}
							// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
							if b.Clicked() && can {
								*people += step.delta
								root.SetChanged()
								sound.Play(sound.Tick)
								kit.Log("SplitBill", "people", "value", *people)
							}
						}
					})
			})
			// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.08))).
				Children(func() {
					ui.Text(o.Each).Style(s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					money(total/float64(*people), currency).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.4)), s.TextColor(s.Palette.Accent), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
		})
	})
	return root
}

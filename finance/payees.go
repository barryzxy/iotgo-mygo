package finance

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/input"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Payee is one saved payee; Detail is an account hint.
type Payee struct{ Name, Detail string }

// PayeesOptions word the card.
type PayeesOptions struct{ Title, Placeholder, Empty string }

// Payees filters saved payees and picks one; cue Select.
func Payees(payees []Payee, query *string, selected *int, o PayeesOptions) ui.Element {
	c := ui.Current()
	if len(payees) == 0 || query == nil || selected == nil || *selected < -1 || *selected >= len(payees) {
		panic("finance: Payees needs payees, a query and a selection")
	}
	for i, p := range payees {
		if p.Name == "" || slices.IndexFunc(payees, func(x Payee) bool { return x.Name == p.Name }) != i {
			panic(fmt.Sprintf("finance: Payees name %q must be unique and not empty", p.Name))
		}
	}
	def(&o.Title, "Payees")
	def(&o.Placeholder, "Search payees")
	def(&o.Empty, "No payees match")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("users", o.Title, func() { kit.Chip(strconv.Itoa(len(payees)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2), 0, t.Space(2))).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			input.SearchField(query, input.SearchFieldOptions{Placeholder: o.Placeholder}).Style(s.Grow(1)).OnChange(func() {
				root.SetChanged()
				kit.Log("Payees", "query", "runes", utf8.RuneCountInString(*query))
			})
		})
		q := strings.TrimSpace(*query)
		hits := 0
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1.5))).FocusGroup(ui.Vertical).Role(ui.RoleList)
		list.Children(func() {
			for i, p := range payees {
				lo, hi := kit.IndexFold(p.Name, q)
				if q != "" && lo < 0 {
					continue
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				on := i == *selected
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := kit.Press(ui.ButtonBase().Label(p.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(on))
				kit.Stagger(list, row, hits)
				hits++
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on))
				}, ui.Snappy).Get))
				row.Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						display.Avatar(p.Name, nil)
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Spans(kit.Marked(t, p.Name, lo, hi)).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
							if p.Detail != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(p.Detail).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.SingleLine(true))
							}
						})
						check := ui.Icon(icon.Must("circle-check")).Style(s.Width(18), s.Height(18)).Style(s.NoShrink(true), s.TextColor(s.Palette.Accent))
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
						check.Style(ui.LiveOpacity(check.AnimateTo("on", unit(on), ui.Snappy)))
					})
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				row.OnClick(func() {
					if !on {
						*selected = i
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("Payees", "selected", "index", i)
					}
				})
			}
			if hits == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Column().Key("empty").Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(4))).Transition(kit.Enter).
					Children(func() {
						ui.Icon(icon.Must("search-x")).Style(s.Width(20), s.Height(20)).Style(s.TextColor(s.Palette.TextMuted))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
					})
			}
		})
	})
	return root
}

package overlay

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectMenuOptions tune a SelectMenu.
type SelectMenuOptions struct {
	// Placeholder shows while nothing is chosen; Empty when nothing matches.
	Placeholder, Search, Empty string
}

// SelectMenu is a button opening a searchable list of choices.
func SelectMenu(label string, options []string, chosen *int, open *bool, o SelectMenuOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(options) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(options) {
		panic(fmt.Sprintf("overlay: SelectMenu %q needs options, a choice or -1, and open", label))
	}
	for _, s := range options {
		if s == "" {
			panic(fmt.Sprintf("overlay: SelectMenu %q options need text", label))
		}
	}
	def(&o.Placeholder, "Select")
	def(&o.Search, "Search")
	def(&o.Empty, "No matches")
	t := c.Theme()
	root := ui.Box().Style(style.AlignSelf(style.Start))
	query := searchText(root, *open)
	field := opening(root, *open)
	root.Children(func() {
		// TODO(mygo 1.0): .MinWidth(t.Space(48)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(style.MinWidth(t.Space(48)), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.
			Border))).Expanded(*open)
		trigger.Background(trigger.AnimateColor("bg", style.Palette.SurfaceHover.Alpha(unit(*open || trigger.Hovered())), ui.Snappy)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *chosen < 0 {
				kit.Muted(o.Placeholder).Grow(1).SingleLine()
			} else {
				ui.Text(options[*chosen]).Style(style.Grow(1), style.SingleLine(true)).ContentTransition(ui.ContentTransition{})
			}
			chev := ui.Icon(icon.Must("chevrons-up-down")).Size(theme.IconSizePx, theme.IconSizePx).Style(style.TextColor(style.Palette.TextMuted))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			chev.Rotate(180 * chev.AnimateTo("turn", unit(*open), ui.Snappy))
		})
		if trigger.Clicked() {
			*open = !*open
			root.SetChanged()
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).Width(t.Space(64)).Padding(t.Space(1)).Gap(t.Space(1)).Radius(t.Radius).
				Background(style.Palette.Background).Border(1, style.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
			// A plain input: SearchField's wrapper cannot take focus.
			// TODO(mygo 1.0): Bind is gone: keep the element with .Ref(&el)
			search := ui.TextInput(query).Placeholder(o.Search).Label(label).Style(style.Width(style.Fill)).Bind(field)
			results(root, search, *query, len(options), func(i int) string { return options[i] }, func(int) string { return "" }, nil,
				func(i int) {
					*chosen, *open = i, false
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("SelectMenu", "chose", "index", i)
				}, o.Empty, nil)
		}).Dismissed() {
			root.SetChanged()
		}
	})
	moved(root, *open, "SelectMenu")
	return root
}

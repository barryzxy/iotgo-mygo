package navigation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DrilldownOptions tune a Drilldown.
type DrilldownOptions struct {
	// Back names the row leading up.
	Back string
}

// Drilldown slides into submenus; a back row leads out.
func Drilldown(label string, list []Node, chosen *string, trail *[]string, o DrilldownOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || chosen == nil || trail == nil {
		panic(fmt.Sprintf("navigation: Drilldown %q needs nodes, a choice and a trail", label))
	}
	nodes("Drilldown", list)
	def(&o.Back, "Back")
	t := c.Theme()
	// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Label(label)
	level := list
	for _, name := range *trail {
		at := slices.IndexFunc(level, func(n Node) bool { return n.Label == name && n.Children != nil })
		if at < 0 {
			panic(fmt.Sprintf("navigation: Drilldown %q trail %v leads to no submenu", label, *trail))
		}
		level = level[at].Children
	}
	tap := func(event string) {
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("Drilldown", event, "depth", len(*trail))
	}
	return root.Children(func() {
		kit.Slide(len(*trail), func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if len(*trail) > 0 {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key("back")
					up := kit.Press(ui.ButtonBase().Label(o.Back).Style(s.Width(s.Fill), s.Radius(t.Radius)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					up.Background(up.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(up.Hovered())), ui.Snappy)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(theme.InsetBar.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.TextColor(s.Palette.Accent)).Children(func() {
							ui.Icon(icon.Must("chevron-left")).Size(theme.IconSizePx, theme.IconSizePx)
							ui.Text((*trail)[len(*trail)-1]).Style(s.FontWeight(s.Bold), s.SingleLine(true))
						})
					})
					// TODO(mygo 1.0): this handler changes *trail, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					up.OnClick(func() {
						*trail = (*trail)[:len(*trail)-1]
						tap("up")
					})
				}
				for _, n := range level {
					c.Key(n.Label)
					r := rowBase(n.Label)
					r.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(n.Label).Style(s.Grow(1), s.SingleLine(true))
							if n.Children != nil {
								ui.Icon(icon.Must("chevron-right")).Size(theme.IconSizePx, theme.IconSizePx).Style(s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					// TODO(mygo 1.0): this handler changes *trail, *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					r.OnClick(func() {
						if n.Children != nil {
							*trail = append(*trail, n.Label)
							tap("down")
						} else {
							*chosen = strings.Join(append(append([]string{}, *trail...), n.Label), "/")
							tap("chose")
						}
					})
				}
			})
		})
	})
}

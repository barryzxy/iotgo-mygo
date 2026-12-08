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
//
// In 1.0 the trail and the choice live in signals that mirror the caller's
// pointers. kit.Slide keys its page on the trail's depth, so pressing a node
// (which sets the trail signal) re-keys the page and plays the travel, while
// the strip it slides in stays put and laid out. Hover rides s.Hover rather
// than polling Hovered().
func Drilldown(label string, list []Node, chosen *string, trail *[]string, o DrilldownOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(list) == 0 || chosen == nil || trail == nil {
		panic(fmt.Sprintf("navigation: Drilldown %q needs nodes, a choice and a trail", label))
	}
	nodes("Drilldown", list)
	def(&o.Back, "Back")
	t := ui.Untrack(c.Theme)
	tr := ptrStringSlice(trail)
	sel := ptrString(chosen)
	root := ui.Column().Style(s.Width(t.Space(64)), s.Padding(t.Space(1)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Overflow(s.Clip)).Label(label)
	tap := func(event string, depth int) {
		sound.Play(sound.Tap)
		kit.Log("Drilldown", event, "depth", depth)
	}
	return root.Children(func() {
		// The travel is kit.Slide's: its clip box and the page that moves are made
		// once, and only the page inside them is rebuilt as the trail changes.
		// Inside a ui.Dynamic the whole strip was rebuilt, and a page whose clip box
		// has never been laid out has no ancestor to enter from, so nothing slid.
		kit.Slide(func() int { return len(tr.Get()) }, func() {
			path := tr.Peek()
			level := list
			for _, name := range path {
				at := slices.IndexFunc(level, func(n Node) bool { return n.Label == name && n.Children != nil })
				if at < 0 {
					panic(fmt.Sprintf("navigation: Drilldown %q trail %v leads to no submenu", label, path))
				}
				level = level[at].Children
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Children(func() {
				if len(path) > 0 {
					up := kit.Press(ui.ButtonBase().Label(o.Back).Style(s.Width(s.Fill), s.Radius(t.Radius),
						s.Background(s.Palette.SurfaceHover.Alpha(0)),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}))).Key("back")
					up.Children(func() {
						ui.Row().Style(s.Gap(t.Space(2)), s.Padding(theme.InsetBar.Pad()), s.Align(s.Center), s.TextColor(s.Palette.Accent)).Children(func() {
							ui.Icon(icon.Must("chevron-left")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
							ui.Text(path[len(path)-1]).Style(s.FontWeight(s.Bold), s.SingleLine(true))
						})
					})
					up.OnClick(func() { tr.Set(path[:len(path)-1]); tap("up", len(path)-1) })
				}
				for _, n := range level {
					r := rowBase(n.Label).Key(n.Label)
					r.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(n.Label).Style(s.Grow(1), s.SingleLine(true))
							if n.Children != nil {
								ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
							}
						})
					})
					r.OnClick(func() {
						if n.Children != nil {
							tr.Set(append(slices.Clone(path), n.Label))
							tap("down", len(path)+1)
						} else {
							sel.Set(strings.Join(append(append([]string{}, path...), n.Label), "/"))
							tap("chose", len(path))
						}
					})
				}
			})
		})
	})
}

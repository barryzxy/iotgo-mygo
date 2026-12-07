package navigation

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BreadcrumbsOptions tune Breadcrumbs.
type BreadcrumbsOptions struct {
	// Max shows at most this many crumbs; 4 when zero.
	Max int
	// More names the menu holding the hidden crumbs.
	More string
}

// Breadcrumbs is a path; its middle folds away.
func Breadcrumbs(label string, path []string, chosen *int, o BreadcrumbsOptions) ui.Element {
	c := ui.Current()
	if o.Max == 0 {
		o.Max = 4
	}
	if label == "" || len(path) == 0 || chosen == nil || *chosen < -1 || *chosen >= len(path) || o.Max < 3 {
		panic(fmt.Sprintf("navigation: Breadcrumbs %q needs a path, a chosen index or -1, and Max >= 3", label))
	}
	def(&o.More, "More")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(1))).Role(ui.RoleGroup).Label(label)
	pick := func(i int) {
		*chosen = i
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("Breadcrumbs", "picked", "index", i)
	}
	shown := make([]int, 0, len(path))
	for i := range path {
		if len(path) <= o.Max || i == 0 || i >= len(path)-(o.Max-2) {
			shown = append(shown, i)
		}
	}
	root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for n, i := range shown {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			if n > 0 {
				ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			}
			if n == 1 && i > 1 {
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				more := kit.Press(ui.ButtonBase().Label(o.More).Tooltip(o.More).Style(s.Padding(0, t.Space(1.5)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				more.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(more.Hovered())) }, ui.Snappy).Get)).Children(func() {
					ui.Text("…")
				})
				more.Menu(func(m *ui.Menu) {
					for j := 1; j < i; j++ {
						if m.Item(path[j]).Chosen() {
							pick(j)
						}
					}
				})
				ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
			}
			if i == len(path)-1 {
				ui.Text(path[i]).Style(s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				continue
			}
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			b := kit.Press(ui.ButtonBase().Label(path[i]).Style(s.Padding(0, t.Space(1)), s.Radius(t.Radius)))
			fg := s.Palette.TextMuted
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if b.Hovered() {
				fg = s.Palette.Accent
			}
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Children(func() { ui.Text(path[i]).Style(s.SingleLine(true)) })
			b.OnClick(func() {
				pick(i)
			})
		}
	})
	return root
}

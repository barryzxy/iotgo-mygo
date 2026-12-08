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
		sound.Play(sound.Tap)
		kit.Log("Breadcrumbs", "picked", "index", i)
	}
	shown := make([]int, 0, len(path))
	for i := range path {
		if len(path) <= o.Max || i == 0 || i >= len(path)-(o.Max-2) {
			shown = append(shown, i)
		}
	}
	// Which crumbs show depends only on path/Max, fixed at build, so the row is
	// drawn once; nothing tints by chosen, so pick just writes the host pointer.
	root.Children(func() {
		for n, i := range shown {
			if n > 0 {
				ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.TextMuted)).Key(fmt.Sprintf("sep%d", i))
			}
			if n == 1 && i > 1 {
				more := kit.Press(ui.ButtonBase().Label(o.More).Tooltip(o.More).Key("more").Style(s.Padding(0, t.Space(1.5)), s.Radius(t.Radius)))
				hot := wireHover(more)
				more.Style(s.Background(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(hot.Get())) }), ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})).Children(func() {
					ui.Text("…")
				})
				more.Menu(func(m *ui.Menu) {
					for j := 1; j < i; j++ {
						m.Item(path[j]).OnClick(func() { pick(j) })
					}
				})
				ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.TextMuted)).Key("more-sep")
			}
			if i == len(path)-1 {
				ui.Text(path[i]).Key(i).Style(s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
				continue
			}
			b := kit.Press(ui.ButtonBase().Label(path[i]).Key(i).Style(s.Padding(0, t.Space(1)), s.Radius(t.Radius),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.TextColor(s.Palette.Accent)),
				ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy})))
			b.Children(func() { ui.Text(path[i]).Style(s.SingleLine(true)) })
			b.OnClick(func() {
				pick(i)
			})
		}
	})
	return root
}

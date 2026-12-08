package desktop

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LaunchApp is an app in the launcher grid.
type LaunchApp struct{ Name, Icon, Category string }

// LauncherOptions word the search.
type LauncherOptions struct{ Placeholder, Empty string }

// launchKey is what the grid depends on: the query and the pick. Keeping the two
// in one comparable key remakes the rows when either moves, as the body would
// otherwise read them once at mount.
type launchKey struct{ q, pick string }

// Launcher is an app grid filtered by query; cue Select.
func Launcher(apps []LaunchApp, query, picked *string, o LauncherOptions) ui.Element {
	def(&o.Placeholder, "Search apps")
	def(&o.Empty, "No apps match")
	names := make([]string, len(apps))
	for i, a := range apps {
		if a.Icon == "" {
			panic(fmt.Sprintf("desktop: Launcher app %q needs an icon", a.Name))
		}
		names[i] = a.Name
	}
	unique("Launcher", names)
	if query == nil || picked == nil {
		panic("desktop: Launcher needs a query and a picked app")
	}
	t := theme()
	// 查询只往里写，选中两头都写：app 从外面改选中时，网格也要跟着亮。
	typed := bind(query)
	cur := host(picked)
	root := window().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		frame := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(999), s.Background(t.SurfaceHover))
		frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
		frame.Children(func() {
			glyph("search", 16).Style(s.TextColor(t.TextMuted))
			in := ui.TextInputBase(typed).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				root.SetChanged()
				kit.Log("Launcher", "query", "runes", utf8.RuneCountInString(typed.Peek()))
			})
		})
		ui.DynamicOn(func() launchKey { return launchKey{q: typed.Get(), pick: cur.Get()} }, func(k launchKey) {
			q := strings.TrimSpace(k.q)
			var shown []LaunchApp
			for _, a := range apps {
				lo, _ := kit.IndexFold(a.Name, q)
				lc, _ := kit.IndexFold(a.Category, q)
				if q == "" || lo >= 0 || lc >= 0 {
					shown = append(shown, a)
				}
			}
			if len(shown) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), 0)).Children(func() {
					kit.Arrive(glyph("search-x", 24).Style(s.TextColor(t.TextMuted)), s.Transform{Scale: 0.7}, 0)
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.TextAlign(s.Center), s.Wrap(true))
				})
				return
			}
			grid := ui.Box().Style(s.Columns(s.Repeat(4, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2)))
			grid.Children(func() {
				for i, a := range shown {
					on := a.Name == k.pick
					b := kit.Press(ui.ButtonBase().Label(a.Name).Checked(on).Style(s.Padding(t.Space(2), t.Space(1)), s.Radius(t.Radius*1.5), s.Align(s.Center))).Key(strconv.Quote(a.Name))
					bHot := kit.Hover(

						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.SurfaceHover.Alpha(unit(bHot.Get())).Mix(t.Accent.Alpha(0.12), unit(on))
					}, ui.Snappy).Get))
					kit.Stagger(grid, b, i).Children(func() {
						ui.Column().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.MinWidth(0)).Children(func() {
							tile(a.Icon, t.Accent, t.Space(12)).Style(s.Radius(t.Radius * 2))
							ui.Text(a.Name).Style(s.FontSize(t.Rem(0.74)), s.MinWidth(0), s.MaxWidth(t.Space(22)), s.TextAlign(s.Center), s.SingleLine(true))
						})
					})
					b.OnClick(func() {
						if !on {
							cur.Set(a.Name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Launcher", "picked")
						}
					})
				}
			})
		})
	})
	return root
}

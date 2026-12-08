package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrefTab is a preferences pane's name and icon.
type PrefTab struct{ Name, Icon string }

// Preferences is a window of icon tabs; cue Select.
func Preferences(tabs []PrefTab, picked *int, body func()) ui.Element {
	names := make([]string, len(tabs))
	for i, tb := range tabs {
		if tb.Icon == "" {
			panic(fmt.Sprintf("desktop: Preferences tab %q needs an icon", tb.Name))
		}
		names[i] = tb.Name
	}
	unique("Preferences", names)
	if len(tabs) == 0 || picked == nil || *picked < 0 || *picked >= len(tabs) || body == nil {
		panic(fmt.Sprintf("desktop: Preferences needs tabs, a picked one and a body, got %d tabs", len(tabs)))
	}
	t := theme()
	// 选中的面板两头都写：标题栏、页签和正文的 key 都跟着它换。
	cur := host(picked)
	root := window().Role(ui.RoleGroup)
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Background(t.SurfaceHover), s.BorderColor(t.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Dynamic(func() { titleBar(tabs[cur.Get()].Name, true, nil) })
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Width(s.Fill)).Role(ui.RoleTabList).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(2), t.Space(3))).Children(func() {
					for i, tb := range tabs {
						on := func() bool { return cur.Get() == i }
						b := kit.Press(ui.ButtonBase().Label(tb.Name).Role(ui.RoleTab).Checked(on).Style(s.NoShrink(true), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius))).Key(strconv.Quote(tb.Name))
						bHot := kit.Hover(

							b)

						b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0.5*unit(bHot.Get())).Mix(t.Border, unit(on())) }, ui.Snappy).Get))
						ink := func() s.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }
						b.Children(func() {
							ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
								glyph(tb.Icon, 20).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink() }, ui.Snappy).Get))
								ui.Text(tb.Name).Style(s.FontSize(t.Rem(0.7)), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
							})
						})
						b.OnClick(func() {
							if !on() {
								cur.Set(i)
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("Preferences", "pane", "index", i)
							}
						})
					}
				})
			})
		})
		kit.Arrive(ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(5))), s.Transform{Y: t.Space(1)}, 0).Children(body).Key("body")
	})
	return root
}

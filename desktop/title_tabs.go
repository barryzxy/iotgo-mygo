package desktop

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TitleTabsOptions word the new-tab button.
type TitleTabsOptions struct{ New string }

// TitleTabs are tabs in a title bar; cue Select.
func TitleTabs(tabs []string, picked *int, o TitleTabsOptions) (root, add ui.Element) {
	def(&o.New, "New tab")
	unique("TitleTabs", tabs)
	if len(tabs) == 0 || picked == nil || *picked < 0 || *picked >= len(tabs) {
		panic(fmt.Sprintf("desktop: TitleTabs needs tabs and a picked one, got %d tabs", len(tabs)))
	}
	t := theme()
	at := host(picked)
	root = ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.End), s.Padding(t.Space(1.5), t.Space(2), 0, t.Space(2)), s.Background(t.
		SurfaceHover), s.BorderColor(t.
		Border), s.BorderWidth(0, 0, 1, 0)).Role(ui.RoleTabList)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	root.Children(func() {
		lights(true)
		strip := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.End))
		strip.Children(func() {
			for i, name := range tabs {
				on := func() bool { return at.Get() == i }
				b := ui.ButtonBase().Label(name).Role(ui.RoleTab).Checked(on).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.MaxWidth(t.Space(48)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius, t.Radius, 0, 0)).Key(strconv.Quote(name))
				bHot := kit.Hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.SurfaceHover.Mix(t.Border, 0.4*unit(bHot.Get())).Mix(t.Background, unit(on()))
				}, ui.Snappy).Get))
				b.Children(func() {
					ink := func() s.Color { return t.TextMuted.Mix(t.Text, unit(on())) }
					ui.Text(name).Style(s.FontSize(t.Rem(0.78)), s.TextColor(ui.AnimateColorTo(ink, ui.Snappy).Get), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
				b.OnClick(func() {
					if at.Peek() != i {
						at.Set(i)
						root.SetChanged()
						sound.Play(sound.Select)
						kit.Log("TitleTabs", "picked", "index", i)
					}
				})
			}
		})
		add = kit.Press(ui.ButtonBase().Label(o.New).Style(s.NoShrink(true), s.Padding(t.Space(1.5)), s.Margin(0, 0, t.Space(1), 0), s.Radius(999))).Key("add")
		addHot := kit.Hover(add)
		add.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0.6 * unit(addHot.Get())) }, ui.Snappy).Get))
		add.Children(func() { glyph("plus", 14).Style(s.TextColor(t.TextMuted)) })
		add.OnClick(func() {
			sound.Play(sound.Tap)
			kit.Log("TitleTabs", "new tab")
		})
	})
	return root, add
}

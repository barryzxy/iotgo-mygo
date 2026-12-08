package desktop

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SourceItem is a sidebar entry; a positive Count shows.
type SourceItem struct {
	Name, Icon string
	Count      int
}

// SourceGroup is a titled run of entries.
type SourceGroup struct {
	Title string
	Items []SourceItem
}

// SourceList is a grouped sidebar list; cue Select.
func SourceList(groups []SourceGroup, current *string) ui.Element {
	titles, names := make([]string, len(groups)), []string{}
	for i, g := range groups {
		for _, it := range g.Items {
			if it.Icon == "" || it.Count < 0 {
				panic(fmt.Sprintf("desktop: SourceList item %q needs an icon and a count of 0 or more", it.Name))
			}
			names = append(names, it.Name)
		}
		titles[i] = g.Title
	}
	unique("SourceList", titles)
	unique("SourceList", names)
	if current == nil || !slices.Contains(names, *current) {
		panic("desktop: SourceList needs a current item among its items")
	}
	t := theme()
	// 选中两头都写：点一处写进调用者的字段，调用者换值也从这里回到界面。
	// 视图只装配一次，若把 *current 直接读进 on，第二次点同一行仍会当作新选择。
	cur := host(current)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2)), s.Background(t.SurfaceHover)).Role(ui.RoleList)
	kit.Arrive(root, s.Transform{X: -t.Space(3)}, 0)
	root.Children(func() {
		for _, g := range groups {
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Key(strconv.Quote(g.Title))
			list.Children(func() {
				kit.Muted(g.Title).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true), s.Padding(0, t.Space(2), t.Space(0.5), t.Space(2)))
				for i, it := range g.Items {
					on := func() bool { return cur.Get() == it.Name }
					b := ui.ButtonBase().Label(it.Name).Role(ui.RoleListItem).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Key(strconv.Quote(it.Name))
					bHot := kit.Hover(

						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Border.Alpha(0.5*unit(bHot.Get())).Mix(t.Accent.Alpha(0.16), unit(on()))
					}, ui.Snappy).Get))
					kit.Stagger(list, b, i).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							glyph(it.Icon, 16).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
							ui.Text(it.Name).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if it.Count > 0 {
								kit.Muted(strconv.Itoa(it.Count)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
							}
						})
					})
					b.OnClick(func() {
						if !on() {
							cur.Set(it.Name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("SourceList", "picked")
						}
					})
				}
			})
		}
	})
	return root
}

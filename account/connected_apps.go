package account

import (
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// App is one connected third-party app; Icon is optional.
type App struct {
	ID, Name, Access, Since, Icon string
}

// ConnectedAppsOptions word the card; Label takes action and app.
type ConnectedAppsOptions struct{ Title, Disconnect, Empty, Label string }

// ConnectedApps disconnects apps; cue Close.
func ConnectedApps(apps *[]App, o ConnectedAppsOptions) ui.Element {
	c := ui.Current()
	if apps == nil {
		panic("account: ConnectedApps needs apps")
	}
	ids := make([]string, len(*apps))
	for i, a := range *apps {
		if a.Name == "" || a.Access == "" || a.Since == "" {
			panic(fmt.Sprintf("account: ConnectedApps %q needs a name, access and since", a.ID))
		}
		ids[i] = a.ID
	}
	unique("ConnectedApps", ids)
	def(&o.Title, "Connected apps")
	def(&o.Disconnect, "Disconnect")
	def(&o.Empty, "No apps connected")
	def(&o.Label, "%s %s")
	t := ui.Untrack(c.Theme)
	inks := []s.Color{s.Palette.Accent, s.Palette.Success, s.Palette.Warning, s.Palette.Danger}
	root := card().Role(ui.RoleList)
	gen := listGen()
	root.Children(func() {
		// 整卡随 gen 重建：断开后计数、空态与列表一起刷新。
		ui.DynamicOn(gen.Get, func(int) {
			kit.CardHead("plug", o.Title, func() { kit.Chip(fmt.Sprint(len(*apps)), s.Palette.Accent) })
			list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
			list.Children(func() {
				if len(*apps) == 0 {
					empty("unplug", o.Empty)
				}
				for i, a := range *apps {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), rowExit).Key(a.ID)
					rowHot := wireHover(row)
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						mark := a.Icon
						def(&mark, "plug")
						tile(mark, inks[i%len(inks)], t.Space(9))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(a.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
							ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
								kit.Muted(a.Access).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
								dot()
								kit.Muted(a.Since).Style(s.FontSize(t.Rem(0.75)), s.MinWidth(0), s.SingleLine(true))
							})
						})
						b := outline(fmt.Sprintf(o.Label, o.Disconnect, a.Name), o.Disconnect, "unplug", s.Palette.Danger)
						b.OnClick(func() {
							id := a.ID
							*apps = slices.DeleteFunc(slices.Clone(*apps), func(x App) bool { return x.ID == id })
							bumpList(gen)
							root.SetChanged()
							sound.Play(sound.Close)
							kit.Log("ConnectedApps", "disconnected", "count", len(*apps))
						})
					})
				}
			})
		})
	})
	return root
}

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

// Network 是a Wi-Fi network; Bars is 0 to 3。
type Network struct {
	Name   string
	Bars   int
	Secure bool
}

// WifiItemOptions 文案化item, its menu and the empty state。
type WifiItemOptions struct{ Label, Title, Empty string }

// WifiItem 是a Wi-Fi menu; opening reports; cue Select。
func WifiItem(networks []Network, current *string, o WifiItemOptions) ui.Element {
	def(&o.Label, "Wi-Fi")
	def(&o.Title, "Networks")
	def(&o.Empty, "No networks found")
	names := make([]string, len(networks))
	for i, n := range networks {
		if n.Bars < 0 || n.Bars > 3 {
			panic(fmt.Sprintf("desktop: WifiItem network %q needs 0 to 3 bars", n.Name))
		}
		names[i] = n.Name
	}
	unique("WifiItem", names)
	if current == nil || (*current != "" && !slices.Contains(names, *current)) {
		panic(fmt.Sprintf("desktop: WifiItem %q needs a current network, or none", o.Label))
	}
	t := theme()
	signal := func(bars int) string { return [4]string{"wifi-zero", "wifi-low", "wifi-high", "wifi"}[bars] }
	// 当前网络两头都写：从菜单选，或 app 从外面改，图标都跟着换。
	cur := host(current)
	at := func() int { return slices.Index(names, cur.Get()) }
	root := ui.Column().Style(s.Align(s.Start)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: -t.Space(1)}, 0)
	open := ui.NewSignal(false)
	kit.TrackOpen(open)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Role(ui.RoleMenuButton).Expanded(open.Get).Style(s.Padding(t.Space(1), t.Space(1.5)), s.Radius(t.Radius)))
		triggerHot := kit.
			Hover(trigger)

		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Border.Alpha(0.6 * max(unit(triggerHot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
		trigger.Children(func() {
			ui.Dynamic(func() {
				mark := "wifi-off"
				if i := at(); i >= 0 {
					mark = signal(networks[i].Bars)
				}
				glyph(mark, 16).ContentTransition(ui.ContentTransition{})
			})
		})
		trigger.OnClick(func() {
			open.Set(!open.Peek())
			if open.Peek() {
				root.SetChanged()
				sound.Play(sound.Open)
				kit.Log("WifiItem", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(60))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(t.Background)).Style(s.BorderWidth(1), s.BorderColor(t.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
			if len(networks) == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2))).Children(func() {
					glyph("wifi-off", 14).Style(s.TextColor(t.TextMuted))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
				}).Key("empty")
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, n := range networks {
					on := i == at()
					item := kit.Press(ui.ButtonBase().Label(n.Name).Role(ui.RoleMenuItem).Checked(on).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))).Key(strconv.Quote(n.Name))
					itemHot := kit.Hover(

						item)

					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Alpha(unit(itemHot.Get())) }, ui.Snappy).Get))
					item.Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							dot := ui.Box().Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))
							dot.Style(s.Background(t.SurfaceHover.Mix(t.Accent, unit(on))))
							dot.Children(func() {
								glyph(signal(n.Bars), 14).Style(s.TextColor(t.Text.Mix(t.AccentText, unit(on))))
							})
							ui.Text(n.Name).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if n.Secure {
								glyph("lock", 12).Style(s.TextColor(t.TextMuted))
							}
						})
					})
					item.OnClick(func() {
						open.Set(false)
						if !on {
							cur.Set(n.Name)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("WifiItem", "joined", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}

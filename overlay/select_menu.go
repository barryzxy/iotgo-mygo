package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	style "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SelectMenuOptions tune a SelectMenu.
type SelectMenuOptions struct {
	Placeholder, Search, Empty string
}

// SelectMenu is a button opening a searchable list of choices.
func SelectMenu(label string, options []string, chosen *int, open *bool, o SelectMenuOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(options) == 0 || chosen == nil || open == nil || *chosen < -1 || *chosen >= len(options) {
		panic(fmt.Sprintf("overlay: SelectMenu %q needs options, a choice or -1, and open", label))
	}
	for _, s := range options {
		if s == "" {
			panic(fmt.Sprintf("overlay: SelectMenu %q options need text", label))
		}
	}
	def(&o.Placeholder, "Select")
	def(&o.Search, "Search")
	def(&o.Empty, "No matches")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(style.AlignSelf(style.Start))
	openSig := hostOpen(root, open)
	// 选中的是宿主的 *chosen：视图只装配一次，装配时读一遍就会把占位符焊死，
	// 所以照 hostOpen 的办法把它镜像成信号，触发器上的字读这个信号。
	pick := hostInt(root, chosen)
	st := newSearchState(openSig, nil)
	root.Children(func() {
		trigger := kit.Press(ui.ButtonBase().Label(label).Style(style.MinWidth(t.Space(48)), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border))).Expanded(openSig)
		triggerHot := wireHover(trigger)
		trigger.Style(style.Background(ui.AnimateColorTo(func() style.Color { return style.Palette.SurfaceHover.Alpha(unit(openSig.Get() || triggerHot.Get())) }, ui.Snappy).Get)).Children(func() {
			// 占位符与名字按有没有选过切换，选中的名字读在绑定里：换一项只换字，
			// 不必把整块重挂。
			ui.DynamicOn(func() bool { return pick.Get() < 0 }, func(none bool) {
				if none {
					kit.Muted(o.Placeholder).Style(style.Grow(1), style.SingleLine(true))
					return
				}
				ui.Text(func() string { return options[pick.Get()] }).Style(style.Grow(1), style.SingleLine(true))
			})
			turn := ui.AnimateTo(func() float32 { return unit(openSig.Get()) }, ui.Snappy)
			ui.Icon(icon.Must("chevrons-up-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx), style.TextColor(style.Palette.TextMuted), style.Rotate(func() float32 { return 180 * turn.Get() }))
		})
		trigger.OnClick(func() {
			openSig.Set(!openSig.Get())
			root.SetChanged()
		})
		ui.PopoverBase(trigger, openSig, func(panel ui.Element) {
			panel.Style(style.Margin(t.Space(1), 0, 0, 0), style.Width(t.Space(64)), style.Padding(t.Space(1)), style.Gap(t.Space(1)), style.Radius(t.Radius), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Shadow(style.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)}), style.Origin(0.5, 0))
			kit.Arrive(panel, style.Transform{Scale: 0.95}, 0)
			search := ui.TextInputBase(st.q)
			search.Placeholder(o.Search).Label(label).AutoFocus()
			search.Style(style.Width(style.Fill))
			wireOpenFocus(openSig, search)
			name := func(i int) string { return options[i] }
			group := func(int) string { return "" }
			chose := func(i int) {
				// 写回信号而不是直接写 *chosen：触发器上的字读信号，慢一拍就是
				// 面板关了、按钮还挂着旧名字。
				pick.Set(i)
				openSig.Set(false)
				sound.Play(sound.Select)
				kit.Log("SelectMenu", "chose", "index", i)
			}
			st.keys(search, nil, func(q string) []int { return hits(q, len(options), name, group, nil) }, chose)
			results(st, len(options), name, group, nil, chose, o.Empty, nil)
		})
		onClosed(openSig, func() { root.SetChanged() })
	})
	moved(openSig, "SelectMenu", nil, nil)
	return root
}

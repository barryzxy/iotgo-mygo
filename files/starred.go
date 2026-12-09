package files

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StarredOptions name the star toggles.
type StarredOptions struct{ Star, Unstar string }

// Starred lists files with popping star toggles; cue Toggle.
func Starred(label string, list []FileItem, starred *[]bool, o StarredOptions) ui.Element {
	c := ui.Current()
	validFiles("Starred", label, list)
	unique("Starred", label, list)
	if starred == nil || len(*starred) != len(list) {
		panic(fmt.Sprintf("files: Starred %q needs one flag per file", label))
	}
	def(&o.Star, "Star")
	def(&o.Unstar, "Unstar")
	t := ui.Untrack(c.Theme)
	// 每行一个布尔信号，头部计数由它们汇总：视图只跑一轮，点星之后要靠信号重算。
	states := make([]*ui.Signal[bool], len(list))
	for i := range states {
		states[i] = ptrBool(&(*starred)[i])
	}
	count := ui.NewMemo(func() int {
		n := 0
		for _, st := range states {
			if st.Get() {
				n++
			}
		}
		return n
	})
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("star", label, func() {
			ui.Dynamic(func() {
				kit.Numeric(strconv.Itoa(count.Get())).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.Warning), style.FontWeight(style.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
		ui.Column().Style(style.Width(style.Fill), style.Padding(t.Space(1))).Children(func() {
			for i, f := range list {
				i, f := i, f
				state := states[i]
				on := func() bool { return state.Get() }
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(2)), style.Radius(t.Radius)).Key(fileKey(f))

				kit.Stagger(root, row, i).Children(func() {
					fileTile(f, t.Space(7))
					ui.Column().Style(style.Grow(1), style.MinWidth(0)).Children(func() {
						ui.Text(f.Name).Style(style.FontSize(t.Rem(0.85)), style.Width(style.Fill), style.SingleLine(true))
						if f.Path != "" {
							kit.Muted(f.Path).Style(style.FontSize(t.Rem(0.7)), style.Width(style.Fill), style.SingleLine(true))
						}
					})
					// 叫法随状态换：Label 收 getter 就跟着 on 走，不必等整行重装配。
					name := func() string {
						if on() {
							return o.Unstar + " " + f.Name
						}
						return o.Star + " " + f.Name
					}
					b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999)).Checked(on))
					bHot := kit.Hover(
						b)

					b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return style.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(style.Palette.Warning.Alpha(0.14), unit(on()))
					}, ui.Snappy).Get))
					b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Warning, unit(on())) }, ui.Snappy).Get))
					pop := ui.AnimateTo(func() float32 { return unit(on()) }, ui.Bouncy)
					b.Children(func() {
						star := ui.Icon(icon.Must("star")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx))
						// 弹一下的曲线是 pop 的函数，整条属性随补间逐帧重算。
						star.Style(style.Dynamic(func() style.Attr {
							k := 1 + 0.15*pop.Get()*(1-pop.Get())*4
							return style.Of(style.ScaleX(k), style.ScaleY(k))
						}))
					})
					b.OnClick(func() {
						state.Set(!on())
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Starred", "toggled", "index", i, "starred", !on())
					})
				})
			}
		})
	})
	return root
}

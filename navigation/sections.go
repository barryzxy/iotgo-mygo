package navigation

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sectioned 在 st 跟踪的卷轴中构建有标题的部分。
func sectioned(st *ui.ScrollState, titles []string, section func(i int)) (tops func() []float32) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	var secs []ui.Element
	ui.ScrollView().Style(style.Grow(1)).TrackScroll(st).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(6)), style.Padding(theme.InsetCard.Pad())).Children(func() {
			for i, title := range titles {
				s := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2))).Key(i)
				s.Children(func() {
					ui.Text(title).Style(style.FontWeight(style.Bold), style.FontSize(t.Rem(1.1)))
					section(i)
				})
				secs = append(secs, s)
			}
		})
	})
	return func() []float32 {
		out := make([]float32, len(secs))
		for i, s := range secs {
			out[i] = s.LayoutBounds().Y - secs[0].LayoutBounds().Y
		}
		return out
	}
}

// opener 是一颗菜单触发器，它的 V 形在打开时转过来。open 是一支信号，所以视图只跑
// 一趟之后，底色与 V 形仍会跟着面板走；link 把它上成一颗朴素的强调色触发器，
// 悬停时永远不填充。
func opener(label string, open *ui.Signal[bool], link bool) ui.Element {
	t := ui.Untrack(ui.Current().Theme)
	fg := style.Palette.Text
	if link {
		fg = style.Palette.Accent
	}
	bg := func() style.Color {
		if link {
			return style.Palette.SurfaceHover.Alpha(0)
		}
		return style.Palette.SurfaceHover.Alpha(unit(open.Get()))
	}
	b := kit.Press(ui.ButtonBase().Label(label).Style(
		style.Gap(t.Space(1)), style.Padding(t.Space(1.5), t.Space(2.5)), style.Radius(t.Radius),
		style.Background(bg),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.TextColor(fg),
		ui.Animate(&ui.Transition{Colors: true, Animation: ui.Snappy}),
	)).Expanded(open)
	b.Children(func() {
		ui.Text(label).Style(style.SingleLine(true))
		turn := ui.AnimateTo(func() float32 { return unit(open.Get()) }, ui.Snappy)
		ui.Icon(icon.Must("chevron-down")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).
			Style(style.Rotate(func() float32 { return 180 * turn.Get() }))
	})
	return b
}

// 单击即可打开切换的翻盖，提示“打开”。
func toggled(b ui.Element, open *ui.Signal[bool]) {
	b.OnClick(func() {
		if open.Set(!open.Peek()); open.Peek() {
			sound.Play(sound.Open)
		}
	})
}

// popup 在触发器下面新开的一叠面板里画出 body，开合跟的是一支信号。
// 1.0 的 ui.Popover 收 *Signal[bool] 与一个 func(panel) 去构建内容；
// 面板照旧上好样式，body 嵌在里头。
func popup(trigger ui.Element, open *ui.Signal[bool], body func()) {
	t := ui.Untrack(ui.Current().Theme)
	kit.TrackOpen(open)
	toggled(trigger, open)
	ui.Popover(trigger, open, func(panel ui.Element) {
		kit.Arrive(ui.Column().Style(style.Gap(t.Space(0.5)), style.Padding(t.Space(1))), style.Transform{Scale: 0.96}, 0).Children(body)
	})
}

// checked 是带有弹出检查的菜单行。
func checked(label string, on bool, lead func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return rowBase(label).Checked(on).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			if lead != nil {
				lead()
			}
			ui.Text(label).Style(style.Grow(1), style.SingleLine(true))
			mark := ui.Box().Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.NoShrink(true))
			if on {
				mark.Children(func() {
					kit.Arrive(ui.Icon(icon.Must("check")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent)), style.Transform{Scale: 0.5}, 0)
				})
			}
		})
	})
}

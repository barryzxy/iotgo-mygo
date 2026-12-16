package tmaitools

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sectionButton 是左栏的一个分节入口。
//
// 外观与 form.SettingsPage 的分类行同源（Accent 淡底加 Accent 字，悬停走 SurfaceHover），
// 因为库里只该有一种「侧栏里被选中的那一行」。参考实现那条 inset 3px 指示条没有搬过来：
// 它在网页上是唯一的选中线索，而这里淡底与字色已经在说同一件事，再画一条就多出第二种选中态。
func sectionButton(sec Section, on bool, choose func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key(sec.ID).Label(sec.Name).Tooltip(sec.Name).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(t.Radius), s.Padding(theme.InsetBar.Pad())).
		Checked(on))
	hot := kit.Hover(b)
	ink := s.Palette.Text
	if on {
		ink = s.Palette.Accent
	}
	bg := func() s.Color {
		switch {
		case on:
			return s.Palette.Accent.Alpha(0.12)
		case hot.Get():
			return s.Palette.SurfaceHover
		}
		return s.Palette.Surface.Alpha(0)
	}
	b.Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() { ui.Text(sec.Name).Style(s.Width(s.Fill), s.SingleLine(true)) })
	kit.Click(b, sound.Select, func() {
		if on {
			return
		}
		choose()
		kit.Log("TmaiToolsPage", "section", sec.ID)
	})
}

// toolRow 是中栏列表的一行：图标颗、名称、说明，搜索跨节时上面还有一行分节名。
//
// 三档图标规范里的 B 档（图标加文字并存）：图标只是这一件是什么的提示，
// 名称与说明才是能被读到的东西，所以图标从不单独出现，行的无障碍名也仍是工具名。
// 说明两行截断：各仓的工具说明长短不一，一行会把「按位或掩码」这类句子切掉。
func toolRow(hit Hit, on bool, choose func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	tl := hit.Tool
	tip := tl.Name
	if tl.Description != "" {
		tip = tl.Name + " — " + tl.Description
	}
	b := kit.Press(ui.ButtonBase().Key(tl.ID).Label(tl.Name).Tooltip(tip).
		Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(t.Radius), s.Padding(theme.InsetBar.Pad())).
		Checked(on))
	hot := kit.Hover(b)
	ink := s.Palette.Text
	if on {
		ink = s.Palette.Accent
	}
	bg := func() s.Color {
		switch {
		case on:
			return s.Palette.Accent.Alpha(0.12)
		case hot.Get():
			return s.Palette.SurfaceHover
		}
		return s.Palette.Surface.Alpha(0)
	}
	b.Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				// 图标颗与参考实现的 36 见方同量，但取 Space 的整倍，密度换了它跟着缩。
				ui.Box().Style(s.Width(t.Space(9)), s.Height(t.Space(9)), s.Shrink(0), s.Radius(t.Radius),
					s.Justify(s.Center), s.Align(s.Center), s.Background(s.Palette.Accent.Alpha(0.14))).
					Children(func() {
						ui.Icon(icon.Must(tl.glyph())).Style(s.Width(t.Space(5)), s.Height(t.Space(5)))
					})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					if hit.Cross {
						ui.Text(hit.Section.Name).Style(s.FontSize(t.Rem(0.7)),
							s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					}
					ui.Text(tl.Name).Style(s.Width(s.Fill), s.SingleLine(true), s.Ellipsis("…"),
						s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)))
					if tl.Description != "" {
						ui.Text(tl.Description).Style(s.Width(s.Fill), s.MaxLines(2), s.Ellipsis("…"),
							s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.TextMuted))
					}
				})
			})
		})
	kit.Click(b, sound.Select, func() {
		if on {
			return
		}
		choose()
		kit.Log("TmaiToolsPage", "tool", tl.ID)
	})
}

// railToggle 是右栏工具条上唯一那颗：开合右边的面板。
//
// 图标规范 A 档（图标为主、文字进 tooltip），但 label 仍是 PageWords 里的一条译文，
// 不是一句写死的英文。OnClick 由这颗自己留着——它不对应任何宿主的路由。
func railToggle(w PageWords, open bool, toggle func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key("tmaitools-side-toggle").Label(w.ToggleSide).Tooltip(w.ToggleSide).
		Style(s.Width(t.Space(9)), s.Height(t.Space(9)), s.Shrink(0), s.Radius(t.Radius),
			s.Justify(s.Center), s.Align(s.Center), s.Background(s.Transparent)).Checked(open))
	hot := kit.Hover(b)
	bg := func() s.Color {
		switch {
		case open:
			return s.Palette.Accent.Alpha(0.12)
		case hot.Get():
			return s.Palette.SurfaceHover
		}
		return s.Palette.Surface.Alpha(0)
	}
	ink := s.Palette.TextMuted
	if open {
		ink = s.Palette.Accent
	}
	b.Style(s.Background(ui.AnimateColorTo(bg, ui.Snappy).Get)).Style(s.TextColor(ink)).
		Children(func() {
			name := "panel-right-open"
			if open {
				name = "panel-right-close"
			}
			ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
	kit.Click(b, sound.Select, toggle)
}

package appkit

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// railItemSize 是折叠侧栏一行的边长，取自宿主两处 ui_kit 的同名常量。
const railItemSize = 24

// RailItem 是侧栏折成图标条时的单独一行。
//
// 整条 rail 用 `layout.Rail`；这里只画其中一行，因为宿主的 rail 由自己的
// 路由渲染，行与行之间插得进分组、分隔与徽标。key 由调用方给，label 仍是
// 无障碍名与 tooltip；选中态不带点击语义，点击由调用方挂 `.OnClick(...)`，
// 音效却由行自己发——侧栏的行发声，与 `navigation.NavRail` 一致。那一声音效
// 落在按下时播，因为 1.0 的 OnClick 只有一个槽位，要留给宿主的路由。
//
// 不复用 `navigation.NavRail` 的行绘制：那一行是「图标在上、文字在下」的
// 宽行（t.Space(20) 里还要摆下 label），宿主折栏那档只有 24 见方、文字全部
// 收进 tooltip（图标规范 A 档）。两者不是同一种行，硬套会改掉了宿主的密度。
func RailItem(key, label, iconName string, selected bool) ui.Element {
	return RailItemTip(key, label, "", iconName, selected)
}

// RailItemTip 允许 tooltip 与 label 不同，例如把状态拼进悬停文字。
func RailItemTip(key, label, tip, iconName string, selected bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	// Selected() 默认铺满 Accent 并把字色换成 AccentText。rail 行的图标自己写死
	// Accent，蓝底上等于隐身——必须用 Checked(...) 盖掉那套默认，不能只设一层
	// 普通 Background（Selected 态下普通底色赢不过 Checked）。
	b := ui.ButtonBase().Key(key).Label(label).Style(s.Width(railItemSize), s.Height(railItemSize)).
		Style(s.Radius(t.Radius), s.Justify(s.Center), s.Background(s.Transparent), s.TextColor(s.Palette.Text),
			s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))).
		Selected(selected)
	if tip == "" {
		tip = label
	}
	b.Tooltip(tip)
	b.Children(func() {
		ui.Icon(icon.Must(iconName)).Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.TextColor(s.Palette.Accent))
	})
	// 按下出声，OnClick 留给宿主的路由——理由同 navRow。
	b.OnPress(func(down bool) {
		if !down {
			sound.Play(sound.Select)
		}
	})
	return b
}

// NavItem 是侧栏的一个入口行，配色与 `navigation.SideNav` 的行一致。
//
// 单列的 SideNav 一次接管整张列表，宿主的侧栏却要在分组之间自己插行，
// 所以把单行形态开放出来；样式仍取库内既有那套，避免出现第二种侧栏行。
// groupID 取自父容器的 Element.ID()：非零时选中底色在行间滑动，
// 与 navigation.SideNav 一致；传 0 则仅有颜色渐变。
func NavItem(key, label, iconName string, selected bool, groupID uint64) ui.Element {
	return navRow(key, label, iconName, selected, groupID, sound.Select, nil)
}

// NavExternal 是一个跳出本应用的侧栏行，末尾的外链标记是它唯一的区别。
func NavExternal(key, label, iconName string) ui.Element {
	return navRow(key, label, iconName, false, 0, sound.Tap, func() {
		ui.Icon(icon.Must("external-link")).Style(s.Width(11), s.Height(11)).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// navMark 让滑动胶囊在行间被识别为同一元素。
type navMark struct{ id uint64 }

// navGlide 返回带 Snappy 动画的位置过渡，与 navigation.glide 同构。
func navGlide(id uint64) s.Attr {
	return ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true, Size: true, Colors: true, Shadow: true, Match: navMark{id}})
}

// navRow 画一行的骨架，cue 是点它时发的那一声，trailing 是可选的末尾插槽。
//
// 两个导出件共用这一段，否则外链行要么重画一遍，要么往里追加第二个子树。
// 选中色沿用 `navigation` 侧栏行那套（Accent 淡化底 + Accent 文字）；
// groupID 非零时带滑动胶囊——底色 Box 用 navGlide 标记为同一元素，
// 选中切换时 MyGo 自动把它从旧位置滑到新位置。
func navRow(key, label, iconName string, selected bool, groupID uint64, cue sound.Cue, trailing func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Key(key).Label(label).Style(s.Width(s.Fill), s.MinWidth(0), s.Radius(t.Radius)))
	fg := s.Palette.TextMuted
	if selected {
		fg = s.Palette.Accent
	}
	// 目标是这一轮算好的一个色，不是信号：用 NewAnimatedColor 而不是
	// AnimateColorTo。后者会为一个跟着闭包的 Watch 建效果，而闭包读不到任何信号，
	// 1.0 会把它报成「首轮没读到信号的 Watch，从此不会再跑」——这里也没有可跟的
	// 东西，色已经定下来了。
	b.Style(s.TextColor(ui.NewAnimatedColor(fg, ui.Snappy).Get))
	b.Children(func() {
		face := func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(theme.InsetRow.Pad()), s.Align(s.Center))
			if trailing == nil {
				row.Children(func() {
					ui.Icon(icon.Must(iconName)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(label).Style(s.SingleLine(true))
				})
				return
			}
			row.Children(func() {
				ui.Icon(icon.Must(iconName)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				ui.Text(label).Style(s.SingleLine(true), s.Grow(1), s.MinWidth(0))
				trailing()
			})
		}
		if groupID == 0 {
			// 无滑动胶囊：底色走颜色动画，同理不经 AnimateColorTo（见上）。
			bg := s.Palette.SurfaceHover.Alpha(0)
			if selected {
				bg = s.Palette.Accent.Alpha(0.12)
			}
			b.Style(s.Background(ui.NewAnimatedColor(bg, ui.Snappy).Get))
			face()
			return
		}
		// 有滑动胶囊：Grid 叠两层，选中底色是独立 Box，靠 Transition 滑位置。
		ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
			if selected {
				ui.Box().Key("mark").Style(s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.12)), s.ColumnStart(1), s.RowStart(1), navGlide(groupID))
			}
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1)).Children(face).Key("face")
		})
	})
	// 那一声挂在按下上：1.0 的 OnClick 只有一个槽位，宿主要拿它做路由，
	// 行若占着就把它顶掉；按下这一路没人抢，声音与路由因此各走各的。
	b.OnPress(func(down bool) {
		if !down {
			sound.Play(cue)
		}
	})
	return b
}

// navChildIndent 是二级行要缩进的量：父行的内边距、图标与两者之间的间隙。
//
// 照搬宿主的算式而不是随手写一个数，图标列和文字列才会对齐。
func navChildIndent(t *ui.Theme) float32 {
	return t.Space(2) + t.Space(4.5) + t.Space(2)
}

// NavChildRow 是侧栏的二级行：父行去掉图标，note 收尾说明这一行是什么。
//
// note 与 label 相同时留空——一台没名字的机器读起来就是它的主机名，没必要说两遍。
// key 来自调用方而不是 label，因为两行完全可能同名（两台都还没命名的机器）。
func NavChildRow(key, label, note string, selected bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if note == label {
		note = ""
	}
	b := ui.ButtonBase().Key(key).Label(label).Style(s.Width(s.Fill), s.MinWidth(0), s.Justify(s.Start), s.Padding(t.Space(1.75), t.Space(2), t.Space(1.75), navChildIndent(t)), s.Gap(t.Space(2)), s.Radius(t.Radius), s.Background(s.Transparent), s.TextColor(s.Palette.Text),
		s.Checked(s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))).Selected(selected)
	b.Children(func() {
		text := ui.Text(label).Style(s.SingleLine(true))
		if note != "" {
			text.Style(s.Grow(1)).Style(s.Shrink(1)).Style(s.MinWidth(0))
			ui.Text(note).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	})
	// 按下出声，OnClick 留给宿主的路由——理由同 navRow。
	b.OnPress(func(down bool) {
		if !down {
			sound.Play(sound.Select)
		}
	})
	return b
}

// NavMarkRow 给被路由选中的行加上侧栏同款底色。
//
// marked 由调用方算好传进来（库里没有路由状态）；本函数只做外观，不碰点击。
func NavMarkRow(el ui.Element, marked bool) {
	c := ui.Current()
	if marked {
		el.Style(s.Radius(ui.Untrack(c.Theme).Radius)).Style(s.Background(s.Palette.Text.Alpha(.1)))
	}
}

// NavMarkBox 是卡片版的选中态：卡片本身已有底色，只戴得上一圈描边。
func NavMarkBox(el ui.Element, marked bool) {
	if marked {
		el.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent))
	}
}

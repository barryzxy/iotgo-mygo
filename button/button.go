package button

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ButtonVariant is how a Button tints its surface.
type ButtonVariant uint8

const (
	// ButtonSolid fills with the accent; zero means the same.
	ButtonSolid ButtonVariant = iota + 1
	// ButtonGhost fades a surface in on hover.
	ButtonGhost
	// ButtonOutline rides its states on the border.
	ButtonOutline
	// ButtonSoft fills with a translucent accent.
	ButtonSoft
	// ButtonText keeps only animated text color.
	ButtonText
	// ButtonDestructive fills with the danger tone.
	ButtonDestructive
	// ButtonQuiet fills with the plain control surface.
	ButtonQuiet
)

// ButtonOptions tune a Button.
type ButtonOptions struct {
	// Variant picks the surface treatment.
	Variant ButtonVariant
	// Icon names a leading kebab glyph.
	Icon string
	// Busy spins, swallows clicks and eases its width.
	Busy any
	// Disabled greys the button out.
	Disabled any
	// Full stretches the button across its row.
	Full bool
	// Dense trims the padding for toolbars.
	Dense bool
	// Keys 是动作的键串（"mod+s"、"f1"）。裸单键贴在脸左上角，看见就能按；
	// 组合键只并进 tooltip，按住揭示键时浮到脸外。
	//
	// 本件只听鼠标，不轮询键盘：一个键只会被一处吃掉（ui.Shortcut 让焦点元素优先，
	// 控件各自 OnShortcut 则后注册的那处听不到），所以听键要么集中在
	// hotkey.Bindings.Dispatch，要么由宿主在窗口上注册 ui.Shortcut，不能两处各听一半。
	//
	// 可以给 string，也可以给 func() string：闭包在绑定里求值，键位表一改，
	// tooltip 与键帽自己就换，不必等宿主重建按钮。
	Keys any
	// Tip 是键串之外的补充说明，排在「动作名 (F1)」之后；没绑键时它就是全部。
	Tip string
}

// Button is the text button every variant delegates to.
//
// Usage:
//
//	button.Button("Save", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"}).
//		OnClick(func() { a.save() })
//	button.Button("Cancel", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
//
// The handler goes in OnClick on the returned element. Dense is the toolbar face;
// a host that trims padding by hand instead breaks the row's equal-height contract.
func Button(label string, o ButtonOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := textBase(label)
	if o.Variant == ButtonText {
		b.Style(s.Padding(t.Space(1), t.Space(1)))
	}
	if o.Dense {
		b.Style(s.Padding(t.Space(1), t.Space(2.5)))
	}
	if o.Full {
		b.Style(s.AlignSelf(s.Stretch)).Style(s.Width(s.Fill))
	}
	b.Style(s.Dynamic(func() s.Attr {
		if readBool(o.Busy) {
			return s.Of(ui.Animate(&ui.Transition{Size: true, Animation: ui.Snappy}))
		}
		return s.Of()
	}))
	b.Disabled(func() bool { return readBool(o.Disabled) || readBool(o.Busy) })
	// 键串在最外层收成一个闭包：tooltip 与键帽都从它取，传进来的是字面键串
	// （装配时读一次）还是函数（跟着键位表走）就不必各写一遍。
	keys := func() string { return readString(o.Keys) }
	_, literal := o.Keys.(string)
	// 一个裸键才十来 DIP，贴在角上不碍事；三五个组合键帽近一百 DIP，会把工具条
	// 的等高契约撑破，所以只说在 tooltip 里。Busy 时脸上归 spinner，角标让位。
	// 键串不分键形都要并进 tooltip。按钮在无障碍树里是一个叶子，脸上的键帽不会
	// 被单独读出来（MyGo 把 tooltip 落到 Description 上，读名字之后念）；少了这一句，
	// 靠读屏的人只听到一个「保存」，不知道这个键本来就能按。
	if literal {
		// 字面键串：装配时算一次就行，不给每个普通按钮都挂一条不会再跑的绑定。
		if tip := buttonTip(label, keys(), o.Tip); tip != "" {
			b.Tooltip(tip)
		}
	} else {
		b.Tooltip(func() string { return buttonTip(label, keys(), o.Tip) })
	}
	dangerHover := t.Danger.Mix(t.Text, 0.08)
	dangerPress := t.Danger.Mix(t.Text, 0.16)
	switch o.Variant {
	case ButtonGhost:
		b.Style(s.TextColor(s.Palette.Text)).Style(surface(
			s.Palette.Background.Alpha(0), s.Palette.SurfaceHover, s.Palette.SurfacePressed,
		))
	case ButtonOutline:
		b.Style(s.TextColor(s.Palette.Text)).Style(s.Background(s.Palette.Background)).Style(
			s.BorderWidth(1),
			borderInk(s.Palette.Border, s.Palette.Accent, s.Palette.AccentPressed),
		)
	case ButtonSoft:
		b.Style(s.TextColor(s.Palette.Accent)).Style(surface(
			// 三档同系且各自分明暗：只把静止那一档换成成对 token，深色里
			// 会剩下静止 .20 、悬停 .18 的倒挂。
			theme.AccentSoft(), theme.AccentSoftHover(), theme.AccentSoftPress(),
		))
	case ButtonText:
		b.Style(s.Background(s.Palette.Background.Alpha(0))).Style(ink(
			s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed,
		))
	case ButtonDestructive:
		b.Style(s.TextColor(s.Palette.AccentText)).Style(surface(s.Palette.Danger, dangerHover, dangerPress))
	case ButtonQuiet:
		b.Style(s.TextColor(s.Palette.Text)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	default:
		b.Style(s.TextColor(s.Palette.AccentText)).Style(surface(
			s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed,
		))
	}
	b.Children(func() {
		ui.Show(func() bool { return readBool(o.Busy) }, func() { spin() })
		ui.Show(func() bool { return !readBool(o.Busy) && o.Icon != "" }, func() {
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		})
		ui.Text(label).Style(s.SingleLine(true))
	})
	cue := sound.Tap
	if o.Variant == ButtonDestructive {
		cue = sound.Delete
	}
	kit.Click(b, cue, nil)
	// 裸键整颗落在脸的左上角，组合键只在按住揭示键时浮到脸下：两者都不占标签那一行。
	// 角标既然进了脸，墨色就得跟脸的前景走——实心那几档的底色深，主题的次要色
	// 沉在里面读不出；没底的那几档仍用次要色，它本来就在页面底色上。
	ui.Show(func() bool {
		return hotkey.Kind(keys()) == hotkey.ShapeBare && !readBool(o.Busy)
	}, func() {
		cap := func() { hotkey.Badge(b, keys(), hotkey.Options{Color: faceInk(t, o.Variant)}) }
		if literal {
			cap()
			return
		}
		// 键串可跟随：改了键，角上那一颗跟着换，不必重建按钮。
		ui.Dynamic(cap)
	})
	chordFloat(b, keys, literal, hotkey.Options{Variant: hotkey.Outlined})
	return b
}

// buttonTip is what a screen reader hears for a button: its name with the
// key it answers to, then the caller's note. No key and no note is no
// tooltip at all.
func buttonTip(label, keys, tip string) string {
	if keys == "" {
		return tip
	}
	if tip == "" {
		return hotkey.Tip(label, keys, hotkey.Auto)
	}
	return hotkey.Tip(label, keys, hotkey.Auto) + " · " + tip
}

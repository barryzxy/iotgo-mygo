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
	Busy bool
	// Disabled greys the button out.
	Disabled bool
	// Full stretches the button across its row.
	Full bool
	// Dense trims the padding for toolbars.
	Dense bool
	// Keys 是动作的键串（"mod+s"、"f1"）。裸单键贴在脸左上角，看见就能按；
	// 组合键只并进 tooltip，按住揭示键时浮到脸外。
	//
	// 本件只听鼠标，不轮询键盘：c.Shortcut 是消费式的，控件各自听同一个键时
	// 后画的永远拿不到。听键要么集中在 hotkey.Bindings.Dispatch，要么留给宿主
	// 的 OnWindowShortcut，不能两处各听一半。
	Keys string
}

// Button is the text button every variant delegates to.
//
// Usage:
//
//	save := button.Button(c, "Save", button.ButtonOptions{Variant: button.ButtonSolid, Icon: "save"})
//	if save.Clicked() {
//		a.save()
//	}
//	button.Button(c, "Cancel", button.ButtonOptions{Variant: button.ButtonOutline, Dense: true})
//
// The click is polled where the button is drawn, so the handler belongs in the
// same pass. Dense is the toolbar face; a host that trims padding by hand instead
// breaks the row's equal-height contract.
func Button(label string, o ButtonOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := textBase(label)
	if o.Variant == ButtonText {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Padding(t.Space(1), t.Space(1)))
	}
	if o.Dense {
		// TODO(mygo 1.0): .Padding is an attribute now: put s.Padding(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Padding(t.Space(1), t.Space(2.5)))
	}
	if o.Full {
		// TODO(mygo 1.0): .FillWidth is an attribute now: put s.FillWidth(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .AlignSelf is an attribute now: put s.AlignSelf(…) in the element's Style, given a signal or a function of the state
		b.Style(s.AlignSelf(s.Stretch)).Style(s.Width(s.Fill))
	}
	if o.Busy {
		spring := ui.Snappy
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		b.Transition(ui.ElementTransition{Size: true, Animation: &spring})
	}
	b.Disabled(o.Disabled || o.Busy)
	// 一个裸键才十来 DIP，贴在角上不碍事；三五个组合键帽近一百 DIP，会把工具条
	// 的等高契约撑破，所以只说在 tooltip 里。Busy 时脸上归 spinner，角标让位。
	onFace := hotkey.Kind(o.Keys) == hotkey.ShapeBare && !o.Busy
	// 键串不分键形都要并进 tooltip。按钮在无障碍树里是一个叶子，脸上的键帽不会
	// 被单独读出来（MyGo 把 tooltip 落到 Description 上，读名字之后念）；少了这一句，
	// 靠读屏的人只听到一个「保存」，不知道这个键本来就能按。
	if o.Keys != "" {
		b.Tooltip(hotkey.Tip(label, o.Keys, hotkey.Auto))
	}
	switch o.Variant {
	case ButtonGhost:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		b.Style(s.TextColor(s.Palette.Text)).Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return fill(b, s.Palette.Background.Alpha(0), s.Palette.SurfaceHover, s.Palette.SurfacePressed)
		}, ui.Snappy).Get))
	case ButtonOutline:
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(s.Palette.Text)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return fill(b, s.Palette.Border, s.Palette.Accent, s.Palette.AccentPressed) }, ui.Snappy).Get))
	case ButtonSoft:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(s.Palette.Accent)).Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return fill(b, s.Palette.Accent.Alpha(0.12), s.Palette.Accent.Alpha(0.18), s.Palette.Accent.Alpha(0.24))
		}, ui.Snappy).Get))
	case ButtonText:
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Style(s.Background(s.Palette.Background.Alpha(0))).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fill(b, s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed) }, ui.Snappy).Get))
	case ButtonDestructive:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(s.Palette.AccentText)).Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return fill(b, s.Palette.Danger, t.Danger.Mix(t.Text, 0.08), t.Danger.Mix(t.Text, 0.16))
		}, ui.Snappy).Get))
	case ButtonQuiet:
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(s.Palette.Text)).Style(s.Background(s.Palette.Surface)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	default:
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		b.Style(s.TextColor(s.Palette.AccentText)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return fill(b, s.Palette.Accent, s.Palette.AccentHover, s.Palette.AccentPressed) }, ui.Snappy).Get))
	}
	b.Children(func() {
		switch {
		case o.Busy:
			spin()
		case o.Icon != "":
			ui.Icon(icon.Must(o.Icon)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		}
		ui.Text(label).Style(s.SingleLine(true))
	})
	cue := sound.Tap
	if o.Variant == ButtonDestructive {
		cue = sound.Delete
	}
	kit.Clicked(b, cue)
	// 裸键整颗落在脸的左上角，组合键只在按住揭示键时浮到脸下：两者都不占标签那一行。
	// 角标既然进了脸，墨色就得跟脸的前景走——实心那几档的底色深，主题的次要色
	// 沉在里面读不出；没底的那几档仍用次要色，它本来就在页面底色上。
	if onFace {
		hotkey.Badge(b, o.Keys, hotkey.Options{Color: faceInk(t, o.Variant)})
	}
	hotkey.Float(b, o.Keys, hotkey.Options{Variant: hotkey.Outlined})
	return b
}

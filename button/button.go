package button

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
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
func Button(c *ui.Context, label string, o ButtonOptions) ui.Element {
	t := c.Theme()
	b := textBase(c, label)
	if o.Variant == ButtonText {
		b.Padding(t.Space(1), t.Space(1))
	}
	if o.Dense {
		b.Padding(t.Space(1), t.Space(2.5))
	}
	if o.Full {
		b.AlignSelf(ui.Stretch).FillWidth()
	}
	if o.Busy {
		spring := ui.Snappy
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
		b.TextColor(t.Text).Background(b.AnimateColor("bg", fill(b, t.Background.Alpha(0), t.SurfaceHover, t.SurfacePressed), ui.Snappy))
	case ButtonOutline:
		b.TextColor(t.Text).Background(t.Background).Border(1, b.AnimateColor("border", fill(b, t.Border, t.Accent, t.AccentPressed), ui.Snappy))
	case ButtonSoft:
		b.TextColor(t.Accent).Background(b.AnimateColor("bg", fill(b, t.Accent.Alpha(0.12), t.Accent.Alpha(0.18), t.Accent.Alpha(0.24)), ui.Snappy))
	case ButtonText:
		b.Background(t.Background.Alpha(0)).TextColor(b.AnimateColor("color", fill(b, t.Accent, t.AccentHover, t.AccentPressed), ui.Snappy))
	case ButtonDestructive:
		b.TextColor(t.AccentText).Background(b.AnimateColor("bg", fill(b, t.Danger, t.Danger.Mix(t.Text, 0.08), t.Danger.Mix(t.Text, 0.16)), ui.Snappy))
	case ButtonQuiet:
		b.TextColor(t.Text).Background(t.Surface).Border(1, t.Border)
	default:
		b.TextColor(t.AccentText).Background(b.AnimateColor("bg", fill(b, t.Accent, t.AccentHover, t.AccentPressed), ui.Snappy))
	}
	b.Children(func() {
		switch {
		case o.Busy:
			spin(c)
		case o.Icon != "":
			ui.Icon(c, icon.Must(o.Icon)).Size(theme.IconSizePx, theme.IconSizePx)
		}
		ui.Text(c, label).SingleLine()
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
		hotkey.Badge(c, b, o.Keys, hotkey.Options{Color: faceInk(t, o.Variant)})
	}
	hotkey.Float(c, b, o.Keys, hotkey.Options{Variant: hotkey.Outlined})
	return b
}

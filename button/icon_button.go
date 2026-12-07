package button

import (
	"github.com/barryzxy/iotgo-mygo/hotkey"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IconButtonOptions tune an IconButton.
type IconButtonOptions struct {
	// Flat drops the border and fades in on hover.
	Flat bool
	// Dense shrinks the square hit target for a crowded row.
	Dense bool
	// Size sets the square's edge in DIP.
	Size float32
	// Active keeps the accent tint while chosen.
	Active bool
	// Keys 是动作的键串（"mod+s"、"f1"）。方格的脸归图标，键帽无论什么键形都不
	// 挤进去：一律并进 tooltip，组合键另外在按住揭示键时浮到脸外。
	Keys string
}

// IconButton is a square icon button with a required label.
func IconButton(label, iconName string, o IconButtonOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("button: IconButton needs a label")
	}
	t := c.Theme()
	// Thirty-two DIP is the square a toolbar's one or two actions want; a row of
	// twenty at that width outgrows the window and the last buttons cannot be
	// reached at all, so Dense takes the same face at a smaller edge, its glyph
	// that fits it rather than turning the row into a strip of boxes.
	slot, glyph := t.Space(8), t.Space(4)
	if o.Dense {
		slot, glyph = t.Space(5), t.Space(3.5)
	}
	if o.Size > 0 {
		slot = o.Size
	}
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(slot), s.Height(slot)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Checked(o.Active))
	// 无障碍名与 tooltip 都读 Tip：没录键时它就是原来的 label，录了键则带上
	// 「(Ctrl+S)」。本仓不再自己拼括号，拼法与 Bindings 清单共用一套。
	b.Tooltip(hotkey.Tip(label, o.Keys, hotkey.Auto))
	idle, hover, press, ink := s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text
	if o.Flat {
		idle, ink = s.Palette.Surface.Alpha(0), s.Palette.TextMuted
	}
	if o.Active {
		idle, ink = s.Palette.Accent.Alpha(0.12), s.Palette.Accent
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return fill(b, idle, hover, press) }, ui.Snappy).Get)).Style(s.TextColor(ink))
	if !o.Flat {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		b.Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	}
	b.Children(func() { ui.Icon(icon.Must(iconName)).Style(s.Width(glyph), s.Height(glyph)) })
	kit.Clicked(b, sound.Tap)
	// 组合键的提醒只在按住揭示键时出现，且不占布局：方格脸装不下键帽，但用户
	// 按住 Alt 时总得看得见它。裸键不浮，tooltip 已经说了。
	hotkey.Float(b, o.Keys, hotkey.Options{Variant: hotkey.Outlined})
	return b
}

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

// IconButtonOptions tune an IconButton.
type IconButtonOptions struct {
	// Flat drops the border and fades in on hover.
	Flat bool
	// Dense shrinks the square hit target for a crowded row.
	Dense bool
	// Size sets the square's edge in DIP.
	Size float32
	// Active keeps the accent tint while chosen.
	Active any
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
	t := ui.Untrack(c.Theme)
	slot, glyph := t.Space(8), t.Space(4)
	if o.Dense {
		slot, glyph = t.Space(5), t.Space(3.5)
	}
	if o.Size > 0 {
		slot = o.Size
	}
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(slot), s.Height(slot)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Checked(func() bool { return readBool(o.Active) }))
	b.Tooltip(hotkey.Tip(label, o.Keys, hotkey.Auto))
	b.Style(s.Dynamic(func() s.Attr {
		active := readBool(o.Active)
		idle, hover, press, ink := s.Palette.Surface, s.Palette.SurfaceHover, s.Palette.SurfacePressed, s.Palette.Text
		if o.Flat {
			idle, ink = s.Palette.Surface.Alpha(0), s.Palette.TextMuted
		}
		if active {
			// 淡底走 theme.AccentSoft：写死一个份额，深色主题里的亮态会比浅色弱一截。
			idle, ink = theme.AccentSoft(), s.Palette.Accent
		}
		out := s.Of(surface(idle, hover, press), s.TextColor(ink))
		if !o.Flat {
			out = s.Of(out, s.BorderWidth(1), s.BorderColor(s.Palette.Border))
		}
		return out
	}))
	b.Children(func() { ui.Icon(icon.Must(iconName)).Style(s.Width(glyph), s.Height(glyph)) })
	kit.Click(b, sound.Tap, nil)
	// 方格按钮的键串是装配时给的常量，走字面分支：浮层画一次就够。
	chordFloat(b, func() string { return o.Keys }, true, hotkey.Options{Variant: hotkey.Outlined})
	return b
}

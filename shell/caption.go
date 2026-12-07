package shell

import (
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// captionWidth is the room the three Windows caption buttons keep.
func captionWidth() float32 {
	c := ui.Current()
	square := max(32, c.Theme().Rem(2))
	return 3*square + 2*4
}

// CaptionRoom is the band at the header's end the shell keeps for its own
// minimize, maximize and close, the window's right inset included. Content that
// puts controls in that corner stops short of it; off Windows the native title
// bar holds them and the room is nothing.
func CaptionRoom() float32 {
	c := ui.Current()
	if runtime.GOOS != "windows" {
		return 0
	}
	return max(8, c.TitleBar().Right) + captionWidth()
}

// captionButtons draws minimize, maximize and close over the header's end.
// Close, not Destroy, so the application still gets to cancel a quit.
func (f *Frame) captionButtons(height, inset float32) {
	c := ui.Current()
	t := c.Theme()
	glyph := t.Rem(0.875)
	ui.Row().Key("caption").Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Height(height), s.Align(s.Center), s.Gap(4), s.Padding(6, max(8, inset), 6, 0)).Children(func() {
		// TODO(mygo 1.0): .Padding(t.Rem(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		down := f.captionButton("Minimize", "minus", glyph).Style(s.Padding(t.Rem(0.25), 0, 0, 0))
		kit.Click(down, sound.Tap, func() {
			if f.host != nil {
				f.host.Minimize()
			}
		})
		name, label := "square", "Maximize"
		if f.host != nil && f.host.IsMaximized() {
			name, label = "copy", "Restore"
		}
		// The one button serves two states, so it sounds like a flip and not a tap.
		toggle := f.captionButton(label, name, glyph).MaximizeButton()
		kit.Click(toggle, sound.Toggle, func() {
			if f.host != nil {
				f.host.ToggleMaximize()
			}
		})
		quit := f.captionButton("Close", "x", glyph)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
		if quit.Hovered() || quit.Pressed() {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			quit.Style(s.TextColor(s.RGB(255, 255, 255)))
		}
		quit.Draw(func(p *ui.Painter, r ui.Rect) {
			// TODO(mygo 1.0): IsDisabled is gone: a drawing reads p.Disabled(), true while the element or one it is inside is disabled
			// TODO(mygo 1.0): Pressed() is gone: style the press with s.Pressed(…), or use .OnPointer
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case quit.IsDisabled():
			case quit.Pressed():
				p.Fill(r, s.RGB(196, 43, 28), t.Radius)
			case quit.Hovered():
				p.Fill(r, s.RGB(232, 17, 35), t.Radius)
			}
		})
		kit.Click(quit, sound.Close, func() {
			if f.host != nil {
				f.host.Close()
			}
		})
	})
}

// captionButton is one quiet square holding a small glyph.
func (f *Frame) captionButton(label, name string, glyph float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	square := max(32, t.Rem(2))
	b := kit.Press(ui.ButtonBase().Label(label).Tooltip(label).Style(s.Width(square), s.Height(square)).
		Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)))
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get)).Style(s.TextColor(s.Palette.TextMuted))
	b.Children(func() { ui.Icon(icon.Must(name)).Style(s.Width(glyph), s.Height(glyph)) })
	return b
}

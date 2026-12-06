package shell

import (
	"runtime"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

// captionWidth is the room the three Windows caption buttons keep.
func captionWidth(c *ui.Context) float32 {
	square := max(32, c.Theme().Rem(2))
	return 3*square + 2*4
}

// CaptionRoom is the band at the header's end the shell keeps for its own
// minimize, maximize and close, the window's right inset included. Content that
// puts controls in that corner stops short of it; off Windows the native title
// bar holds them and the room is nothing.
func CaptionRoom(c *ui.Context) float32 {
	if runtime.GOOS != "windows" {
		return 0
	}
	return max(8, c.TitleBar().Right) + captionWidth(c)
}

// captionButtons draws minimize, maximize and close over the header's end.
// Close, not Destroy, so the application still gets to cancel a quit.
func (f *Frame) captionButtons(c *ui.Context, height, inset float32) {
	t := c.Theme()
	glyph := t.Rem(0.875)
	ui.Row(c.Key("caption")).Absolute().Top(0).Right(0).Height(height).AlignItems(ui.Center).
		Gap(4).Padding(6, max(8, inset), 6, 0).Children(func() {
		down := f.captionButton(c, "Minimize", "minus", glyph).Padding(t.Rem(0.25), 0, 0, 0)
		if kit.Clicked(down, sound.Tap) && f.host != nil {
			f.host.Minimize()
		}
		name, label := "square", "Maximize"
		if f.host != nil && f.host.IsMaximized() {
			name, label = "copy", "Restore"
		}
		// The one button serves two states, so it sounds like a flip and not a tap.
		toggle := f.captionButton(c, label, name, glyph).MaximizeButton()
		if kit.Clicked(toggle, sound.Toggle) && f.host != nil {
			f.host.ToggleMaximize()
		}
		quit := f.captionButton(c, "Close", "x", glyph)
		if quit.Hovered() || quit.Pressed() {
			quit.TextColor(ui.RGB(255, 255, 255))
		}
		quit.Draw(func(p *ui.Painter, r ui.Rect) {
			switch {
			case quit.IsDisabled():
			case quit.Pressed():
				p.Fill(r, ui.RGB(196, 43, 28), t.Radius)
			case quit.Hovered():
				p.Fill(r, ui.RGB(232, 17, 35), t.Radius)
			}
		})
		if kit.Clicked(quit, sound.Close) && f.host != nil {
			f.host.Close()
		}
	})
}

// captionButton is one quiet square holding a small glyph.
func (f *Frame) captionButton(c *ui.Context, label, name string, glyph float32) ui.Element {
	t := c.Theme()
	square := max(32, t.Rem(2))
	b := kit.Press(ui.ButtonBase(c).Label(label).Tooltip(label).Size(square, square).
		Center().Radius(t.Radius))
	b.Background(b.AnimateColor("bg", t.SurfaceHover.Alpha(unit(b.Hovered())), ui.Snappy)).TextColor(t.TextMuted)
	b.Children(func() { ui.Icon(c, icon.Must(name)).Size(glyph, glyph) })
	return b
}

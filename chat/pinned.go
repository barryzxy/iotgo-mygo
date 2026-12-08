package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PinnedOptions tune a Pinned bar.
type PinnedOptions struct {
	// Label names the bar for assistive technology.
	Label string
}

// Pinned is a pinned message bar; a click jumps.
func Pinned(sender, text string, o PinnedOptions) ui.Element {
	c := ui.Current()
	if sender == "" || text == "" {
		panic(fmt.Sprintf("chat: Pinned %q needs a sender and text", sender))
	}
	def(&o.Label, "Pinned message")
	t := ui.Untrack(c.Theme)
	root := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)))
	rootHot := kit.
		Hover(root)

	root.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Surface.Mix(t.SurfaceHover, unit(rootHot.Get())) }, ui.Snappy).Get))
	kit.Arrive(root, s.Transform{Y: -t.Space(2)}, 0)
	root.Children(func() {
		ui.Icon(icon.Must("pin")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
		ui.Column().Style(s.Grow(1)).Children(func() {
			ui.Text(sender).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.Accent), s.SingleLine(true))
			ui.Text(text).Style(s.SingleLine(true), s.FontSize(t.Rem(0.9)))
		})
	})
	kit.Click(root, sound.Tap, func() {
		kit.Log("Pinned", "jumped")
	})
	return root
}

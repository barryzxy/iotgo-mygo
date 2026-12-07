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

// JumpToLatestOptions word the count, "%d" taking it.
type JumpToLatestOptions struct {
	One, Many string
}

// JumpToLatest is a pill with a count after scrolling up.
func JumpToLatest(count int, o JumpToLatestOptions) ui.Element {
	c := ui.Current()
	if count < 0 {
		panic("chat: JumpToLatest needs a count from zero")
	}
	def(&o.One, "%d new message")
	def(&o.Many, "%d new messages")
	if count == 0 {
		return ui.Box()
	}
	word := o.Many
	if count == 1 {
		word = o.One
	}
	label := fmt.Sprintf(word, count)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	root.Children(func() {
		ui.Icon(icon.Must("arrow-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
	})
	kit.Click(root, sound.Tap, func() {
		root.SetChanged()
		kit.Log("JumpToLatest", "jumped", "count", count)
	})
	return root
}

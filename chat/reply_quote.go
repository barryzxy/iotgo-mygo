package chat

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReplyQuoteOptions tune a ReplyQuote.
type ReplyQuoteOptions struct {
	// Label names the quote for assistive technology.
	Label string
}

// ReplyQuote quotes a message; a click jumps to it.
func ReplyQuote(sender, text string, o ReplyQuoteOptions) ui.Element {
	c := ui.Current()
	if sender == "" || text == "" {
		panic(fmt.Sprintf("chat: ReplyQuote %q needs a sender and text", sender))
	}
	def(&o.Label, "Quoted message")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)))
	root.Background(root.AnimateColor("bg", s.Palette.Text.Alpha(0.05+0.05*unit(root.Hovered())), ui.Snappy))
	root.Children(func() {
		// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(t.Space(0.75)), s.NoShrink(true), s.Height(s.Fill), s.Radius(999), s.Background(s.Palette.Accent))
		ui.Column().Style(s.Grow(1)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sender).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.Accent), s.SingleLine(true))
			kit.Muted(text).SingleLine().FontSize(t.Rem(0.9))
		})
	})
	if kit.Clicked(root, sound.Tap) {
		kit.Log("ReplyQuote", "jumped")
	}
	return root
}

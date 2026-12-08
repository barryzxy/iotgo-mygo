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
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999), s.Background(s.Palette.
		Accent), s.TextColor(s.Palette.
		AccentText)))
	kit.Arrive(root, s.Transform{Scale: 0.8}, 0)
	root.Children(func() {
		ui.Icon(icon.Must("arrow-down")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		kit.Numeric(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true))
	})
	kit.Click(root, sound.Tap, func() {
		root.SetChanged()
		kit.Log("JumpToLatest", "jumped", "count", count)
	})
	return root
}

package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ContactMessageOptions name the add button.
type ContactMessageOptions struct {
	Add, Added string
}

// ContactMessage is a contact card in a bubble with add.
func ContactMessage(name string, image *ui.Bitmap, added *bool, o ContactMessageOptions) ui.Element {
	c := ui.Current()
	if name == "" || added == nil {
		panic(fmt.Sprintf("chat: ContactMessage %q needs a name and added", name))
	}
	def(&o.Add, "Add")
	def(&o.Added, "Added")
	t := c.Theme()
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var btn ui.Element
	root.Children(func() {
		display.Avatar(name, image)
		ui.Text(name).Style(s.FontWeight(s.Bold), s.Grow(1))
		label, glyph := o.Add, "user-plus"
		if *added {
			label, glyph = o.Added, "check"
		}
		btn = kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(*added))
		bg, fg := s.Palette.Accent.Alpha(0.12*unit(btn.Hovered())), s.Palette.Accent
		if *added {
			bg = s.Palette.Accent
			fg = s.Palette.AccentText
		}
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			ui.Text(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		})
	})
	btn.OnClick(func() {
		*added = !*added
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("ContactMessage", "added", *added)
	})
	return root
}

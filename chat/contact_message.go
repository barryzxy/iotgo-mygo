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
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var btn ui.Element
	root.Children(func() {
		display.Avatar(name, image)
		ui.Text(name).Style(s.FontWeight(s.Bold), s.Grow(1))
		label, glyph := o.Add, "user-plus"
		if *added {
			label, glyph = o.Added, "check"
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		btn = kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(*added))
		bg, fg := s.Palette.Accent.Alpha(0.12*unit(btn.Hovered())), s.Palette.Accent
		if *added {
			bg = s.Palette.Accent
			fg = s.Palette.AccentText
		}
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Children(func() {
			ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

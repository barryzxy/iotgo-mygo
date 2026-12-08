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
	t := ui.Untrack(c.Theme)
	ad := host(added)
	root := shell(false).Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	var btn ui.Element
	root.Children(func() {
		display.Avatar(name, image)
		ui.Text(name).Style(s.FontWeight(s.Bold), s.Grow(1))
		// 名字和字形都跟着 added 走：按钮上绑定，别只在建件时读一次。
		label := func() string {
			if ad.Get() {
				return o.Added
			}
			return o.Add
		}
		btn = kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(func() bool { return ad.Get() }))
		bHot := wireHover(btn)
		btn.Style(s.Background(func() s.Color {
			if ad.Get() {
				return s.Palette.Accent
			}
			return s.Palette.Accent.Alpha(0.12 * unit(bHot.Get()))
		})).Style(s.TextColor(func() s.Color {
			if ad.Get() {
				return s.Palette.AccentText
			}
			return s.Palette.Accent
		})).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Accent)).Children(func() {
			ui.Icon(func() *ui.SVG {
				if ad.Get() {
					return icon.Must("check")
				}
				return icon.Must("user-plus")
			}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			ui.Text(label).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.SingleLine(true)).ContentTransition(ui.ContentTransition{})
		})
	})
	btn.OnClick(func() {
		ad.Set(!ad.Peek())
		sound.Play(sound.Pop)
		kit.Log("ContactMessage", "added", ad.Peek())
	})
	return root
}

package chat

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MessageMenuOptions name the four actions.
type MessageMenuOptions struct {
	Reply, Copy, Edit, Delete string
}

// MessageMenu shows reply, copy, edit and delete over hovered content.
func MessageMenu(label string, chosen *int, o MessageMenuOptions, content func()) ui.Element {
	c := ui.Current()
	if label == "" || chosen == nil || content == nil {
		panic(fmt.Sprintf("chat: MessageMenu %q needs a label, a choice and content", label))
	}
	def(&o.Reply, "Reply")
	def(&o.Copy, "Copy")
	def(&o.Edit, "Edit")
	def(&o.Delete, "Delete")
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(5), 0, 0, 0), s.MinWidth(t.Space(31))).Role(ui.RoleGroup).Label(label)
	rootHot := kit.Hover(root)
	names := [4]string{o.Reply, o.Copy, o.Edit, o.Delete}
	glyphs := [4]string{"reply", "copy", "pencil", "trash-2"}
	root.Children(func() {
		content()
		// 悬停才浮出工具栏：进出走 Enter/Exit，位置和淡入都由 Transition 补。
		ui.Show(rootHot.Get, func() {
			ui.Row().Key("menu").Style(s.Position(s.Absolute), s.Top(0), s.InsetEnd(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.
				Background), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).
				Style(ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 140 * time.Millisecond}}), s.Enter(s.Y(4), s.Opacity(0)), s.Exit(s.Y(4), s.Opacity(0))).
				FocusGroup(ui.Horizontal).Role(ui.RoleToolbar).Children(func() {
				for i, name := range names {
					b := round(name, glyphs[i]).Style(s.Width(t.Space(7)), s.Height(t.Space(7)), s.Radius(t.Radius)).Key(i)
					if i == 3 {
						b.Style(s.TextColor(s.Palette.Danger))
					}
					b.OnClick(func() {
						*chosen = i
						sound.Play(sound.Tap)
						kit.Log("MessageMenu", "chosen", "index", i)
					})
				}
			})
		})
	})
	return root
}

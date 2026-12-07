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
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .MinWidth(t.Space(31)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.AlignSelf(s.Start), s.Padding(t.Space(5), 0, 0, 0), s.MinWidth(t.Space(31))).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	shown := root.Hovered()
	names := [4]string{o.Reply, o.Copy, o.Edit, o.Delete}
	glyphs := [4]string{"reply", "copy", "pencil", "trash-2"}
	root.Children(func() {
		content()
		if !shown {
			return
		}
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
		menu := ui.Row().Key("menu").Style(s.Position(s.Absolute), s.Top(0), s.InsetEnd(0), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.5)), s.Radius(t.Radius), s.Background(s.Palette.
			Background), s.BorderWidth(1), s.BorderColor(s.Palette.
			Border), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: kit.Shade(0.12)})).FocusGroup(ui.Horizontal).
			Role(ui.RoleToolbar).Transition(ui.ElementTransition{Duration: 140 * time.Millisecond, Enter: &ui.Motion{Y: 4}, Exit: &ui.Motion{Y: 4}})
		menu.Children(func() {
			for i, name := range names {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				b := round(name, glyphs[i]).Size(t.Space(7), t.Space(7)).Style(s.Radius(t.Radius))
				if i == 3 {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					b.TextColor(s.Palette.Danger)
				}
				// TODO(mygo 1.0): this handler changes *chosen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*chosen = i
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("MessageMenu", "chosen", "index", i)
				})
			}
		})
	})
	return root
}

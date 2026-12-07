package chat

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HandoffOptions word the event, "%s" taking the name.
type HandoffOptions struct {
	Joined string
}

// Handoff is an "agent joined" event with an avatar.
func Handoff(name string, image *ui.Bitmap, at time.Time, o HandoffOptions) ui.Element {
	c := ui.Current()
	if name == "" || at.IsZero() {
		panic(fmt.Sprintf("chat: Handoff %q needs a name and a time", name))
	}
	def(&o.Joined, "%s joined the chat")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleStatus)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	return root.Children(func() {
		display.Avatar(name, image)
		ui.Column().Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sprintf(o.Joined, name)).Style(s.FontSize(t.Rem(0.9)))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(when(at)).Style(s.FontSize(t.Rem(0.75)))
		})
	})
}

package display

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Persona is an avatar, name and role fading in.
func Persona(name, role string, image *ui.Bitmap) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
		avatarCircle(name, image, t.Space(8))
		ui.Column().Style(s.Gap(t.Space(0.5))).Children(func() {
			ui.Text(name).Style(s.FontWeight(s.Bold))
			kit.Muted(role).Style(s.FontSize(t.Rem(0.85)))
		})
	})
	return kit.Arrive(root, s.Transform{}, 0)
}

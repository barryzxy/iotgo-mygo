package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GroupData is one social group; Icon and Faces are optional.
type GroupData struct {
	ID, Name, Privacy, Icon string
	Private                 bool
	Members                 int
	Faces                   []string
}

// GroupCardOptions format the grouped member count.
type GroupCardOptions struct{ Members string }

// GroupCard shows group members and privacy.
func GroupCard(group GroupData, o GroupCardOptions) ui.Element {
	c := ui.Current()
	if group.ID == "" || group.Name == "" || group.Privacy == "" || group.Members < 0 {
		panic(fmt.Sprintf("social: GroupCard %q needs id, privacy and members", group.Name))
	}
	def(&o.Members, "%s members")
	def(&group.Icon, "users-round")
	t := ui.Untrack(c.Theme)
	lock, ink := "globe", s.Palette.Success
	if group.Private {
		lock, ink = "lock", s.Palette.Warning
	}
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3)))
	hovered := ui.NewSignal(false)
	root.OnHover(hovered.Set)
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, unit(hovered.Get()))
	}, ui.Snappy).Get))
	root.Children(func() {
		ui.Box().Style(s.Width(t.Space(12)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*1.5), s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.
			Accent)).Children(func() { glyph(group.Icon, 22) })
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			ui.Text(group.Name).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.25), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Children(func() {
					glyph(lock, 12)
					ui.Text(group.Privacy).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("users", 12)
					kit.Numeric(fmt.Sprintf(o.Members, number(group.Members))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
				})
			})
		})
		if len(group.Faces) > 0 {
			display.AvatarGroup(group.Faces, display.AvatarGroupOptions{}).Style(s.AlignSelf(s.Center))
		}
	})
	return root
}

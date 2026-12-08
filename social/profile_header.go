package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ProfileHeaderOptions are the follow labels.
type ProfileHeaderOptions struct{ Follow, Following string }

// ProfileHeader shows a profile and follows; cue Toggle.
func ProfileHeader(user User, following *bool, o ProfileHeaderOptions) ui.Element {
	c := ui.Current()
	validUser("ProfileHeader", user)
	if following == nil {
		panic("social: ProfileHeader " + user.Name + " needs state")
	}
	def(&o.Follow, "Follow")
	def(&o.Following, "Following")
	t := ui.Untrack(c.Theme)
	// Made once: the pill's word, icon, fill and label all follow it, and it writes
	// *following back so the caller keeps its own bool.
	on := ptrBool(following)
	root := card()
	root.Children(func() {
		cover := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Overflow(s.Clip))
		cover.Children(func() {
			if user.Cover != nil {
				ui.Image(func() ui.ImageSource { return user.Cover }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		if user.Cover == nil {
			cover.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
					{Color: s.Palette.Accent.Alpha(0.35), At: 0}, {Color: s.Palette.Success.Alpha(0.25), At: 1}}}, 0)
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(0, t.Space(4), t.Space(4), t.Space(4))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.End)).Children(func() {
				face := ui.Box().Style(s.NoShrink(true), s.Margin(-t.Space(9), 0, 0, 0), s.Radius(999), s.Background(s.Palette.Background), s.Padding(t.Space(1)))
				face.Children(func() { avatar(user, t.Space(18)) })
				ui.Box().Style(s.Grow(1))
				// No name to word the label with, so the pill's own word is the label.
				b := follow("", "", o.Follow, o.Following, "user-plus", on)
				b.OnClick(func() {
					on.Set(!on.Get())
					sound.Play(sound.Toggle)
					kit.Log("ProfileHeader", "following", on.Get())
				})
			})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.25))).Children(func() {
				ui.Text(user.Name).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Width(s.Fill))
				kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.8)))
			})
			if user.Bio != "" {
				ui.Text(user.Bio).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
			}
		}).Key("profile")
	})
	return root
}

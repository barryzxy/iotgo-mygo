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
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		cover := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(24)), s.Overflow(s.Clip))
		cover.Children(func() {
			if user.Cover != nil {
				ui.Image(user.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		if user.Cover == nil {
			cover.Draw(func(p *ui.Painter, r ui.Rect) {
				p.FillGradient(r, ui.LinearGradient{Angle: 135, Stops: []ui.GradientStop{
					{Color: s.Palette.Accent.Alpha(0.35), At: 0}, {Color: s.Palette.Success.Alpha(0.25), At: 1}}}, 0)
			})
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("profile")
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(0, t.Space(4), t.Space(4), t.Space(4))).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.End)).Children(func() {
				// TODO(mygo 1.0): .Margin(-t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				face := ui.Box().Style(s.NoShrink(true), s.Margin(-t.Space(9), 0, 0, 0), s.Radius(999), s.Background(s.Palette.Background), s.Padding(t.Space(1)))
				face.Children(func() { avatar(user, t.Space(18)) })
				ui.Box().Style(s.Grow(1))
				text := o.Follow
				if *following {
					text = o.Following
				}
				b := follow(text, text, "user-plus", *following)
				// TODO(mygo 1.0): this handler changes *following, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*following = !*following
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("ProfileHeader", "following", *following)
				})
			})
			// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.25))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.15)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(user.Name).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Width(s.Fill))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(user.Handle).Style(s.FontSize(t.Rem(0.8)))
			})
			if user.Bio != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(user.Bio).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
			}
		})
	})
	return root
}

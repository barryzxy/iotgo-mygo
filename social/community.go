package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommunityData is one community; Icon, Cover, Faces are optional.
type CommunityData struct {
	ID, Name, Description, Icon string
	Members                     int
	Cover                       ui.ImageSource
	Faces                       []string
}

// CommunityOptions word the join pill; Members formats the grouped count.
type CommunityOptions struct{ Join, Joined, Members string }

// Community joins a community card; cue Toggle.
func Community(community CommunityData, joined *bool, o CommunityOptions) ui.Element {
	c := ui.Current()
	if community.ID == "" || community.Name == "" || community.Description == "" || community.Members < 0 || joined == nil {
		panic(fmt.Sprintf("social: Community %q needs id, description, members and state", community.Name))
	}
	def(&o.Join, "Join")
	def(&o.Joined, "Joined")
	def(&o.Members, "%s members")
	def(&community.Icon, "users")
	t := c.Theme()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		band := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(16)), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.18)))
		band.Children(func() {
			if community.Cover != nil {
				ui.Image(community.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(0, t.Space(3.5), t.Space(3.5), t.Space(3.5))).Children(func() {
			// TODO(mygo 1.0): .Margin(-t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Border(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Shadow(s.Palette.Text.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Shadow(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := ui.Box().Size(t.Space(12), t.Space(12)).Style(s.Margin(-t.Space(6), 0, 0, 0), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius*1.5), s.Background(s.Palette.
				Background), s.BorderWidth(t.Space(0.75)), s.BorderColor(s.Palette.
				Background), s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.
				Text.Alpha(0.12)}))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(tile, s.Transform{Scale: 0.6}, 0).Children(func() {
				// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent)).Children(func() {
					glyph(community.Icon, 22)
				})
			})
			// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(community.Name).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(community.Description).Style(s.FontSize(t.Rem(0.82)), s.Wrap(true), s.Width(s.Fill))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1), 0, 0, 0)).Children(func() {
				if len(community.Faces) > 0 {
					display.AvatarGroup(community.Faces, display.AvatarGroupOptions{})
				}
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(fmt.Sprintf(o.Members, number(community.Members))).Style(s.FontSize(t.Rem(0.78)), s.TextColor(s.Palette.TextMuted), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
				text := o.Join
				if *joined {
					text = o.Joined
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key("join")
				b := follow(text, text, "plus", *joined)
				// TODO(mygo 1.0): this handler changes *joined, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					*joined = !*joined
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("Community", "joined", *joined)
				})
			})
		})
	})
	return root
}

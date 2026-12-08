package marketing

import (
	"fmt"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WaitlistOptions word the signup; Count is how many wait already.
type WaitlistOptions struct {
	Title, Text, Label, Join, Waiting, Place, Joined string
	Count                                            int
	Recent                                           []string
}

// Waitlist joins an email, showing its place; cue Success.
func Waitlist(email *string, place *int, o WaitlistOptions) (root, join ui.Element) {
	c := ui.Current()
	def(&o.Title, "Join the waitlist")
	if email == nil || place == nil || o.Count < 0 || o.Count >= 1e12 || *place < 0 || *place > o.Count+1 {
		panic(fmt.Sprintf("marketing: Waitlist %q needs state, a count of 0 to 1e12 and a place of 0 to count+1", o.Title))
	}
	unique("Waitlist", o.Recent)
	def(&o.Label, "Email address")
	def(&o.Join, "Join")
	def(&o.Waiting, "%s people waiting")
	def(&o.Place, "#%s")
	def(&o.Joined, "You're in line")
	t := c.Theme()
	// The host's field and place are mirrored in signals: the view is
	// assembled once, and joining remakes only what a place changes.
	mail, spot := ptrString(email), ptrInt(place)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		tile("hourglass", s.Palette.Accent, t.Space(11))
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		if o.Text != "" {
			kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.MaxWidth(t.Space(100)), s.TextAlign(s.Center), s.Wrap(true))
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(spot.Get, func(p int) {
				if p > 0 {
					box := ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(6)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
						Success.Alpha(0.1)))
					kit.Arrive(box, s.Transform{Scale: 0.9}, 0).Children(func() {
						ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Children(func() {
							glyph("party-popper", 16)
							ui.Text(o.Joined).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
						})
						kit.Numeric(fmt.Sprintf(o.Place, number(p))).Style(s.FontSize(t.Rem(2)), s.FontWeight(s.Bold), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
					return
				}
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					in := emailField(o.Label, mail)
					in.OnChange(func() {
						kit.Log("Waitlist", "edited", "runes", utf8.RuneCountInString(mail.Peek()))
					})
					join = action(o.Join, "arrow-right", true, t.Space(60)).Disabled(func() bool { return !validEmail(mail.Get()) }).Key("join")
					joinIt := func() {
						if !validEmail(mail.Get()) {
							return
						}
						spot.Set(o.Count + 1)
						sound.Play(sound.Success)
						kit.Log("Waitlist", "joined", "place", spot.Peek())
					}
					join.OnClick(joinIt)
					in.OnSubmit(joinIt)
				})
			})
		})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if len(o.Recent) > 0 {
				display.AvatarGroup(o.Recent, display.AvatarGroupOptions{})
			}
			ui.Dynamic(func() {
				waiting := o.Count
				if spot.Get() > 0 {
					waiting++
				}
				kit.Muted(fmt.Sprintf(o.Waiting, number(waiting))).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true)).
					ContentTransition(ui.ContentTransition{Numeric: true})
			})
		})
	})
	return root, join
}

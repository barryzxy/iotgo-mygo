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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleGroup)
	root.Children(func() {
		tile("hourglass", s.Palette.Accent, t.Space(11))
		// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.Width(s.Fill), s.TextAlign(s.Center))
		if o.Text != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(100)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.84)), s.Width(s.Fill), s.MaxWidth(t.Space(100)), s.TextAlign(s.Center), s.Wrap(true))
		}
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(*place > 0)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *place > 0 {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(s.Palette.Success.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				box := ui.Column().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(6)), s.Radius(t.Radius*1.5), s.Background(s.Palette.
					Success.Alpha(0.1)))
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(box, s.Transform{Scale: 0.9}, 0).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.TextColor(s.Palette.Success)).Children(func() {
						glyph("party-popper", 16)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(o.Joined).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Place, number(*place))).Style(s.FontSize(t.Rem(2)), s.FontWeight(s.Bold), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
				return
			}
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				in := emailField(o.Label, email)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					root.SetChanged()
					kit.Log("Waitlist", "edited", "runes", utf8.RuneCountInString(*email))
				}
				ok := validEmail(*email)
				c.Key("join")
				join = action(o.Join, "arrow-right", true, t.Space(60)).Disabled(!ok)
				// TODO(mygo 1.0): Submitted() is gone: run the code in .OnSubmit(func() { … })
				if (join.Clicked() || in.Submitted()) && ok {
					*place = o.Count + 1
					root.SetChanged()
					sound.Play(sound.Success)
					kit.Log("Waitlist", "joined", "place", *place)
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			if len(o.Recent) > 0 {
				display.AvatarGroup(o.Recent, display.AvatarGroupOptions{})
			}
			waiting := o.Count
			if *place > 0 {
				waiting++
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Waiting, number(waiting))).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true)).
				ContentTransition(ui.ContentTransition{Numeric: true})
		})
	})
	return root, join
}

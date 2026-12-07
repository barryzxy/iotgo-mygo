package account

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Profile is one editable account profile.
type Profile struct {
	Name, Handle, Bio string
}

// ProfileSettingsOptions word the form; Count takes used and limit.
type ProfileSettingsOptions struct {
	Title, Name, Handle, Bio, Save, Saved, Count string
	Limit                                        int
}

// ProfileSettings saves name, handle, and bio; cue Success.
func ProfileSettings(profile *Profile, o ProfileSettingsOptions) (root, save ui.Element) {
	c := ui.Current()
	if profile == nil || o.Limit < 0 {
		panic("account: ProfileSettings needs a profile and a bio limit of at least 0")
	}
	def(&o.Title, "Profile")
	def(&o.Name, "Name")
	def(&o.Handle, "Handle")
	def(&o.Bio, "Bio")
	def(&o.Save, "Save")
	def(&o.Saved, "Profile saved")
	def(&o.Count, "%d/%d")
	if o.Limit == 0 {
		o.Limit = 160
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	saved := ui.Local(root, "saved", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			face := strings.TrimSpace(profile.Name)
			def(&face, "?")
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			display.Avatar(face, nil).Style(s.Width(t.Space(14)), s.Height(t.Space(14))).Style(s.FontSize(t.Rem(1.1)), s.NoShrink(true))
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.05)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1.05)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(profile.Handle).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			})
		})
		used := utf8.RuneCountInString(profile.Bio)
		var bio ui.Element
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			name := field(o.Name, "user", &profile.Name, false)
			handle := field(o.Handle, "at-sign", &profile.Handle, false)
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				frame := ui.Column().Style(s.RowStart(2), s.ColumnStart(1), s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				frame.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(frame.FocusWithin())) }, ui.Snappy).Get))
				frame.Children(func() {
					// TODO(mygo 1.0): ui.TextAreaBase takes a signal in 1.0, not a pointer: keep profile.Bio in a *ui.Signal and pass it
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					bio = ui.TextAreaBase(&profile.Bio).Placeholder(o.Bio).Lines(3, 6).Label(o.Bio).Style(s.FontSize(t.Rem(0.88)), s.Width(s.Fill))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					count := kit.Numeric(fmt.Sprintf(o.Count, used, o.Limit)).Style(s.FontSize(t.Rem(0.72)), s.AlignSelf(s.End), s.NoShrink(true))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					count.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(used > o.Limit)) }, ui.Snappy).Get))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Bio).Style(s.RowStart(1), s.ColumnStart(1), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted))
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if name.Changed() || handle.Changed() || bio.Changed() {
				*saved = false
				root.SetChanged()
			}
		})
		valid := strings.TrimSpace(profile.Name) != "" && strings.TrimSpace(profile.Handle) != "" && used <= o.Limit
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				if *saved {
					note("circle-check", o.Saved, s.Palette.Success).Key("saved")
				}
			})
			save = primary(o.Save, "check").Disabled(!valid)
		})
		save.OnClick(func() {
			if valid {
				*saved = true
				save.SetChanged()
				root.SetChanged()
				sound.Play(sound.Success)
				kit.Log("ProfileSettings", "saved", "bioRunes", used)
			}
		})
	})
	return root, save
}

package desktop

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockScreenOptions dress the screen; Clock and Date are layouts.
type LockScreenOptions struct {
	Photo                                *ui.Bitmap
	Clock, Date, Password, Unlock, Wrong string
	Welcome                              string
}

// LockScreen unlocks when check passes; cue Success.
func LockScreen(user string, password *string, check func(string) bool, unlocked *bool, o LockScreenOptions) ui.Element {
	c := ui.Current()
	def(&o.Clock, "15:04")
	def(&o.Date, "Monday, January 2")
	def(&o.Password, "Password")
	def(&o.Unlock, "Unlock")
	def(&o.Wrong, "Wrong password. Try again.")
	def(&o.Welcome, "Welcome back")
	if strings.TrimSpace(user) == "" || password == nil || check == nil || unlocked == nil {
		panic(fmt.Sprintf("desktop: LockScreen %q needs a password, a check and an unlocked flag", user))
	}
	t := c.Theme()
	now := minute()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(t.Accent.Mix(t.Background, 0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), t.Space(5)), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.Background(t.Accent.Mix(t.Background, 0.82))).Role(ui.RoleGroup).Label(user)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	wrong := ui.Local(root, "wrong", func() bool { return false })
	shook := ui.Local(root, "shook", func() time.Time { return time.Time{} })
	kick := c.Now().Sub(*shook) < 60*time.Millisecond
	if kick {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(60*time.Millisecond - c.Now().Sub(*shook))
	}
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(3.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(now.Format(o.Clock)).Style(s.FontSize(t.Rem(3.2)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .TextColor(s.Palette.Text.Alpha(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(80)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(now.Format(o.Date)).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.Text.Alpha(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		// TODO(mygo 1.0): .Height(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Height(t.Space(6)))
		avatar(user, o.Photo, 16)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(user).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if *unlocked {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("open")
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)), s.Transform{Scale: 0.9}, 0).Children(func() {
				glyph("unlock", 16).Style(s.TextColor(s.Palette.Success))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Welcome).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			})
			return
		}
		var in, enter ui.Element
		submit := func() {
			if check(*password) {
				*unlocked, *wrong = true, false
				sound.Play(sound.Success)
				kit.Log("LockScreen", "unlocked")
			} else {
				*wrong, *shook = true, c.Now()
				sound.Play(sound.Error)
				kit.Log("LockScreen", "refused", "runes", utf8.RuneCountInString(*password))
			}
			*password = ""
			root.SetChanged()
		}
		c.Key("field")
		// TODO(mygo 1.0): .Width(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Background.Alpha(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		field := ui.Row().Style(s.Width(t.Space(64)), s.MaxWidth(t.Space(64)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(999), s.Background(s.Palette.
			Background.Alpha(0.85)))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		field.Border(1, field.AnimateColor("ring", t.Border.Mix(t.Accent, unit(field.FocusWithin())).Mix(t.Danger, unit(*wrong)), ui.Snappy))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		field.Translate(field.AnimateTo("shake", t.Space(3)*unit(kick), ui.Bouncy), 0).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			in = ui.TextInputBase(password).Placeholder(o.Password).Password(true).Label(o.Password).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			if in.Changed() {
				*wrong = false
				root.SetChanged()
				kit.Log("LockScreen", "typed", "runes", utf8.RuneCountInString(*password))
			}
			enter = kit.Press(ui.ButtonBase().Label(o.Unlock).Size(t.Space(7), t.Space(7)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(*password == ""))
			enter.Background(enter.AnimateColor("bg", t.Accent.Mix(t.Text, 0.12*unit(enter.Hovered())), ui.Snappy))
			enter.Children(func() { glyph("arrow-right", 14).Style(s.TextColor(s.Palette.AccentText)) })
		})
		if (enter.Clicked() || in.Submitted()) && *password != "" {
			submit()
		}
		c.Key("note")
		// TODO(mygo 1.0): .FontSize(t.Rem(0.76)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Opacity(root.AnimateTo("wrong", unit(*wrong), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .MaxWidth(t.Space(64)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Wrong).Style(s.FontSize(t.Rem(0.76)), s.TextColor(s.Palette.Danger), s.Opacity(root.AnimateTo("wrong", unit(*wrong), ui.Snappy)), s.MaxWidth(t.Space(64)), s.TextAlign(s.Center))
	})
}

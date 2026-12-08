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
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), t.Space(5)), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.Background(t.Accent.Mix(t.Background, 0.82))).Role(ui.RoleGroup).Label(user)
	kit.Arrive(root, s.Transform{}, 0)
	wrong := ui.NewSignal(false)
	shook := ui.NewSignal(time.Time{})
	kick := c.Now().Sub(*shook) < 60*time.Millisecond
	if kick {
		c.After(60*time.Millisecond - c.Now().Sub(*shook))
	}
	return root.Children(func() {
		kit.Numeric(now.Format(o.Clock)).Style(s.FontSize(t.Rem(3.2)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		ui.Text(now.Format(o.Date)).Style(s.FontSize(t.Rem(0.9)), s.TextColor(s.Palette.Text.Alpha(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		ui.Box().Style(s.Height(t.Space(6)))
		avatar(user, o.Photo, 16)
		ui.Text(user).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
		if *unlocked {
			kit.Arrive(ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)), s.Transform{Scale: 0.9}, 0).Children(func() {
				glyph("unlock", 16).Style(s.TextColor(s.Palette.Success))
				ui.Text(o.Welcome).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			}).Key("open")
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
		field := ui.Row().Style(s.Width(t.Space(64)), s.MaxWidth(t.Space(64)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(999), s.Background(s.Palette.
			Background.Alpha(0.85))).Key("field")
		field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(field.FocusWithin())).Mix(t.Danger, unit(*wrong)) }, ui.Snappy).Get))
		field.Style(s.Translate(ui.AnimateTo(func() float32 { return t.Space(3) * unit(kick) }, ui.Bouncy).Get(), 0)).Children(func() {
			in = ui.TextInputBase(password).Placeholder(o.Password).Password(true).Label(o.Password).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
			in.OnChange(func() {
				*wrong = false
				root.SetChanged()
				kit.Log("LockScreen", "typed", "runes", utf8.RuneCountInString(*password))
			})
			enter = kit.Press(ui.ButtonBase().Label(o.Unlock).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(*password == ""))
			enter.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.Text, 0.12*unit(enter.Hovered())) }, ui.Snappy).Get))
			enter.Children(func() { glyph("arrow-right", 14).Style(s.TextColor(s.Palette.AccentText)) })
		})
		if (enter.Clicked() || in.Submitted()) && *password != "" {
			submit()
		}
		ui.Text(o.Wrong).Style(s.FontSize(t.Rem(0.76)), s.TextColor(s.Palette.Danger), s.Opacity(ui.AnimateTo(func() float32 { return unit(*wrong) }, ui.Snappy).Get), s.MaxWidth(t.Space(64)), s.TextAlign(s.Center)).Key("note")
	})
}

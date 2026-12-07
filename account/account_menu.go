package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MenuItem is one account menu entry.
type MenuItem struct {
	ID, Label, Icon string
}

// AccountMenuOptions word the menu; SignOut sets chosen to "signout".
type AccountMenuOptions struct{ Label, SignOut string }

// AccountMenu is an avatar menu with sign out; cue Open.
func AccountMenu(name, email string, items []MenuItem, chosen *string, o AccountMenuOptions) ui.Element {
	c := ui.Current()
	if name == "" || email == "" || chosen == nil {
		panic(fmt.Sprintf("account: AccountMenu %q needs a name, email and choice", name))
	}
	ids := make([]string, len(items))
	for i, it := range items {
		if it.Label == "" || it.Icon == "" || it.ID == "signout" {
			panic(fmt.Sprintf("account: AccountMenu item %q needs a label and icon, and signout is reserved", it.ID))
		}
		ids[i] = it.ID
	}
	if len(items) > 0 {
		unique("AccountMenu", ids)
	}
	def(&o.Label, "Account menu")
	def(&o.SignOut, "Sign out")
	t := c.Theme()
	root := ui.Row().Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.NewSignal(false)
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Padding(t.Space(0.75)), s.Radius(999)).Expanded(open))
		triggerHot := wireHover(trigger)
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, max(unit(triggerHot.Get()), unit(open.Get()))) }, ui.Snappy).Get))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		trigger.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(open.Get())) }, ui.Snappy).Get))
		trigger.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1.5), 0, 0)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				display.Avatar(name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				chev := glyph("chevron-down", 14).Style(s.TextColor(s.Palette.TextMuted))
				chev.Style(s.Rotate(ui.AnimateTo(func() float32 { return 180 * unit(open.Get()) }, ui.Snappy).Get))
			})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		trigger.OnClick(func() {
			open.Set(!open.Get())
			if open.Get() {
				sound.Play(sound.Open)
				kit.Log("AccountMenu", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.Width(t.Space(64))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(1, 0))
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				display.Avatar(name, nil).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.FontSize(t.Rem(0.8)), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(email).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			menuItem := func(label, mark string, ink s.Color, pick func()) ui.Element {
				item := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
					Role(ui.RoleMenuItem))
				itemHot := wireHover(item)
				item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(0).Mix(ink.Alpha(0.1), unit(itemHot.Get())) }, ui.Snappy).Get))
				item.Style(s.TextColor(ink)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						glyph(mark, 16)
						ui.Text(label).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
				})
				item.OnClick(func() {
					pick()
					open.Set(false)
					root.SetChanged()
				})
				return item
			}
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(48)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, it := range items {
					id := it.ID
					menuItem(it.Label, it.Icon, s.Palette.Text, func() {
						*chosen = id
						sound.Play(sound.Tap)
						kit.Log("AccountMenu", "chose", "index", i)
					}).Key(id)
				}
			})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			menuItem(o.SignOut, "log-out", s.Palette.Danger, func() {
				*chosen = "signout"
				sound.Play(sound.Close)
				kit.Log("AccountMenu", "signedOut")
			})
		})
	})
	return root
}

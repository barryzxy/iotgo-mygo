package marketing

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Consent is a cookie choice; it counts once Decided.
type Consent struct{ Decided, Analytics, Marketing bool }

// CookieBannerOptions word the banner; Open takes the settings state.
type CookieBannerOptions struct {
	Open                                        *bool
	Text, Accept, Settings, Save, Saved, Change string
	Necessary, Analytics, Marketing, Always     string
}

// CookieBanner asks for cookie consent; cue Tap.
func CookieBanner(consent *Consent, o CookieBannerOptions) ui.Element {
	c := ui.Current()
	def(&o.Text, "We use cookies to keep you signed in and, with your consent, to measure and improve the site.")
	def(&o.Accept, "Accept all")
	def(&o.Settings, "Settings")
	def(&o.Save, "Save choices")
	def(&o.Saved, "Cookie choices saved")
	def(&o.Change, "Change")
	def(&o.Necessary, "Necessary")
	def(&o.Analytics, "Analytics")
	def(&o.Marketing, "Marketing")
	def(&o.Always, "Always on")
	if consent == nil {
		panic("marketing: CookieBanner needs a consent")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	open := o.Open
	if open == nil {
		// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
		open = ui.Local(root, "open", func() bool { return false })
	}
	decide := func(a, m bool, how string) {
		consent.Analytics, consent.Marketing, consent.Decided = a, m, true
		*open = false
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("CookieBanner", how, "analytics", a, "marketing", m)
	}
	root.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if consent.Decided {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("saved")
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				glyph("shield-check", 18).Style(s.TextColor(s.Palette.Success))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Saved).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				c.Key("change")
				change := action(o.Change, "", false, t.Space(40))
				// TODO(mygo 1.0): this handler changes consent.Decided, *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				change.OnClick(func() {
					consent.Decided, *open = false, true
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("CookieBanner", "reopened")
				})
			})
			return
		}
		c.Key("ask")
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
			tile("cookie", s.Palette.Accent, t.Space(10))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
		})
		c.Key("settings")
		layout.Collapse(*open, func() {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0)).Children(func() {
				for i, name := range [3]string{o.Necessary, o.Analytics, o.Marketing} {
					on := i == 0 || [2]bool{consent.Analytics, consent.Marketing}[i-1]
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					b := ui.ButtonBase().Label(name).Checked(on).Disabled(i == 0).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())), ui.Snappy))
					b.Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						if i == 0 {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(o.Always).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
						}
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						track(on, b.Hovered())
					})
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if b.Clicked() && i > 0 {
						flag := &consent.Analytics
						if i == 2 {
							flag = &consent.Marketing
						}
						*flag = !*flag
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("CookieBanner", "toggled", "index", i, "on", *flag)
					}
				}
			})
		})
		c.Key("actions")
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			if *open {
				c.Key("save")
				action(o.Save, "", false, t.Space(60)).OnClick(func() {
					decide(consent.Analytics, consent.Marketing, "saved")
				})
			} else {
				c.Key("open")
				action(o.Settings, "settings-2", false, t.Space(60)).OnClick(func() {
					*open = true
					root.SetChanged()
					sound.Play(sound.Tap)
					kit.Log("CookieBanner", "settings")
				})
			}
			c.Key("accept")
			action(o.Accept, "", true, t.Space(60)).OnClick(func() {
				decide(true, true, "accepted")
			})
		})
	})
	return root
}

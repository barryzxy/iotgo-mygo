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
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// Each consent flag and the settings state are mirrored in signals: a
	// choice moves what the banner drew instead of asking for a new view.
	open := o.Open
	own := false
	if open == nil {
		open = &own
	}
	shown, decided := ptrBool(open), ptrBool(&consent.Decided)
	analytics, marketing := ptrBool(&consent.Analytics), ptrBool(&consent.Marketing)
	decide := func(a, m bool, how string) {
		analytics.Set(a)
		marketing.Set(m)
		decided.Set(true)
		shown.Set(false)
		sound.Play(sound.Tap)
		kit.Log("CookieBanner", how, "analytics", a, "marketing", m)
	}
	root.Children(func() {
		ui.Show(decided.Get, func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Key("saved")
			kit.Arrive(row, s.Transform{Y: t.Space(1.5)}, 0).Children(func() {
				glyph("shield-check", 18).Style(s.TextColor(s.Palette.Success))
				ui.Text(o.Saved).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0))
				change := action(o.Change, "", false, t.Space(40)).Key("change")
				change.OnClick(func() {
					decided.Set(false)
					shown.Set(true)
					sound.Play(sound.Tap)
					kit.Log("CookieBanner", "reopened")
				})
			})
		}, func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
				tile("cookie", s.Palette.Accent, t.Space(10))
				kit.Muted(o.Text).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0), s.Wrap(true))
			}).Key("ask")
			layout.Collapse(shown.Get, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(1), 0)).Children(func() {
					for i, name := range [3]string{o.Necessary, o.Analytics, o.Marketing} {
						on := func() bool {
							switch i {
							case 0:
								return true
							case 1:
								return analytics.Get()
							}
							return marketing.Get()
						}
						b := ui.ButtonBase().Label(name).Checked(on).Disabled(i == 0).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius))
						bHot := kit.Hover(
							b)

						b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Background.Mix(t.SurfaceHover, unit(bHot.Get()))
						}, ui.Snappy).Get))
						b.Children(func() {
							ui.Text(name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if i == 0 {
								kit.Muted(o.Always).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
							}
							track(on, bHot.Get)
						})
						b.OnClick(func() {
							if i == 0 {
								return
							}
							flag := analytics
							if i == 2 {
								flag = marketing
							}
							flag.Set(!flag.Peek())
							sound.Play(sound.Toggle)
							kit.Log("CookieBanner", "toggled", "index", i, "on", flag.Peek())
						})
					}
				})
			}).Key("settings")
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
				ui.Show(shown.Get, func() {
					action(o.Save, "", false, t.Space(60)).OnClick(func() {
						decide(analytics.Peek(), marketing.Peek(), "saved")
					}).Key("save")
				}, func() {
					action(o.Settings, "settings-2", false, t.Space(60)).OnClick(func() {
						shown.Set(true)
						sound.Play(sound.Tap)
						kit.Log("CookieBanner", "settings")
					}).Key("open")
				})
				action(o.Accept, "", true, t.Space(60)).OnClick(func() {
					decide(true, true, "accepted")
				}).Key("accept")
			}).Key("actions")
		})
	})
	return root
}

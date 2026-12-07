package account

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Org is one organization; Logo is optional.
type Org struct {
	ID, Name, Plan string
	Logo           ui.ImageSource
}

// OrgSwitcherOptions word the switcher.
type OrgSwitcherOptions struct{ Label, Title string }

// OrgSwitcher switches organizations; cue Open, Select.
func OrgSwitcher(orgs []Org, current *string, o OrgSwitcherOptions) ui.Element {
	c := ui.Current()
	if len(orgs) == 0 || current == nil {
		panic("account: OrgSwitcher needs organizations and a current one")
	}
	ids := make([]string, len(orgs))
	at := -1
	for i, org := range orgs {
		if org.Name == "" || org.Plan == "" {
			panic(fmt.Sprintf("account: OrgSwitcher %q needs a name and plan", org.ID))
		}
		ids[i] = org.ID
		if org.ID == *current {
			at = i
		}
	}
	unique("OrgSwitcher", ids)
	if at < 0 {
		panic(fmt.Sprintf("account: OrgSwitcher current %q is not an organization", *current))
	}
	def(&o.Label, "Switch organization")
	def(&o.Title, "Organizations")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill)).Role(ui.RoleGroup)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	open := ui.Local(root, "open", func() bool { return false })
	root.Children(func() {
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		trigger := kit.Press(ui.ButtonBase().Label(o.Label).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Expanded(*open))
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		trigger.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, max(unit(trigger.Hovered()), unit(*open))) }, ui.Snappy).Get))
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		trigger.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(*open)) }, ui.Snappy).Get))
		trigger.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				kit.Arrive(logo(orgs[at], t.Space(9)), s.Transform{Scale: 0.7}, 0).Key(orgs[at].ID)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(orgs[at].Name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(orgs[at].Plan).Style(s.FontSize(t.Rem(0.75)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				})
				glyph("chevrons-up-down", 16).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		// TODO(mygo 1.0): this handler changes *open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		trigger.OnClick(func() {
			*open = !*open
			if *open {
				sound.Play(sound.Open)
				kit.Log("OrgSwitcher", "opened")
			}
		})
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Style(s.Margin(t.Space(1), 0, 0, 0)).Style(s.MinWidth(t.Space(64))).Style(s.Padding(t.Space(1))).Style(s.Gap(t.Space(0.5))).Style(s.Radius(t.Radius)).Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 8, Blur: 24, Spread: 0, Color: kit.Shade(0.16)})).Style(s.Origin(0.5, 0))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Title).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.Padding(t.Space(1), t.Space(2)))
			// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, org := range orgs {
					c.Key(org.ID)
					on := org.ID == *current
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := kit.Press(ui.ButtonBase().Label(org.Name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					item.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(item.Hovered())) }, ui.Snappy).Get))
					item.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							logo(org, t.Space(7))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(org.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							// TODO(mygo 1.0): .Opacity(unit(on)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph("check", 14).Style(s.TextColor(s.Palette.Accent), s.Opacity(unit(on)))
						})
					})
					// TODO(mygo 1.0): this handler changes *current, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					item.OnClick(func() {
						*open = false
						if !on {
							*current = org.ID
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("OrgSwitcher", "switched", "index", i)
						}
					})
				}
			})
		})
	})
	return root
}

// logo is an organization image or its initials.
func logo(org Org, size float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	box := ui.Box().Style(s.Width(size), s.Height(size)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
	return box.Children(func() {
		if org.Logo != nil {
			ui.Image(org.Logo).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		letters := ""
		for _, w := range strings.Fields(org.Name) {
			if r := []rune(w)[0]; unicode.IsLetter(r) && len([]rune(letters)) < 2 {
				letters += strings.ToUpper(string(r))
			}
		}
		if letters == "" {
			glyph("building-2", size*0.5)
			return
		}
		ui.Text(letters).Style(s.FontSize(size*0.38), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}

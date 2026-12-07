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
		trigger.Background(trigger.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, max(unit(trigger.Hovered()), unit(*open))), ui.Snappy))
		trigger.Border(1, trigger.AnimateColor("line", t.Border.Mix(t.Accent, unit(*open)), ui.Snappy))
		trigger.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(orgs[at].ID)
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(logo(orgs[at], t.Space(9)), s.Transform{Scale: 0.7}, 0)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(orgs[at].Name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					kit.Muted(orgs[at].Plan).FontSize(t.Rem(0.75)).FillWidth().MinWidth(0).SingleLine()
				})
				glyph("chevrons-up-down", 16).Style(s.TextColor(s.Palette.TextMuted))
			})
		})
		if trigger.Clicked() {
			*open = !*open
			if *open {
				sound.Play(sound.Open)
				kit.Log("OrgSwitcher", "opened")
			}
		}
		ui.PopoverBase(trigger, open, func(panel ui.Element) {
			panel.Margin(t.Space(1), 0, 0, 0).MinWidth(t.Space(64)).Padding(t.Space(1)).Gap(t.Space(0.5)).Radius(t.Radius).
				Background(s.Palette.Background).Border(1, s.Palette.Border).Shadow(0, 8, 24, 0, kit.Shade(0.16)).TransformOrigin(0.5, 0)
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(panel, s.Transform{Scale: 0.95}, 0)
			kit.Muted(o.Title).FontSize(t.Rem(0.72)).Bold().Padding(t.Space(1), t.Space(2))
			// TODO(mygo 1.0): .MaxHeight(t.Space(72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.ScrollView().Style(s.Width(s.Fill), s.MaxHeight(t.Space(72)), s.Gap(t.Space(0.5))).Role(ui.RoleMenu).Children(func() {
				for i, org := range orgs {
					c.Key(org.ID)
					on := org.ID == *current
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := kit.Press(ui.ButtonBase().Label(org.Name).Style(s.Width(s.Fill), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).
						Role(ui.RoleMenuItem).Checked(on))
					item.Background(item.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(item.Hovered())), ui.Snappy))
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
					if item.Clicked() {
						*open = false
						if !on {
							*current = org.ID
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("OrgSwitcher", "switched", "index", i)
						}
					}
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
	box := ui.Box().Size(size, size).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Accent.Alpha(0.14)), s.TextColor(s.Palette.Accent))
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

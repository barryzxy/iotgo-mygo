package marketing

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Partner is one tile; Text shows in the top tier.
type Partner struct{ Name, Icon, Text string }

// PartnerTier is a named group of partners, top tier first.
type PartnerTier struct {
	Name     string
	Partners []Partner
}

// PartnersOptions word the section.
type PartnersOptions struct{ Title, Text string }

// Partners shows partner tiers, the top one larger.
func Partners(tiers []PartnerTier, o PartnersOptions) ui.Element {
	c := ui.Current()
	if len(tiers) == 0 {
		panic(fmt.Sprintf("marketing: Partners %q needs tiers", o.Title))
	}
	names, all := make([]string, len(tiers)), []string{}
	for i, tier := range tiers {
		if len(tier.Partners) == 0 {
			panic(fmt.Sprintf("marketing: Partners tier %q needs partners", tier.Name))
		}
		for _, p := range tier.Partners {
			if strings.TrimSpace(p.Icon) == "" {
				panic(fmt.Sprintf("marketing: Partners partner %q needs an icon", p.Name))
			}
			all = append(all, p.Name)
		}
		names[i] = tier.Name
	}
	unique("Partners", names)
	unique("Partners", all)
	t := c.Theme()
	inks := []s.Color{s.Palette.Warning, s.Palette.TextMuted, s.Palette.Accent}
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(5))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		for r, tier := range tiers {
			top, ink := r == 0, inks[min(r, len(inks)-1)]
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(strconv.Quote(tier.Name))
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph("medal", 16).Style(s.TextColor(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.88)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(tier.Name).Style(s.FontSize(t.Rem(0.88)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					kit.Chip(strconv.Itoa(len(tier.Partners)), ink)
				})
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				grid := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2.5)))
				grid.Children(func() {
					for i, p := range tier.Partners {
						basis, side := t.Space(30), t.Space(8)
						if top {
							basis, side = t.Space(48), t.Space(11)
						}
						c.Key(strconv.Quote(p.Name))
						// TODO(mygo 1.0): .Basis(basis) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						box := ui.Row().Style(s.Grow(1), s.Basis(basis), s.MinWidth(0), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(3)), s.Radius(t.Radius*1.5), s.BorderWidth(1), s.BorderColor(s.Palette.
							Border), s.Background(s.Palette.
							Background))
						if top {
							// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
							box.Border(1, ink.Alpha(0.4)).Background(t.Background.Mix(ink, 0.05))
						}
						kit.Stagger(grid, box, i).Children(func() {
							tile(p.Icon, ink, side)
							// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(p.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill))
								if top && p.Text != "" {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(p.Text).Style(s.FontSize(t.Rem(0.74)), s.Width(s.Fill), s.Wrap(true))
								}
							})
						})
					}
				})
			})
		}
	})
	return root
}

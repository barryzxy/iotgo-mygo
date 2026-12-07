package marketing

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Link is a labeled URL.
type Link struct{ Label, URL string }

// FooterColumn is a titled group of links.
type FooterColumn struct {
	Title string
	Links []Link
}

// Social is an icon link to a profile.
type Social struct{ Label, Icon, URL string }

// SiteFooterOptions word the footer; Opened takes each opened URL.
type SiteFooterOptions struct {
	Tagline, Legal string
	Socials        []Social
	Opened         *string
}

// SiteFooter shows links, socials and legal text; cue Tap.
func SiteFooter(brand string, columns []FooterColumn, o SiteFooterOptions) ui.Element {
	c := ui.Current()
	if strings.TrimSpace(brand) == "" || len(columns) == 0 {
		panic(fmt.Sprintf("marketing: SiteFooter %q needs a brand and link columns", brand))
	}
	titles := make([]string, len(columns))
	for i, col := range columns {
		labels := make([]string, len(col.Links))
		for j, l := range col.Links {
			if l.URL == "" {
				panic(fmt.Sprintf("marketing: SiteFooter link %q needs a URL", l.Label))
			}
			labels[j] = l.Label
		}
		unique("SiteFooter", labels)
		titles[i] = col.Title
	}
	unique("SiteFooter", titles)
	names := make([]string, len(o.Socials))
	for i, s := range o.Socials {
		if s.Icon == "" || s.URL == "" {
			panic(fmt.Sprintf("marketing: SiteFooter social %q needs an icon and a URL", s.Label))
		}
		names[i] = s.Label
	}
	unique("SiteFooter", names)
	t := c.Theme()
	var root ui.Element
	open := func(url string, args ...any) {
		c.OpenURL(url)
		if o.Opened != nil {
			*o.Opened = url
		}
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("SiteFooter", "opened", args...)
	}
	// TODO(mygo 1.0): .Gap(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(5)), style.Padding(t.Space(6), t.Space(5)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).
		Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		top := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(6)))
		top.Children(func() {
			// TODO(mygo 1.0): .Basis(t.Space(50)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Grow(2), style.Basis(t.Space(50)), style.MinWidth(0), style.Gap(t.Space(2))).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					tile("sparkles", style.Palette.Accent, t.Space(8))
					// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(brand).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(60)), style.SingleLine(true))
				})
				if o.Tagline != "" {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Tagline).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
				}
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(style.Wrap(true), style.Gap(t.Space(1.5)), style.Padding(t.Space(1), 0, 0, 0)).Children(func() {
					for i, s := range o.Socials {
						// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
						c.Key(strconv.Quote(s.Label))
						arrow(s.Label, s.Icon).OnClick(func() {
							open(s.URL, "social", i)
						})
					}
				})
			})
			for i, col := range columns {
				c.Key(strconv.Quote(col.Title))
				// TODO(mygo 1.0): .Basis(t.Space(28)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				group := ui.Column().Style(style.Grow(1), style.Basis(t.Space(28)), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Start))
				kit.Stagger(top, group, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(col.Title).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.Padding(0, 0, t.Space(1), 0), style.SingleLine(true))
					for j, l := range col.Links {
						c.Key(strconv.Quote(l.Label))
						// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						b := ui.ButtonBase().Label(l.Label).Style(style.Align(style.Start), style.Padding(t.Space(0.5), 0))
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
						// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
						b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, unit(b.Hovered())), ui.Snappy))
						b.Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(l.Label).Style(style.FontSize(t.Rem(0.8)), style.MinWidth(0), style.SingleLine(true))
						})
						b.OnClick(func() {
							open(l.URL, "column", i, "link", j)
						})
					}
				})
			}
		})
		if o.Legal != "" {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Legal).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.Padding(t.Space(4), 0, 0, 0), style.BorderColor(style.Palette.Border), style.Wrap(true), style.BorderWidth(1, 0, 0, 0))
		}
	})
	return root
}

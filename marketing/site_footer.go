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
	// Opened is reported to the host, never read back: no rebuild is due.
	open := func(url string, args ...any) {
		c.OpenURL(url)
		if o.Opened != nil {
			*o.Opened = url
		}
		sound.Play(sound.Tap)
		kit.Log("SiteFooter", "opened", args...)
	}
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(5)), style.Padding(t.Space(6), t.Space(5)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).
		Role(ui.RoleGroup)
	root.Children(func() {
		top := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(6)))
		top.Children(func() {
			ui.Column().Style(style.Grow(2), style.Basis(t.Space(50)), style.MinWidth(0), style.Gap(t.Space(2))).Children(func() {
				ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
					tile("sparkles", style.Palette.Accent, t.Space(8))
					ui.Text(brand).Style(style.FontSize(t.Rem(1)), style.FontWeight(style.Bold), style.NoShrink(true), style.MaxWidth(t.Space(60)), style.SingleLine(true))
				})
				if o.Tagline != "" {
					kit.Muted(o.Tagline).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
				}
				ui.Row().Style(style.Wrap(true), style.Gap(t.Space(1.5)), style.Padding(t.Space(1), 0, 0, 0)).Children(func() {
					for i, s := range o.Socials {
						arrow(s.Label, s.Icon).OnClick(func() {
							open(s.URL, "social", i)
						}).Key(strconv.Quote(s.Label))
					}
				})
			})
			for i, col := range columns {
				group := ui.Column().Style(style.Grow(1), style.Basis(t.Space(28)), style.MinWidth(0), style.Gap(t.Space(1)), style.Align(style.Start)).Key(strconv.Quote(col.Title))
				kit.Stagger(top, group, i).Children(func() {
					ui.Text(col.Title).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold), style.Width(style.Fill), style.MinWidth(0), style.Padding(0, 0, t.Space(1), 0), style.SingleLine(true))
					for j, l := range col.Links {
						b := ui.ButtonBase().Label(l.Label).Style(style.Align(style.Start), style.Padding(t.Space(0.5), 0)).Key(strconv.Quote(l.Label))
						bHot := kit.Hover(
							b)

						b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
							return t.TextMuted.Mix(t.Accent, unit(bHot.Get()))
						}, ui.Snappy).Get))
						b.Children(func() {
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
			kit.Muted(o.Legal).Style(style.FontSize(t.Rem(0.72)), style.Width(style.Fill), style.Padding(t.Space(4), 0, 0, 0), style.BorderColor(style.Palette.Border), style.Wrap(true), style.BorderWidth(1, 0, 0, 0))
		}
	})
	return root
}

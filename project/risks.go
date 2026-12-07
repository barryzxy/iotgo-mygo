package project

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Risk rates likelihood and impact from 1 to 5.
type Risk struct {
	Title              string
	Likelihood, Impact int
}

// RisksOptions word the card, axes and severity tags.
type RisksOptions struct{ Title, Likelihood, Impact, Low, Medium, High string }

// Risks shows a likelihood by impact grid.
func Risks(risks []Risk, o RisksOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Risks")
	def(&o.Likelihood, "Likelihood")
	def(&o.Impact, "Impact")
	def(&o.Low, "Low")
	def(&o.Medium, "Medium")
	def(&o.High, "High")
	if len(risks) == 0 {
		panic(fmt.Sprintf("project: Risks %q needs risks", o.Title))
	}
	titles := make([]string, len(risks))
	for i, risk := range risks {
		if risk.Likelihood < 1 || risk.Likelihood > 5 || risk.Impact < 1 || risk.Impact > 5 {
			panic(fmt.Sprintf("project: Risks %q has %q off the 5 by 5 grid", o.Title, risk.Title))
		}
		titles[i] = risk.Title
	}
	unique("Risks", titles)
	t := c.Theme()
	level := func(score int) (string, s.Color) {
		switch {
		case score >= 12:
			return o.High, s.Palette.Danger
		case score >= 5:
			return o.Medium, s.Palette.Warning
		}
		return o.Low, s.Palette.Success
	}
	root := card()
	root.Children(func() {
		kit.CardHead("shield-alert", o.Title, func() { kit.Chip(fmt.Sprint(len(risks)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.75)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(o.Impact).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold))
			for impact := 5; impact >= 1; impact-- {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(impact)
				// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.75))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprint(impact)).Style(s.FontSize(t.Rem(0.65)), s.Width(t.Space(4)), s.NoShrink(true), s.AlignSelf(s.Center))
					for likelihood := 1; likelihood <= 5; likelihood++ {
						c.Key(likelihood)
						_, ink := level(likelihood * impact)
						// TODO(mygo 1.0): .Height(t.Space(12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(ink.Alpha(0.06 + 0.012*float32(likelihood*impact))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						cell := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(t.Space(12)), s.Gap(t.Space(0.5)), s.Padding(t.Space(0.75)), s.Radius(t.Space(1)), s.Background(ink.Alpha(0.06+0.012*float32(likelihood*impact))))
						cell.Children(func() {
							var here []Risk
							for _, risk := range risks {
								if risk.Likelihood == likelihood && risk.Impact == impact {
									here = append(here, risk)
								}
							}
							for _, risk := range here[:min(len(here), 2)] {
								c.Key(risk.Title)
								// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .Border(ink.Alpha(0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								chip := ui.Text(risk.Title).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true), s.Padding(t.Space(0.25), t.Space(1)), s.Radius(999), s.Background(s.Palette.
									Background), s.TextColor(ink), s.BorderWidth(1), s.BorderColor(ink.Alpha(0.4)))
								// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
								kit.Arrive(chip, s.Transform{Scale: 0.7}, 0)
							}
							if len(here) > 2 {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(fmt.Sprintf("+%d", len(here)-2)).Style(s.FontSize(t.Rem(0.6)), s.FontWeight(s.Bold))
							}
						})
					}
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(0.75))).Children(func() {
				// TODO(mygo 1.0): .Width(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(t.Space(4)), s.NoShrink(true))
				for likelihood := 1; likelihood <= 5; likelihood++ {
					c.Key(likelihood)
					ui.Row().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Justify(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprint(likelihood)).Style(s.FontSize(t.Rem(0.65)))
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Likelihood).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold))
			})
		})
		ranked := slices.Clone(risks)
		slices.SortStableFunc(ranked, func(a, b Risk) int { return cmp.Compare(b.Likelihood*b.Impact, a.Likelihood*a.Impact) })
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(2), t.Space(2), t.Space(2)), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0))
		list.Children(func() {
			for i, risk := range ranked {
				c.Key(risk.Title)
				name, ink := level(risk.Likelihood * risk.Impact)
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(1)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Background(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2), t.Space(2)).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(risk.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(fmt.Sprintf("%d×%d", risk.Likelihood, risk.Impact)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
					kit.Chip(name, ink)
				})
			}
		})
	})
	return root
}

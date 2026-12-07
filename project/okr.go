package project

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// KeyResult is one objective key result.
type KeyResult struct {
	Title           string
	Current, Target float64
}

// OKROptions word the card; Owner and Period are optional.
type OKROptions struct{ Owner, Period, Label string }

// OKR shows an objective with key result bars.
func OKR(objective string, results []KeyResult, o OKROptions) ui.Element {
	c := ui.Current()
	if objective == "" || len(results) == 0 {
		panic(fmt.Sprintf("project: OKR %q needs key results", objective))
	}
	def(&o.Label, "KR%d")
	titles := make([]string, len(results))
	score := 0.0
	for i, result := range results {
		if result.Current < 0 || result.Target <= 0 || !finite(result.Current) || !finite(result.Target) {
			panic(fmt.Sprintf("project: OKR %q has an invalid result %q", objective, result.Title))
		}
		titles[i] = result.Title
		score += min(1, result.Current/result.Target)
	}
	unique("OKR", titles)
	score /= float64(len(results))
	t := c.Theme()
	ink := func(v float64) s.Color {
		switch {
		case v >= 0.7:
			return s.Palette.Success
		case v >= 0.4:
			return s.Palette.Warning
		}
		return s.Palette.Danger
	}
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Children(func() {
				tile("target", s.Palette.Accent)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(objective).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill))
					if o.Owner != "" || o.Period != "" {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							if o.Owner != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								display.Avatar(o.Owner, nil).Style(s.Width(t.Space(5)), s.Height(t.Space(5))).Style(s.FontSize(t.Rem(0.5)))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(o.Owner).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true))
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(o.Period).Style(s.FontSize(t.Rem(0.72)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						})
					}
				})
				kit.Chip(fmt.Sprintf("%d%%", percent(score)), ink(score))
			})
			progress(score, ink(score))
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		list.Children(func() {
			for i, result := range results {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(result.Title)
				share := min(1, result.Current/result.Target)
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(fmt.Sprintf(o.Label, i+1)).Style(s.FontSize(t.Rem(0.65)), s.FontWeight(s.Bold), s.NoShrink(true), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(result.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0))
						value := strconv.FormatFloat(result.Current, 'f', -1, 64) + "/" + strconv.FormatFloat(result.Target, 'f', -1, 64)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(value).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true), s.TextColor(s.Palette.TextMuted))
					})
					progress(share, ink(share))
				})
			}
		})
	})
	return root
}

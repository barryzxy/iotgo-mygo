package marketing

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HowStep is one numbered step.
type HowStep struct{ Title, Text, Icon string }

// HowItWorksOptions word the section.
type HowItWorksOptions struct{ Title, Text string }

// HowItWorks shows two to six numbered steps.
func HowItWorks(steps []HowStep, o HowItWorksOptions) ui.Element {
	c := ui.Current()
	if len(steps) < 2 || len(steps) > 6 {
		panic(fmt.Sprintf("marketing: HowItWorks %q needs 2 to 6 steps, got %d", o.Title, len(steps)))
	}
	titles := make([]string, len(steps))
	for i, s := range steps {
		if strings.TrimSpace(s.Icon) == "" {
			panic(fmt.Sprintf("marketing: HowItWorks step %q needs an icon", s.Title))
		}
		titles[i] = s.Title
	}
	unique("HowItWorks", titles)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		grid := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3)))
		grid.Children(func() {
			for i, s := range steps {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(s.Title))
				// TODO(mygo 1.0): .Basis(t.Space(40)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Basis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				cell := surface().Style(style.Grow(1), style.Basis(t.Space(40)), style.MinWidth(0), style.Gap(t.Space(2.5)), style.Padding(t.Space(4)))
				kit.Stagger(grid, cell, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
						n := ui.Box().Size(t.Space(8), t.Space(8)).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))
						// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
						kit.Arrive(n, style.Transform{Scale: 0.4}, time.Duration(i)*90*time.Millisecond+150*time.Millisecond).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(strconv.Itoa(i+1)).Style(style.FontSize(t.Rem(0.86)), style.FontWeight(style.Bold))
						})
						glyph(s.Icon, 18).Style(style.TextColor(style.Palette.TextMuted))
					})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s.Title).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill))
					if s.Text != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(s.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
					}
				})
			}
		})
	})
	return root
}

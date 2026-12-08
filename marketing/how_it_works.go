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
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		grid := ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(t.Space(3)))
		grid.Children(func() {
			for i, s := range steps {
				cell := surface().Style(style.Grow(1), style.Basis(t.Space(40)), style.MinWidth(0), style.Gap(t.Space(2.5)), style.Padding(t.Space(4))).Key(strconv.Quote(s.Title))
				kit.Stagger(grid, cell, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
						n := ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))
						kit.Arrive(n, style.Transform{Scale: 0.4}, time.Duration(i)*90*time.Millisecond+150*time.Millisecond).Children(func() {
							ui.Text(strconv.Itoa(i+1)).Style(style.FontSize(t.Rem(0.86)), style.FontWeight(style.Bold))
						})
						glyph(s.Icon, 18).Style(style.TextColor(style.Palette.TextMuted))
					})
					ui.Text(s.Title).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill))
					if s.Text != "" {
						kit.Muted(s.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
					}
				})
			}
		})
	})
	return root
}

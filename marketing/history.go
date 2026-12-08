package marketing

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Milestone is one dated step; Icon defaults to a flag.
type Milestone struct{ Year, Title, Text, Icon string }

// HistoryOptions word the timeline.
type HistoryOptions struct{ Title, Text string }

// History is a company timeline.
func History(steps []Milestone, o HistoryOptions) ui.Element {
	c := ui.Current()
	if len(steps) == 0 {
		panic(fmt.Sprintf("marketing: History %q needs milestones", o.Title))
	}
	for _, s := range steps {
		if strings.TrimSpace(s.Year) == "" || strings.TrimSpace(s.Title) == "" {
			panic(fmt.Sprintf("marketing: History %q milestone %q needs a year and a title", o.Title, s.Title))
		}
	}
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		heading(o.Title, o.Text)
		list := ui.Column().Style(style.Width(style.Fill))
		list.Children(func() {
			for i, s := range steps {
				mark, last := s.Icon, i == len(steps)-1
				if mark == "" {
					mark = "flag"
				}
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch))
				kit.Stagger(list, row, i).Children(func() {
					ui.Text(s.Year).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent), style.Width(t.Space(14)), style.NoShrink(true), style.TextAlign(style.End), style.Padding(t.Space(2), 0, 0, 0), style.SingleLine(true))
					ui.Column().Style(style.Width(t.Space(9)), style.NoShrink(true), style.Align(style.Center)).Children(func() {
						tile(mark, style.Palette.Accent, t.Space(9)).Style(style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.3)))
						if !last {
							ui.Box().Style(style.Width(1), style.Grow(1), style.Background(style.Palette.Border))
						}
					})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(t.Space(1.5), 0, t.Space(5), 0)).Children(func() {
						ui.Text(s.Title).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill))
						if s.Text != "" {
							kit.Muted(s.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
						}
					})
				})
			}
		})
	})
	return root
}

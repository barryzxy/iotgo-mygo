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
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s.Year).Style(style.FontSize(t.Rem(0.82)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent), style.Width(t.Space(14)), style.NoShrink(true), style.TextAlign(style.End), style.Padding(t.Space(2), 0, 0, 0), style.SingleLine(true))
					// TODO(mygo 1.0): .Width(t.Space(9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Width(t.Space(9)), style.NoShrink(true), style.Align(style.Center)).Children(func() {
						// TODO(mygo 1.0): .Border(style.Palette.Accent.Alpha(0.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						tile(mark, style.Palette.Accent, t.Space(9)).Style(style.Radius(999), style.BorderWidth(1), style.BorderColor(style.Palette.Accent.Alpha(0.3)))
						if !last {
							ui.Box().Style(style.Width(1), style.Grow(1), style.Background(style.Palette.Border))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(t.Space(1.5), 0, t.Space(5), 0)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.92)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(s.Title).Style(style.FontSize(t.Rem(0.92)), style.FontWeight(style.Bold), style.Width(style.Fill))
						if s.Text != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(s.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill), style.Wrap(true))
						}
					})
				})
			}
		})
	})
	return root
}

package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DocStep is a numbered step's title and text.
type DocStep struct{ Title, Text string }

// DocSteps are numbered steps joined by a line.
func DocSteps(steps []DocStep) ui.Element {
	c := ui.Current()
	if len(steps) == 0 || len(steps) > 20 {
		panic(fmt.Sprintf("content: DocSteps needs 1 to 20 steps, got %d", len(steps)))
	}
	for _, s := range steps {
		if strings.TrimSpace(s.Title) == "" {
			panic("content: DocSteps step needs a title")
		}
	}
	t := c.Theme()
	root := ui.Column().Style(style.Width(style.Fill)).Role(ui.RoleList)
	root.Children(func() {
		for i, s := range steps {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Align(style.Stretch))
			kit.Stagger(root, row, i).Children(func() {
				ui.Column().Style(style.NoShrink(true), style.Align(style.Center)).Children(func() {
					n := ui.Box().Size(t.Space(7), t.Space(7)).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.Background(style.Palette.Accent), style.TextColor(style.Palette.AccentText))
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(n, style.Transform{Scale: 0.6}, 0).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(strconv.Itoa(i+1)).Style(style.FontSize(t.Rem(0.78)), style.FontWeight(style.Bold))
					})
					if i < len(steps)-1 {
						// TODO(mygo 1.0): .MinHeight(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(style.Width(1), style.Grow(1), style.MinHeight(t.Space(4)), style.Background(style.Palette.Border))
					}
				})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(style.Grow(1), style.MinWidth(0), style.Gap(t.Space(1)), style.Padding(t.Space(1), 0, t.Space(5), 0)).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(s.Title).Style(style.FontSize(t.Rem(0.9)), style.FontWeight(style.Bold), style.Width(style.Fill))
					if s.Text != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(s.Text).Style(style.FontSize(t.Rem(0.82)), style.LineHeight(1.55), style.Width(style.Fill), style.Wrap(true))
					}
				})
			})
		}
	})
	return root
}

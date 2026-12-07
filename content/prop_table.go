package content

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Prop is one documented property.
type Prop struct {
	Name, Type, Default, Text string
	Required                  bool
}

// PropTableOptions word the table; Default formats a default.
type PropTableOptions struct{ Title, Required, Default string }

// PropTable lists props with types and defaults.
func PropTable(props []Prop, o PropTableOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Props")
	def(&o.Required, "Required")
	def(&o.Default, "Default: %s")
	names := make([]string, len(props))
	for i, p := range props {
		if strings.TrimSpace(p.Type) == "" {
			panic(fmt.Sprintf("content: PropTable prop %q needs a type", p.Name))
		}
		names[i] = p.Name
	}
	unique("PropTable", names)
	t := c.Theme()
	root := card().Role(ui.RoleTable).Label(o.Title)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(4), t.Space(4), t.Space(2), t.Space(4))).Children(func() {
			tile("braces", s.Palette.Accent, t.Space(8))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(len(props)), s.Palette.TextMuted)
		})
		list := ui.Column().Style(s.Width(s.Fill))
		list.Children(func() {
			for i, p := range props {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(p.Name))
				// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(theme.InsetCard.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(theme.InsetCard.Pad()), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Role(ui.RoleRow)
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(60)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Type).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.Accent), s.Padding(t.Space(0.25), t.Space(1.5)), s.Radius(t.Radius), s.Background(s.Palette.
							Accent.Alpha(0.1)), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
						if p.Required {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Required).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Danger), s.NoShrink(true), s.MaxWidth(t.Space(30)), s.SingleLine(true))
						}
					})
					if p.Text != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(p.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
					}
					if p.Default != "" {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Default, p.Default).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					}
				})
			}
		})
	})
	return root
}

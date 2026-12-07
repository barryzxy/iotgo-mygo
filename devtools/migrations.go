package devtools

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Migration is one schema change; At is when applied.
type Migration struct {
	ID, Name, At string
	Applied      bool
}

// MigrationsOptions word the panel; Applied and Pending take counts.
type MigrationsOptions struct{ Title, Applied, Pending, Next string }

// Migrations shows applied and pending schema changes.
func Migrations(migrations []Migration, o MigrationsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Migrations")
	if len(migrations) == 0 {
		panic(fmt.Sprintf("devtools: Migrations %q needs migrations", o.Title))
	}
	ids := make([]string, len(migrations))
	applied := 0
	for i, m := range migrations {
		if m.Name == "" || m.Applied && m.At == "" {
			panic(fmt.Sprintf("devtools: Migrations %q needs a name, and a time once applied", m.ID))
		}
		if m.Applied && i > applied {
			panic(fmt.Sprintf("devtools: Migrations %q is applied after a pending one", m.ID))
		}
		if m.Applied {
			applied++
		}
		ids[i] = m.ID
	}
	unique("Migrations", ids)
	def(&o.Applied, "%d applied")
	def(&o.Pending, "%d pending")
	def(&o.Next, "Next")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("layers", o.Title, func() {
			kit.Chip(fmt.Sprintf(o.Applied, applied), s.Palette.Success)
			if applied < len(migrations) {
				kit.Chip(fmt.Sprintf(o.Pending, len(migrations)-applied), s.Palette.Warning)
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)))
		list.Children(func() {
			for i, m := range migrations {
				last := i == len(migrations)-1
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(m.ID)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
				kit.Stagger(list, row, i).Children(func() {
					// TODO(mygo 1.0): .Width(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Width(t.Space(5)), s.NoShrink(true), s.Align(s.Center)).Children(func() {
						c.Key(m.Applied)
						if m.Applied {
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("circle-check", 18).Style(s.TextColor(s.Palette.Success)), s.Transform{Scale: 0.5},
								time.Duration(i)*60*time.Millisecond)
						} else {
							glyph("circle-dashed", 18).Style(s.TextColor(s.Palette.Warning))
						}
						if !last {
							line := s.Palette.Border
							if m.Applied && migrations[i+1].Applied {
								line = s.Palette.Success.Alpha(0.5)
							}
							// TODO(mygo 1.0): .MinHeight(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Box().Style(s.Width(1), s.Grow(1), s.MinHeight(t.Space(3)), s.Background(line))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)), s.Padding(0, 0, t.Space(3), 0)).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(m.Name).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							if !m.Applied && i == applied {
								kit.Chip(o.Next, s.Palette.Warning)
							}
						})
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(m.ID).Style(s.Font("monospace"), s.FontSize(t.Rem(0.68)), s.MinWidth(0), s.SingleLine(true))
							if m.Applied {
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(m.At).Style(s.FontSize(t.Rem(0.68)), s.NoShrink(true))
							}
						})
					})
				})
			}
		})
	})
	return root
}

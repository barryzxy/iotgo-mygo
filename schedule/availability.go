package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvailabilityOptions word the grid; cells run day by day.
type AvailabilityOptions struct {
	Free, Busy, Mine string
	Days, Hours      []string
}

// Availability picks free cells; busy ones stay shut; cue Toggle.
func Availability(cells, selected *[]bool, o AvailabilityOptions) ui.Element {
	c := ui.Current()
	if cells == nil || selected == nil || len(*cells) == 0 || len(*cells) != len(*selected) {
		panic("schedule: Availability needs cells and selection")
	}
	headed := len(o.Days) > 0
	if headed && len(o.Days)*len(o.Hours) != len(*cells) {
		panic(fmt.Sprintf("schedule: Availability has %d cells for %d days and %d hours", len(*cells), len(o.Days), len(o.Hours)))
	}
	seen := map[string]bool{}
	for _, name := range append(append([]string(nil), o.Days...), o.Hours...) {
		if name == "" || seen[name] {
			panic(fmt.Sprintf("schedule: Availability heading %q is empty or repeated", name))
		}
		seen[name] = true
	}
	def(&o.Free, "Free")
	def(&o.Busy, "Busy")
	def(&o.Mine, "Your pick")
	t := c.Theme()
	cols := 7
	if headed {
		cols = len(o.Days)
	}
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
			if headed {
				// TODO(mygo 1.0): .Width(t.Space(11)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(t.Space(11)), s.NoShrink(true), s.Gap(t.Space(1)), s.Padding(t.Space(6), 0, 0, 0)).Children(func() {
					for _, hour := range o.Hours {
						// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Height(t.Space(7)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(hour).Style(s.FontSize(t.Rem(0.65)))
						})
					}
				})
			}
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			grid := ui.Box().Style(s.Columns(s.Repeat(cols, s.Fr(1))), s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1)))
			grid.Children(func() {
				if headed {
					for _, day := range o.Days {
						// TODO(mygo 1.0): .Height(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Height(t.Space(5)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(day).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold))
						})
					}
				}
				for k := range *cells {
					i := k
					if headed {
						i = (k%cols)*len(o.Hours) + k/cols
					}
					availCell(root, grid, cells, selected, i, k/cols, o)
				}
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(3))).Children(func() {
			for _, item := range []struct {
				name string
				ink  s.Color
			}{{o.Free, s.Palette.Success.Alpha(0.35)}, {o.Busy, s.Palette.Border}, {o.Mine, s.Palette.Accent}} {
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
					// TODO(mygo 1.0): .Radius(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(item.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.Radius(t.Space(0.5)), s.Background(item.ink))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(item.name).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
				})
			}
		})
	})
	return root
}

// availCell is cell i, built in grid row row.
func availCell(root, grid ui.Element, cells, selected *[]bool, i, row int, o AvailabilityOptions) {
	c := ui.Current()
	t := c.Theme()
	free, on := (*cells)[i], (*selected)[i]
	label := o.Busy
	if free {
		label = o.Free
	}
	key := any(i)
	if len(o.Days) > 0 {
		day, hour := o.Days[i/len(o.Hours)], o.Hours[i%len(o.Hours)]
		label, key = day+" "+hour, fmt.Sprintf("%q %q", day, hour)
	}
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(key)
	// TODO(mygo 1.0): .Height(t.Space(7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Radius(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Height(t.Space(7)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1))).Checked(on).Disabled(!free))
	bg := s.Palette.SurfaceHover
	if free {
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		bg = s.Palette.Success.Alpha(0.12).Mix(s.Palette.Success.Alpha(0.24), unit(b.Hovered())).Mix(t.Accent, unit(on))
	}
	// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	b.Background(b.AnimateColor("bg", bg, ui.Snappy)).TextColor(s.Palette.AccentText)
	kit.Stagger(grid, b, row)
	b.Children(func() {
		if on {
			c.Key("check")
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(glyph("check", 14), s.Transform{Scale: 0.4}, 0)
		}
	})
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if b.Clicked() && free {
		(*selected)[i] = !on
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("Availability", "toggled", "index", i, "selected", !on)
	}
}

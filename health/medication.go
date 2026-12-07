package health

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Dose is one scheduled dose; At is its time label.
type Dose struct {
	Name, Amount, At string
	Taken            bool
}

// MedicationOptions word the list; Mark takes name and time.
type MedicationOptions struct{ Title, Count, Mark, Done string }

// Medication lists doses with taken marks; cue Toggle.
func Medication(doses *[]Dose, o MedicationOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Medication")
	if doses == nil || len(*doses) == 0 {
		panic(fmt.Sprintf("health: Medication %q needs doses", o.Title))
	}
	keys := make([]string, len(*doses))
	taken := 0
	for i, d := range *doses {
		if strings.TrimSpace(d.Name) == "" || strings.TrimSpace(d.At) == "" {
			panic(fmt.Sprintf("health: Medication dose %d needs a name and a time", i))
		}
		keys[i] = strconv.Quote(d.Name) + " " + strconv.Quote(d.At)
		if d.Taken {
			taken++
		}
	}
	unique("Medication", keys)
	def(&o.Count, "%d of %d taken")
	def(&o.Mark, "%s at %s")
	def(&o.Done, "All taken")
	t := c.Theme()
	all := taken == len(*doses)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("pill", o.Title, func() {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(all)
			if all {
				// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
				kit.Arrive(kit.Chip(o.Done, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
			} else {
				kit.Chip(fmt.Sprintf(o.Count, taken, len(*doses)), s.Palette.Accent)
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, d := range *doses {
				c.Key(keys[i])
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				row.Background(row.AnimateColor("bg", t.Background.Mix(s.Palette.Success.Alpha(0.06), unit(d.Taken)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					tile("pill", t.Accent.Mix(t.TextMuted, unit(d.Taken)), t.Space(9))
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						name := ui.Text(d.Name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						if d.Taken {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							name.TextColor(s.Palette.TextMuted)
						}
						if d.Amount != "" {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(d.Amount).Style(s.FontSize(t.Rem(0.72)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true), s.TextColor(s.Palette.TextMuted)).Children(func() {
						glyph("clock", 12)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .MaxWidth(t.Space(18)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(d.At).Style(s.FontSize(t.Rem(0.72)), s.NoShrink(true), s.MaxWidth(t.Space(18)), s.SingleLine(true))
					})
					c.Key("mark")
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Mark, d.Name, d.At)).Checked(d.Taken).Size(t.Space(8), t.Space(8)).
						Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Success, unit(d.Taken)), ui.Snappy))
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
					b.Border(t.Space(0.5), b.AnimateColor("line", t.Border.Mix(t.Success, unit(d.Taken)), ui.Snappy)).TextColor(s.Palette.AccentText)
					b.Children(func() {
						if d.Taken {
							c.Key("check")
							// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
							kit.Arrive(glyph("check", 16), s.Transform{Scale: 0.3}, 0)
						}
					})
					// TODO(mygo 1.0): this handler changes (*doses)[i].Taken, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					b.OnClick(func() {
						(*doses)[i].Taken = !d.Taken
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("Medication", "marked", "dose", i, "taken", !d.Taken)
					})
				})
			}
		})
	})
	return root
}

package health

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MoodDay is a past day's mood: 0–4, or -1 unrecorded.
type MoodDay struct {
	Label string
	Mood  int
}

// MoodOptions word the card; Names run from awful to great.
type MoodOptions struct {
	Title, Prompt string
	Names         [5]string
}

var moodFaces = [5]string{"angry", "frown", "meh", "smile", "laugh"}

// Mood picks today's mood below a week; cue Select.
func Mood(week []MoodDay, mood *int, o MoodOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Mood")
	if mood == nil || *mood < -1 || *mood > 4 || len(week) > 7 {
		panic(fmt.Sprintf("health: Mood %q needs a mood of -1 to 4 and at most 7 past days", o.Title))
	}
	labels := make([]string, len(week))
	for i, d := range week {
		if d.Mood < -1 || d.Mood > 4 {
			panic(fmt.Sprintf("health: Mood day %q has mood %d", d.Label, d.Mood))
		}
		labels[i] = d.Label
	}
	unique("Mood", labels)
	def(&o.Prompt, "How are you today?")
	for i, n := range [...]string{"Awful", "Low", "Okay", "Good", "Great"} {
		def(&o.Names[i], n)
	}
	t := c.Theme()
	inks := [5]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.TextMuted, s.Palette.Accent, s.Palette.Success}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
		if len(week) > 0 {
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			days := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Justify(s.SpaceBetween))
			days.Children(func() {
				for i, d := range week {
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					col := ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(t.Space(1)), s.Align(s.Center))
					kit.Stagger(days, col, i).Children(func() {
						if d.Mood < 0 {
							ui.Box().Size(t.Space(6), t.Space(6)).Style(s.NoShrink(true), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
						} else {
							// TODO(mygo 1.0): .TextColor(inks[d.Mood]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							glyph(moodFaces[d.Mood], 24).Style(s.TextColor(inks[d.Mood]))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(d.Label).Style(s.FontSize(t.Rem(0.62)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					})
				}
			})
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Prompt).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		pick := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleRadioGroup)
		pick.Children(func() {
			for i, name := range o.Names {
				on := *mood == i
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Role(ui.RoleRadio).Checked(on).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)), s.Padding(t.Space(2), 0), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(inks[i].Alpha(0.14), unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
				b.Border(1, b.AnimateColor("line", t.Border.Mix(inks[i], unit(on)), ui.Snappy))
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(inks[i], unit(on)), ui.Snappy))
				b.Children(func() {
					g := glyph(moodFaces[i], 26)
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := g.AnimateTo("pop", 1+0.2*unit(on), ui.Bouncy)
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					g.Scale(k, k)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.66)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
				})
				// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
				if b.Clicked() && !on {
					*mood = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Mood", "picked", "mood", i)
				}
			}
		})
	})
	return root
}

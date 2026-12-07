package learn

import (
	"fmt"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RecallOptions word the prompt and the four grades.
type RecallOptions struct {
	Prompt string
	Grades [4]string
}

// Recall grades how well a card was remembered; cue Select.
func Recall(due [4]string, grade *int, o RecallOptions) ui.Element {
	c := ui.Current()
	if grade == nil || *grade < -1 || *grade > 3 {
		panic("learn: Recall needs a grade of -1 to 3")
	}
	for _, d := range due {
		if strings.TrimSpace(d) == "" {
			panic(fmt.Sprintf("learn: Recall needs a next-review time for each grade, got %q", due))
		}
	}
	def(&o.Prompt, "How well did you remember?")
	for i, g := range [...]string{"Again", "Hard", "Good", "Easy"} {
		def(&o.Grades[i], g)
	}
	t := c.Theme()
	inks := [...]s.Color{s.Palette.Danger, s.Palette.Warning, s.Palette.Accent, s.Palette.Success}
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		kit.Muted(o.Prompt).FontSize(t.Rem(0.82)).FillWidth().TextAlign(s.Center).Wrap()
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup)
		row.Children(func() {
			for i, name := range o.Grades {
				ink, on := inks[i], *grade == i
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(name).Role(ui.RoleRadio).Checked(on).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(0.5)), s.Padding(t.Space(2.5), t.Space(1)), s.Radius(t.Radius)))
				b.Background(b.AnimateColor("bg", ink.Alpha(0.1).Mix(ink.Alpha(0.2), unit(b.Hovered())).Mix(ink, unit(on)), ui.Snappy))
				b.TextColor(b.AnimateColor("ink", ink.Mix(t.AccentText, unit(on)), ui.Snappy))
				kit.Stagger(row, b, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(name).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.66)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .TextColor(t.TextMuted.Mix(t.AccentText, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(due[i]).Style(s.FontSize(t.Rem(0.66)), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true), s.TextColor(t.TextMuted.Mix(t.AccentText, unit(on))))
				})
				if b.Clicked() && !on {
					*grade = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("Recall", "graded", "grade", i)
				}
			}
		})
	})
	return root
}

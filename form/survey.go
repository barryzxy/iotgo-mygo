package form

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Question is one survey question and its choices.
type Question struct {
	Text    string
	Options []string
}

// SurveyOptions tune a Survey.
type SurveyOptions struct {
	// Progress formats "%d of %d"; Back and Done are copy.
	Progress, Back, Done string
}

// Survey asks one question at a time; -1 means unanswered.
func Survey(questions []Question, answers *[]int, o SurveyOptions) (root, back ui.Element) {
	c := ui.Current()
	if len(questions) == 0 || answers == nil || len(*answers) != len(questions) {
		panic("form: Survey needs questions and one answer slot each")
	}
	for i, q := range questions {
		if q.Text == "" || len(q.Options) == 0 || (*answers)[i] < -1 || (*answers)[i] >= len(q.Options) {
			panic(fmt.Sprintf("form: Survey question %d is malformed", i))
		}
	}
	def(&o.Progress, "%d of %d")
	def(&o.Back, "Back")
	def(&o.Done, "Thanks for your answers.")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	at := ui.Local(root, "at", func() int { return 0 })
	dir := ui.Local(root, "dir", func() float32 { return 1 })
	root.Children(func() {
		i, shift := *at, *dir*t.Space(8)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if i == len(questions) {
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(ui.Text(o.Done).Style(s.FontWeight(600)), s.Transform{Y: t.Space(2)}, 0)
			return
		}
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			kit.Muted(fmt.Sprintf(o.Progress, i+1, len(questions))).Style(s.Grow(1))
			if i == 0 {
				return
			}
			back = button.Ghost(o.Back)
			back.OnClick(func() {
				*at, *dir = i-1, -1
				kit.Log("Survey", "back", "question", i-1)
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			q := ui.Column().Key(i).Style(s.Width(s.Fill), s.Gap(t.Space(2))).
				Transition(ui.ElementTransition{Enter: &ui.Motion{X: shift}, Exit: &ui.Motion{X: -shift}})
			q.Children(func() {
				ui.Text(questions[i].Text).Style(s.FontWeight(600))
				for j, opt := range questions[i].Options {
					// TODO(mygo 1.0): this handler changes (*answers)[i], *at, *dir, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					answer(opt, (*answers)[i] == j).OnClick(func() {
						(*answers)[i], *at, *dir = j, i+1, 1
						sound.Play(sound.Select)
						root.SetChanged()
						kit.Log("Survey", "answer", "question", i, "option", j)
					})
				}
			})
		})
	})
	return root, back
}

// answer is a survey option row tinted when chosen.
func answer(label string, on bool) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)))
	border, bg := s.Palette.Border, s.Palette.Background
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if on {
		border, bg = s.Palette.Accent, s.Palette.Accent.Alpha(0.08)
	} else if b.Hovered() {
		bg = s.Palette.Surface
	}
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	return b.Checked(on).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return border }, ui.Snappy).Get)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() { ui.Text(label) })
}

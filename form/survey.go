package form

import (
	"fmt"
	"time"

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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
	// The question shown is a signal, and the way it was turned to is another:
	// the page is made once, so what comes in must be what moves it on.
	at := ui.NewSignal(0)
	dir := ui.NewSignal(1)
	root.Children(func() {
		ui.DynamicOn(at.Get, func(i int) {
			if i == len(questions) {
				kit.Arrive(ui.Text(o.Done).Style(s.FontWeight(600)), s.Transform{Y: t.Space(2)}, 0)
				return
			}
			shift := float32(dir.Peek()) * t.Space(8)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				kit.Muted(fmt.Sprintf(o.Progress, i+1, len(questions))).Style(s.Grow(1))
				if i == 0 {
					return
				}
				back = button.Ghost(o.Back)
				kit.Click(back, sound.Tap, func() {
					dir.Set(-1)
					at.Set(i - 1)
					kit.Log("Survey", "back", "question", i-1)
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Overflow(s.Clip)).Children(func() {
				// Each question is keyed by its place, so the page that goes
				// leaves the way the one coming in arrived from.
				ui.Column().Key(i).Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}, Position: true})).
					Style(s.Enter(s.X(shift))).Style(s.Exit(s.X(-shift))).Children(func() {
					ui.Text(questions[i].Text).Style(s.FontWeight(600))
					for j, opt := range questions[i].Options {
						answer(opt, (*answers)[i] == j).OnClick(func() {
							(*answers)[i] = j
							dir.Set(1)
							at.Set(i + 1)
							sound.Play(sound.Select)
							kit.Log("Survey", "answer", "question", i, "option", j)
						})
					}
				})
			})
		})
	})
	return root, back
}

// answer is a survey option row tinted when chosen.
func answer(label string, on bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(s.Fill), s.Padding(t.Space(2.5), t.Space(3)), s.Radius(t.Radius)))
	bHot := kit.Hover(b)
	// 选中与悬停都在闭包里判：换页只换信号，悬停那一点提亮不必重造这一行。
	border := ui.AnimateColorTo(func() s.Color {
		if on {
			return s.Palette.Accent
		}
		return s.Palette.Border
	}, ui.Snappy)
	bg := ui.AnimateColorTo(func() s.Color {
		switch {
		case on:
			return s.Palette.Accent.Alpha(0.08)
		case bHot.Get():
			return s.Palette.Surface
		}
		return s.Palette.Background
	}, ui.Snappy)
	return b.Checked(on).Style(s.BorderWidth(1), s.BorderColor(border.Get), s.Background(bg.Get)).Children(func() { ui.Text(label) })
}

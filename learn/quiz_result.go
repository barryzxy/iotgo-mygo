package learn

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuizResultOptions word the result; Pass is the passing share.
type QuizResultOptions struct {
	Title, Score, Passed, Failed, Answer, Chose, Skipped string
	Pass                                                 float64
}

// QuizResult shows a score ring and each answer reviewed.
func QuizResult(qs []Question, picks []int, o QuizResultOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Quiz results")
	if len(qs) == 0 || len(picks) != len(qs) || o.Pass < 0 || o.Pass > 1 || o.Pass != o.Pass {
		panic(fmt.Sprintf("learn: QuizResult %q needs questions, a pick each and a pass share in 0..1", o.Title))
	}
	texts := make([]string, len(qs))
	right := 0
	for i, q := range qs {
		validQuestion("QuizResult", q)
		if picks[i] < -1 || picks[i] >= len(q.Choices) {
			panic(fmt.Sprintf("learn: QuizResult %q pick %d is out of range", q.Text, picks[i]))
		}
		texts[i] = q.Text
		if picks[i] == q.Answer {
			right++
		}
	}
	unique("QuizResult", texts)
	def(&o.Score, "%d of %d correct")
	def(&o.Passed, "Passed")
	def(&o.Failed, "Keep practicing")
	def(&o.Answer, "Answer: %s")
	def(&o.Chose, "You chose %s")
	def(&o.Skipped, "Skipped")
	if o.Pass == 0 {
		o.Pass = 0.7
	}
	t := c.Theme()
	share := float64(right) / float64(len(qs))
	pass := share >= o.Pass
	ink, verdict := s.Palette.Warning, o.Failed
	if pass {
		ink, verdict = s.Palette.Success, o.Passed
	}
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(4))).Children(func() {
			dial(t.Space(24), float32(share), ink, func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("%d%%", percent(right, len(qs))).Style(s.FontSize(t.Rem(1.2)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Title).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(fmt.Sprintf(o.Score, right, len(qs))).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
				ui.Row().Children(func() {
					// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
					kit.Arrive(kit.Chip(verdict, ink), s.Transform{Scale: 0.7}, 500*time.Millisecond)
				})
			})
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3)))
		list.Children(func() {
			for i, q := range qs {
				good := picks[i] == q.Answer
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start), s.Padding(t.Space(2.5)), s.Radius(t.Radius), s.BorderColor(s.Palette.
					Border), s.BorderWidth(1, 0, 0, 0))
				kit.Stagger(list, row, i).Children(func() {
					mark, mk := "circle-x", s.Palette.Danger
					if good {
						mark, mk = "circle-check", s.Palette.Success
					}
					glyph(mark, 18).Style(s.TextColor(mk))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(q.Text).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.Width(s.Fill))
						if good {
							return
						}
						chose := o.Skipped
						if picks[i] >= 0 {
							chose = fmt.Sprintf(o.Chose, q.Choices[picks[i]])
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(chose).Style(s.FontSize(t.Rem(0.74)), s.TextColor(s.Palette.Danger), s.Width(s.Fill))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.74)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Textf(o.Answer, q.Choices[q.Answer]).Style(s.FontSize(t.Rem(0.74)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Success), s.Width(s.Fill))
					})
				})
			}
		})
	})
	return root
}

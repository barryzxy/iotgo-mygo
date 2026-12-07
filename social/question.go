package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestionData is one question; Tags are optional.
type QuestionData struct {
	ID, Title, Body string
	Votes, Answers  int
	Tags            []string
}

// QuestionOptions word the vote buttons; Answer, Answers take the count.
type QuestionOptions struct{ Answer, Answers, Up, Down string }

// Question shows a question with votes and answers; cue Tick.
func Question(question *QuestionData, vote *int, o QuestionOptions) ui.Element {
	c := ui.Current()
	if question == nil {
		panic("social: Question needs a question")
	}
	if question.ID == "" || question.Title == "" || question.Body == "" || question.Answers < 0 {
		panic(fmt.Sprintf("social: Question %q needs id, body and answers", question.Title))
	}
	if vote == nil || *vote < -1 || *vote > 1 {
		panic(fmt.Sprintf("social: Question %q needs a vote of -1, 0 or 1", question.Title))
	}
	unique("Question", question.Tags)
	def(&o.Answer, "%s answer")
	def(&o.Answers, "%s answers")
	answers := o.Answers
	if question.Answers == 1 {
		answers = o.Answer
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Start), s.Padding(t.Space(3)))
	root.Children(func() {
		votes := VoteArrowsOptions{Up: o.Up, Down: o.Down}
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		if VoteArrows(&question.Votes, vote, votes).Changed() {
			root.SetChanged()
		}
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(question.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.82)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(question.Body).Style(s.FontSize(t.Rem(0.82)), s.Wrap(true), s.Width(s.Fill))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), 0, 0, 0)).Children(func() {
				ink := s.Palette.TextMuted
				if question.Answers > 0 {
					ink = s.Palette.Success
				}
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Children(func() {
					glyph("message-square", 12)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(answers, number(question.Answers))).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
				for _, tag := range question.Tags {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(tag)
					kit.Chip(tag, s.Palette.Accent)
				}
			})
		})
	})
	return root
}

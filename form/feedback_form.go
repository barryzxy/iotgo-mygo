package form

import (
	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Feedback is what a FeedbackForm edits; Rating 0 is unrated.
type Feedback struct {
	Rating  int
	Comment string
}

// FeedbackFormOptions tune a FeedbackForm.
type FeedbackFormOptions struct {
	// Rating, Comment and Send are labels.
	Rating, Comment, Send string
}

// FeedbackForm takes stars and a comment; Send enables once rated.
func FeedbackForm(value *Feedback, o FeedbackFormOptions) (root, send ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("form: FeedbackForm needs a value")
	}
	def(&o.Rating, "Rating")
	def(&o.Comment, "Comment")
	def(&o.Send, "Send feedback")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	root.Children(func() {
		FieldGroup(o.Rating, FieldGroupOptions{}, func() {
			edited(root, choice.StarRating(o.Rating, &value.Rating, choice.StarRatingOptions{}))
		})
		FieldGroup(o.Comment, FieldGroupOptions{}, func() {
			// TODO(mygo 1.0): ui.TextArea takes a signal in 1.0, not a pointer: keep value.Comment in a *ui.Signal and pass it
			edited(root, ui.TextArea(&value.Comment).Lines(3, 6).Style(s.Width(s.Fill)))
		})
		send = primary(o.Send).Disabled(value.Rating == 0)
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("FeedbackForm", "send", "rating", value.Rating, "comment", len(value.Comment))
	})
	return root, send
}

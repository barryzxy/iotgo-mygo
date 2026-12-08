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
	t := ui.Untrack(c.Theme)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(4)))
	rating, comment := ptrInt(&value.Rating), ptrString(&value.Comment)
	root.Children(func() {
		FieldGroup(o.Rating, FieldGroupOptions{}, func() {
			choice.StarRating(o.Rating, &value.Rating, choice.StarRatingOptions{}).OnChange(mirror(rating, &value.Rating))
		})
		FieldGroup(o.Comment, FieldGroupOptions{}, func() {
			ui.TextArea(comment).Lines(3, 6).Style(s.Width(s.Fill))
		})
		send = primary(o.Send).Disabled(func() bool { return rating.Get() == 0 })
	})
	kit.Click(send, sound.Send, func() {
		kit.Log("FeedbackForm", "send", "rating", value.Rating, "comment", len(value.Comment))
	})
	return root, send
}

package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SequenceOptions tune a Sequence.
type SequenceOptions struct {
	// Action labels the button; "Continue" when empty.
	Action string
}

// Sequence brings in title, body, action in turn; run replays.
func Sequence(run uint64, title, body string, o SequenceOptions) (root, action ui.Element) {
	c := ui.Current()
	if title == "" || body == "" {
		panic("motion: Sequence needs a title and a body")
	}
	if o.Action == "" {
		o.Action = "Continue"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Card().Style(s.Padding(t.Space(4)), s.Gap(t.Space(2)), s.Align(s.Start))
	tl := root.Timeline("crychic.sequence", ui.TimelineOptions{Run: run})
	in := ui.Tween{From: 0, To: 1, Duration: 240 * time.Millisecond}
	a := tl.Tween(in)
	b := tl.Tween(in, ui.AfterPrevious(-120*time.Millisecond))
	e := tl.Tween(in, ui.AfterPrevious(-120*time.Millisecond))
	rise := t.Space(3)
	root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Opacity(a) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)), s.Opacity(a)).Style(s.Translate(0, (1-a)*rise))
		kit.Muted(body).Style(ui.LiveOpacity(b)).Style(s.Translate(0, (1-b)*rise))
		// TODO(mygo 1.0): .Opacity(e) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		action = ui.Button(o.Action).Style(s.Opacity(e)).Style(s.Translate(0, (1-e)*rise))
		kit.Click(action, sound.Tap, func() {
			kit.Log("Sequence", "action")
		})
	})
	return root, action
}

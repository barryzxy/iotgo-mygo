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
func Sequence(run *ui.Signal[uint64], title, body string, o SequenceOptions) (root, action ui.Element) {
	c := ui.Current()
	if run == nil || title == "" || body == "" {
		panic("motion: Sequence needs a run signal, a title and a body")
	}
	if o.Action == "" {
		o.Action = "Continue"
	}
	t := ui.Untrack(c.Theme)
	root = kit.Card().Style(s.Padding(t.Space(4)), s.Gap(t.Space(2)), s.Align(s.Start))
	seg := replay(240*time.Millisecond, ui.EaseOut)
	a := runFrames(run, seg)
	b := runFrames(run, staggerReplay(120*time.Millisecond, seg))
	act := runFrames(run, staggerReplay(240*time.Millisecond, seg))
	rise := t.Space(3)
	root.Children(func() {
		ui.Text(title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.25)), ui.LiveOpacity(a.Get), s.Y(func() float32 { return (1 - a.Get()) * rise }))
		kit.Muted(body).Style(ui.LiveOpacity(b.Get), s.Y(func() float32 { return (1 - b.Get()) * rise }))
		action = ui.Button(o.Action).Style(ui.LiveOpacity(act.Get), s.Y(func() float32 { return (1 - act.Get()) * rise }))
		kit.Click(action, sound.Tap, func() {
			kit.Log("Sequence", "action")
		})
	})
	return root, action
}

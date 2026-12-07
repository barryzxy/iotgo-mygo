package feedback

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnnouncementBarOptions tune an AnnouncementBar.
type AnnouncementBarOptions struct {
	// Every is how long each message shows; 4 s.
	Every time.Duration
}

// AnnouncementBar slides messages up in turn; Changed marks rotations.
func AnnouncementBar(messages []string, o AnnouncementBarOptions) ui.Element {
	c := ui.Current()
	if len(messages) == 0 {
		panic("feedback: AnnouncementBar needs messages")
	}
	for _, m := range messages {
		if m == "" {
			panic("feedback: AnnouncementBar messages need text")
		}
	}
	if o.Every == 0 {
		o.Every = 4 * time.Second
	}
	if o.Every < 0 {
		panic("feedback: AnnouncementBar needs a positive Every")
	}
	t := c.Theme()
	h := t.Space(9)
	// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Width(s.Fill), s.Height(h), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.Overflow(s.ClipY)).Role(ui.RoleStatus)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	start := ui.Local(root, "start", func() time.Time { return c.Now() })
	n := int(c.Now().Sub(*start) / o.Every)
	if len(messages) > 1 {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		// TODO(mygo 1.0): .Sub is not in 1.0: see docs/ui/migration.md
		// TODO(mygo 1.0): .Add is not in 1.0: see docs/ui/migration.md
		c.After(start.Add(time.Duration(n+1) * o.Every).Sub(c.Now()))
	}
	i := n % len(messages)
	last := ui.Local(root, "last", func() int { return n })
	if n != *last {
		*last = n
		kit.Log("AnnouncementBar", "rotated", "index", i)
		root.SetChanged()
	}
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	slide := ui.ElementTransition{Animation: &ui.Snappy, Enter: &ui.Motion{Y: h}, Exit: &ui.Motion{Y: -h}}
	return root.Label(messages[i]).Children(func() {
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key(n)
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
		ui.Text(messages[i]).Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0), s.TextAlign(s.Center), s.Padding(t.Space(2.5), t.Space(4)), s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9))).Transition(slide)
	})
}

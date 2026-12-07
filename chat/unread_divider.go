package chat

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// UnreadDivider is a "new messages" line that fades.
func UnreadDivider(label string) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("chat: UnreadDivider needs a label")
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return c.Now() })
	fade := float32(1)
	if left := 3*time.Second - c.Now().Sub(*since); left <= 0 {
		fade = 0
	} else {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(left)
	}
	// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	root.Style(ui.LiveOpacity(root.AnimateTo("fade", fade, ui.Smooth)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.SingleLine(true))
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Accent.Alpha(0.4)))
	})
}

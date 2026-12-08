package schedule

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NowLine shows a line at the current time.
func NowLine(now time.Time) ui.Element {
	c := ui.Current()
	if now.IsZero() {
		panic("schedule: NowLine needs current time")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{X: -t.Space(4)}, 0)
	// The clock starts at the instant handed in and steps on its own: the line's
	// word is a binding over it, so seconds move without the view being rebuilt
	// the way the old per-frame timer asked for.
	clock := ticking(now, time.Second)
	root.Children(func() {
		ui.Row().Style(s.NoShrink(true), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.Danger)).Children(func() {
			kit.Numeric(func() string { return clock.Get().Format("15:04:05") }).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText))
		})
		ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(s.Palette.Danger), s.BorderWidth(t.Space(0.5)), s.BorderColor(s.Palette.
			Background), s.MarginStart(-t.Space(0.5)))
		line := ui.Box().Style(s.Grow(1), s.Height(t.Space(0.5)), s.MarginStart(-t.Space(0.5)), s.Background(s.Palette.Danger))
		kit.Arrive(line, s.Transform{X: -t.Space(8)}, 120*time.Millisecond)
	})
	return root
}

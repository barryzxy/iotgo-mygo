package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StatusBadge is a pill with a status dot and text.
func StatusBadge(text string, live func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1.5)), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border))
	return root.Children(func() {
		dot := ui.Box().Style(s.Width(t.Space(2)), s.Height(t.Space(2))).Style(s.Radius(999))
		ui.Show(live, func() {
			pulse := ui.Loop(1200*time.Millisecond, ui.Linear)
			dot.Style(s.Background(func() s.Color {
				return s.Palette.Success.Alpha(0.35 + 0.65*pulse.Get())
			}))
		}, func() {
			dot.Style(s.Background(s.Palette.TextMuted))
		})
		ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
	})
}

package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlotDay is one date and available count.
type SlotDay struct {
	Date      string
	Available int
}

// SlotCalendarOptions word the counts.
type SlotCalendarOptions struct{ Full, Left, One string }

// SlotCalendar picks a date with free slots; cue Select.
func SlotCalendar(days []SlotDay, picked *int, o SlotCalendarOptions) ui.Element {
	c := ui.Current()
	if len(days) == 0 || picked == nil || *picked < -1 || *picked >= len(days) {
		panic("schedule: SlotCalendar needs days and a pick")
	}
	def(&o.Full, "Full")
	def(&o.Left, "%d left")
	def(&o.One, "1 left")
	seen := map[string]bool{}
	for _, day := range days {
		if day.Date == "" || day.Available < 0 || seen[day.Date] {
			panic(fmt.Sprintf("schedule: SlotCalendar has an invalid or repeated day %q", day.Date))
		}
		seen[day.Date] = true
	}
	t := ui.Untrack(c.Theme)
	// The picked index is mirrored so the card that becomes chosen and the one it
	// replaced both read the answer on the frame they draw.
	pick := ptrInt(picked)
	root := ui.Box().Style(s.Columns(s.Repeat(7, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(1))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, day := range days {
			held := day.Date
			// A card is made for a date and acts on that date: the host may
			// reorder its week while the grid stands, and the index taken
			// while building would then be another day's. The date itself
			// is what identifies the entry.
			at := func() int {
				return indexOf(days, func(d SlotDay) bool { return d.Date == held })
			}
			text, ink := fmt.Sprintf(o.Left, day.Available), s.Palette.Success
			switch {
			case day.Available == 0:
				text, ink = o.Full, s.Palette.TextMuted
			case day.Available == 1:
				text, ink = o.One, s.Palette.Warning
			case day.Available == 2:
				ink = s.Palette.Warning
			}
			on := func() bool {
				j := at()
				return j >= 0 && pick.Get() == j
			}
			b := kit.Press(ui.ButtonBase().Label(day.Date).Style(s.Height(t.Space(15)), s.Align(s.Stretch), s.Padding(t.Space(1.5)), s.Radius(t.Space(1.5))).Checked(on).Disabled(day.Available == 0)).Key(day.Date)
			hovered := hover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(hovered())).Mix(s.Palette.Accent.Alpha(0.12), unit(on()))
			}, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, b, i/7).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Children(func() {
					ui.Text(day.Date).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.SingleLine(true), s.MinWidth(0))
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						ui.Box().Style(s.Width(t.Space(1.5)), s.Height(t.Space(1.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(ink))
						ui.Text(text).Style(s.FontSize(t.Rem(0.6)), s.TextColor(ink), s.SingleLine(true), s.MinWidth(0))
					})
				})
			})
			b.OnClick(func() {
				j := at()
				if j >= 0 && pick.Get() != j && day.Available > 0 {
					pick.Set(j)
					sound.Play(sound.Select)
					kit.Log("SlotCalendar", "picked", "index", j)
				}
			})
		}
	})
	return root
}

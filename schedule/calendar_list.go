package schedule

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Calendar is one calendar and color index.
type Calendar struct {
	Name string
	Tint int
}

// CalendarListOptions word the list; Shown takes shown and total.
type CalendarListOptions struct{ Title, Shown string }

// CalendarList toggles calendar colors; cue Toggle.
func CalendarList(calendars []Calendar, visible *[]bool, o CalendarListOptions) ui.Element {
	c := ui.Current()
	if len(calendars) == 0 || visible == nil || len(*visible) != len(calendars) {
		panic("schedule: CalendarList needs calendars and visibility")
	}
	def(&o.Title, "My calendars")
	def(&o.Shown, "%d of %d")
	t := ui.Untrack(c.Theme)
	seen := map[string]bool{}
	for _, calendar := range calendars {
		if calendar.Name == "" || calendar.Tint < 0 || calendar.Tint > 3 || seen[calendar.Name] {
			panic(fmt.Sprintf("schedule: CalendarList has an invalid or repeated calendar %q", calendar.Name))
		}
		seen[calendar.Name] = true
	}
	// The caller's slice is mirrored one signal per calendar: a slice is not
	// comparable so it cannot be a signal's value, while an entry of it can. The
	// tick, the row's ink and the count in the head all read the same signal,
	// so
	// a toggle moves the whole list instead of only the row that was clicked.
	visibleBy := make([]*ui.Signal[bool], len(calendars))
	for i := range calendars {
		visibleBy[i] = ptrFlag(visible, i)
	}
	count := func() int {
		shown := 0
		for _, on := range visibleBy {
			if on.Get() {
				shown++
			}
		}
		return shown
	}
	root := card()
	root.Children(func() {
		kit.CardHead("calendars", o.Title, func() {
			kit.Chip(func() string { return fmt.Sprintf(o.Shown, count(), len(calendars)) }, s.Palette.TextMuted)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1)))
		list.Children(func() {
			for i, calendar := range calendars {
				held := calendar.Name
				// 一行记着自己的日历，位置却每次现查：宿主可能在列表立着时
				// 换序，按建树时的下标去写就会改到隔壁那一本。
				at := func() int {
					return indexOf(calendars, func(c Calendar) bool { return c.Name == held })
				}
				shown := func() bool {
					j := at()
					return j >= 0 && visibleBy[j].Get()
				}
				ink := inks(t)[calendar.Tint]
				b := kit.Press(ui.ButtonBase().Label(calendar.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(shown)).Key(calendar.Name)
				hovered := hover(b)
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(0.7 * unit(hovered())) }, ui.Snappy).Get))
				kit.Stagger(list, b, i).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
						box := ui.Box().Style(s.Width(t.Space(4.5)), s.Height(t.Space(4.5))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Space(1)), s.BorderWidth(1), s.BorderColor(ink), s.TextColor(s.Palette.
							AccentText))
						box.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink.Alpha(unit(shown())) }, ui.Snappy).Get)).Children(func() {
							// The check arrives and leaves with the flag rather than
							// existing only in the pass that first saw it on.
							ui.Show(shown, func() { kit.Arrive(glyph("check", 12), s.Transform{Scale: 0.4}, 0) })
						})
						ui.Text(calendar.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Text, unit(shown())) }, ui.Snappy).Get))
					})
				})
				b.OnClick(func() {
					j := at()
					if j < 0 {
						return
					}
					on := visibleBy[j]
					on.Set(!on.Get())
					sound.Play(sound.Toggle)
					kit.Log("CalendarList", "toggled", "index", j, "visible", on.Get())
				})
			}
		})
	})
	return root
}

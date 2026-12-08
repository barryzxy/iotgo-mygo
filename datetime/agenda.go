package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is a titled span of time.
type Event struct {
	Title      string
	Start, End time.Time
}

// eventKey tells apart identical events by their order.
type eventKey struct {
	e Event
	n int
}

// AgendaOptions tune an Agenda.
type AgendaOptions struct {
	// Empty shows when there are no events.
	Empty string
}

// Agenda lists events under their days; a click picks one.
func Agenda(label string, events []Event, picked *int, o AgendaOptions) ui.Element {
	c := ui.Current()
	if label == "" || picked == nil || *picked < -1 || *picked >= len(events) {
		panic("datetime: Agenda needs a label and a pick of -1 or an event index")
	}
	for i, e := range events {
		if e.Title == "" || e.End.Before(e.Start) || i > 0 && e.Start.Before(events[i-1].Start) {
			panic(fmt.Sprintf("datetime: Agenda event %d needs a title, an end after its start and sorted order", i))
		}
	}
	def(&o.Empty, "Nothing scheduled")
	t := ui.Untrack(c.Theme)
	loc := locale()
	at := func(x time.Time) string { return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: "jm"}) }
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	// 选中项跟宿主指针走：点一行只挪信号，行自己换色。
	pick := indexState(picked)
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		if len(events) == 0 {
			kit.Muted(o.Empty)
			return
		}
		for i, e := range events {
			if i == 0 || !sameDay(e.Start, events[i-1].Start) {
				ui.Text(i18n.FormatDate(loc, e.Start, i18n.DateOptions{Skeleton: "yMMMEd"})).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.
					TextMuted)).Style(kit.Enter).Key(fmt.Sprint("day", e.Start.Format(time.DateOnly)))
			}
			row := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).
				Checked(func() bool { return pick.Get() == i }).Style(kit.Enter).Key(eventKey{e, i - slices.Index(events, e)})
			rowHot := kit.Hover(row)
			// 选中与悬停都在闭包里判，点一下不必重建这一行。
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				switch {
				case pick.Get() == i:
					return s.Palette.Accent.Alpha(0.14)
				case rowHot.Get():
					return s.Palette.SurfaceHover
				}
				return s.Palette.Accent.Alpha(0)
			}, ui.Snappy).Get)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					ui.Box().Style(s.Width(t.Space(1)), s.Height(t.Space(5))).Style(s.Radius(999), s.Background(s.Palette.Accent))
					kit.Numeric(at(e.Start)+" – "+at(e.End)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Text(e.Title)
				})
			})
			kit.Click(row, sound.Tap, func() {
				pick.Set(i)
				root.SetChanged()
				kit.Log("Agenda", "picked", "index", i)
			})
		}
	})
}

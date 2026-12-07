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
	t := c.Theme()
	loc := locale()
	at := func(x time.Time) string { return i18n.FormatDate(loc, x, i18n.DateOptions{Skeleton: "jm"}) }
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1))).Label(label)
	shown := *picked
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		if len(events) == 0 {
			kit.Muted(o.Empty)
			return
		}
		for i, e := range events {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if i == 0 || !sameDay(e.Start, events[i-1].Start) {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(fmt.Sprint("day", e.Start.Format(time.DateOnly)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
				ui.Text(i18n.FormatDate(loc, e.Start, i18n.DateOptions{Skeleton: "yMMMEd"})).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.TextColor(s.Palette.
					TextMuted)).Transition(kit.Enter)
			}
			c.Key(eventKey{e, i - slices.Index(events, e)})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := kit.Press(ui.ButtonBase().Label(e.Title).Style(s.Width(s.Fill), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).
				Checked(shown == i).Transition(kit.Enter)
			bg := s.Palette.Accent.Alpha(0)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			switch {
			case shown == i:
				bg = s.Palette.Accent.Alpha(0.14)
			case row.Hovered():
				bg = s.Palette.SurfaceHover
			}
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			row.Background(row.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
					ui.Box().Size(t.Space(1), t.Space(5)).Style(s.Radius(999), s.Background(s.Palette.Accent))
					kit.Numeric(at(e.Start)+" – "+at(e.End)).Style(s.TextColor(s.Palette.TextMuted), s.NoShrink(true))
					ui.Text(e.Title)
				})
			})
			if kit.Clicked(row, sound.Tap) {
				*picked = i
				root.SetChanged()
				kit.Log("Agenda", "picked", "index", i)
			}
		}
	})
}

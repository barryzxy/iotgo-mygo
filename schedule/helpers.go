// Package schedule holds calendar components.
package schedule

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Event is one calendar event; Tint picks a color, 0-3.
type Event struct {
	ID, Title, Place string
	Start, End       time.Time
	Tint             int
}

func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(v bool) float32 {
	if v {
		return 1
	}
	return 0
}

func finite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func validEvent(component string, event Event) {
	if event.ID == "" || event.Title == "" || !event.End.After(event.Start) || event.Tint < 0 || event.Tint > 3 {
		panic(fmt.Sprintf("schedule: %s has an invalid event %q", component, event.ID))
	}
}

func validEvents(component string, events []Event) {
	seen := map[string]bool{}
	for _, event := range events {
		validEvent(component, event)
		if seen[event.ID] {
			panic(fmt.Sprintf("schedule: %s has a duplicate event %q", component, event.ID))
		}
		seen[event.ID] = true
	}
}

// eventText is the event's hours on loc's clock.
func eventText(event Event, loc *time.Location) string {
	return event.Start.In(loc).Format("15:04") + "–" + event.End.In(loc).Format("15:04")
}

func sameDate(a, b time.Time) bool {
	a = a.In(b.Location())
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

// inks are the four calendar colors.
func inks(t *ui.Theme) []style.Color { return []style.Color{t.Accent, t.Success, t.Warning, t.Danger} }

// card is the shared arriving card surface.
func card() ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return kit.Arrive(kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup), style.Transform{Y: t.Space(2)}, 0)
}

// pill is a choice chip tinted by ink while on.
//
// on is a reader rather than a bool: the chip is made once, so its
// word, fill and
// ink follow what the caller's state says each frame instead of the value read
// while building it.
func pill(label string, on func() bool, ink style.Color, content func()) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	hovered := ui.NewSignal(false)
	b := kit.Press(ui.ButtonBase().Label(label).Style(style.Padding(t.Space(1), t.Space(2.5)), style.Radius(999), style.NoShrink(true)).Checked(on))
	b.OnHover(hovered.Set)
	// Hover warms the chip and being chosen tints it, so one animated color reads
	// the two each frame rather than mixing values frozen at build time.
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(hovered.Get())).Mix(ink.Alpha(0.14), unit(on()))
	}, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(ink, unit(on())) }, ui.Snappy).Get))
	b.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.Text.Mix(ink, unit(on())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Row().Style(style.Gap(t.Space(1)), style.Align(style.Center)).Children(content)
	})
}

// glyph is a small icon in the current text color.
func glyph(name string, size float32) ui.Element {
	return ui.Icon(icon.Must(name)).Style(style.Width(size), style.Height(size)).Style(style.NoShrink(true))
}

// tile is a tinted rounded icon square.
func tile(name string, ink style.Color) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	return ui.Box().Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(t.Radius), style.Background(ink.Alpha(0.12)), style.TextColor(ink)).Children(func() { glyph(name, 16) })
}

// span clips an event to day's local midnight bounds.
func span(event Event, day time.Time) (from, to time.Time, ok bool) {
	lo := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, day.Location())
	hi := lo.AddDate(0, 0, 1)
	from, to = event.Start, event.End
	if from.Before(lo) {
		from = lo
	}
	if to.After(hi) {
		to = hi
	}
	return from, to, from.Before(to)
}

// hours is v's clock hour on day; 24 past it.
func hours(v, day time.Time) float32 {
	if !sameDate(v, day) {
		return 24
	}
	l := v.In(day.Location())
	return float32(l.Hour()) + float32(l.Minute())/60 + float32(l.Second())/3600
}

// lanes packs events by clock hour; least is a minimum.
func lanes(events []Event, day time.Time, least float32) [][]Event {
	type placed struct {
		e        Event
		top, end float32
	}
	var list []placed
	for _, e := range events {
		if from, to, ok := span(e, day); ok {
			top := hours(from, day)
			list = append(list, placed{e, top, max(hours(to, day), top+least)})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].top < list[j].top })
	var out [][]Event
	var ends []float32
	for _, p := range list {
		free := -1
		for i, end := range ends {
			if end <= p.top {
				free = i
				break
			}
		}
		if free < 0 {
			out, ends = append(out, nil), append(ends, 0)
			free = len(out) - 1
		}
		out[free], ends[free] = append(out[free], p.e), p.end
	}
	return out
}

// dayColumn lays a day's events by time; block draws each.
//
// now is a reader: the day is made once, so the line and its "is
// this today"
// branch follow the clock instead of the instant the view was built.
func dayColumn(day time.Time, events []Event, now func() time.Time, hourH float32, block func(e Event, top, height float32)) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	col := ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(24*hourH), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1))
	col.Draw(func(p *ui.Painter, r ui.Rect) {
		for h := 1; h < 24; h++ {
			y := r.Y + float32(h)*hourH
			p.Line(r.X, y, r.X+r.W, y, 1, style.Palette.Border.Alpha(0.6))
		}
	})
	col.Children(func() {
		ui.Row().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(0), style.Bottom(0)).Children(func() {
			for i, lane := range lanes(events, day, t.Space(5)/hourH) {
				ui.Box().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.Height(style.Fill)).Children(func() {
					for _, e := range lane {
						from, to, _ := span(e, day)
						block(e, hours(from, day)*hourH, max((hours(to, day)-hours(from, day))*hourH, t.Space(5)))
					}
				}).Key(i)
			}
		})
		// The line is made only while the day is today, and its offset is a
		// binding,
		// so it walks as the clock the component ticks moves.
		ui.Show(func() bool { return sameDate(now(), day) }, func() {
			line := ui.Box().Style(style.Position(style.Absolute), style.Left(0), style.Right(0), style.Top(func() float32 { return hours(now().In(day.Location()), day)*hourH - t.Space(0.75) }), style.Height(t.Space(1.5)))
			line.Draw(func(p *ui.Painter, r ui.Rect) {
				mid := r.Y + r.H/2
				p.Fill(ui.Rect{X: r.X, Y: mid - 1, W: r.W, H: 2}, style.Palette.Danger, 0)
				p.Fill(ui.Rect{X: r.X - r.H/2, Y: r.Y, W: r.H, H: r.H}, style.Palette.Danger, r.H/2)
			})
		})
	})
}

// eventBox is a tinted block with bar, title, time.
//
// on is a reader, as in pill: the block is made once, so being chosen
// and being
// hovered both move its fill each frame instead of at build time.
func eventBox(e Event, loc *time.Location, b ui.Element, on func() bool) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := inks(t)[e.Tint]
	hovered := ui.NewSignal(false)
	b.OnHover(hovered.Set)
	b.Style(style.Padding(t.Space(0.75), t.Space(1), t.Space(0.75), t.Space(1.5))).Style(style.Radius(t.Space(1))).Style(style.Overflow(style.Clip)).Style(style.Align(style.Stretch)).Style(style.TextColor(ink.Mix(t.Text, 0.35)))
	b.Style(style.Background(ui.AnimateColorTo(func() style.Color { return ink.Alpha(0.14).Mix(ink.Alpha(0.26), unit(on() || hovered.Get())) }, ui.Snappy).Get))
	b.Draw(func(p *ui.Painter, r ui.Rect) { p.Fill(ui.Rect{X: r.X, Y: r.Y, W: t.Space(0.75), H: r.H}, ink, 0) })
	return b.Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			ui.Text(e.Title).Style(style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.SingleLine(true), style.MinWidth(0))
			ui.Text(eventText(e, loc)).Style(style.FontSize(t.Rem(0.6)), style.SingleLine(true), style.MinWidth(0), style.Opacity(0.8))
		})
	})
}

// instant keys a time over its whole range.
func instant(v time.Time) [2]int64 { return [2]int64{v.Unix(), int64(v.Nanosecond())} }

// never is the reader for a face with nothing selected: pill and eventBox ask
// for a
// function because the view is assembled once and only a binding can follow a change,
// and a component with no selection at all passes this one.
func never() bool { return false }

// hover follows an element's pointer state as a reader. 1.0 asks the handle no
// questions per frame: Hovered() is gone, and a style made once cannot report a
// hover it never saw. The element is told to write a signal instead, and whatever
// mixes the ink asks that signal each frame. Call it once, where the element is
// made, and not from inside the binding that reads it.
func hover(el ui.Element) func() bool {
	sig := ui.NewSignal(false)
	el.OnHover(sig.Set)
	return sig.Get
}

// ptrState mirrors *ptr in a signal for reactive UI: the view is assembled once, so
// the face follows the signal while the signal writes the host pointer back, leaving
// callers' *T API untouched. The four named wrappers below are this one, typed.
//
// The mirror has to run both ways. A pill lights up from a click, but
// the host also changes the same state somewhere else: a sync arrives, a
// draft is restored, a shortcut picks the next day. None of that rebuilds the
// row already on screen. Read only at assembly, the face keeps the value the
// frame was built with forever, which was this package's bug. Polling and
// write-back belong together, so the bridge lives in kit.MirrorPtr - the same
// one overlay.hostValue delegates to - and this wrapper keeps only the nil
// check and the panic naming this package. Slices need an equality of their
// own; see ptrFlag.
func ptrState[T comparable](ptr *T) *ui.Signal[T] {
	if ptr == nil {
		panic("schedule: nil state")
	}
	return kit.MirrorPtr(ptr)
}

// ptrBool mirrors a host *bool, as ptrState does.
func ptrBool(ptr *bool) *ui.Signal[bool] { return ptrState(ptr) }

// ptrInt mirrors a host *int, as ptrState does.
func ptrInt(ptr *int) *ui.Signal[int] { return ptrState(ptr) }

// ptrString mirrors a host *string, as ptrState does. A text field takes this one
// directly, which is why it reads the host before anything else does.
func ptrString(ptr *string) *ui.Signal[string] { return ptrState(ptr) }

// ptrTime mirrors a host *time.Time, as ptrState does.
func ptrTime(ptr *time.Time) *ui.Signal[time.Time] { return ptrState(ptr) }

// ptrFlag mirrors one entry of a host bool slice. A slice is not comparable, so
// it cannot be a signal's value while an entry of it can; the components that
// show a grid or a list of switches keep their *[]bool API through this.
//
// This bridge cannot move to kit.MirrorPtr, whose type parameter asks for a
// comparable value, so the polling side is written here. kit.EveryTick - the
// same one Mirror uses - asks for no extra frame while nothing changed. Both
// directions index the slice as it is now: the host may grow or shrink it
// (append a cell, drop a calendar), and the old blind write-back would panic
// there. Once the entry is gone the signal simply stops following it; the rows
// already resolve their calendar by name and hide themselves.
func ptrFlag(list *[]bool, i int) *ui.Signal[bool] {
	if list == nil {
		panic("schedule: nil flag list")
	}
	if i < 0 || i >= len(*list) {
		panic(fmt.Sprintf("schedule: flag list has no entry %d", i))
	}
	sig := ui.NewSignal((*list)[i])
	kit.EveryTick(func() {
		if i < len(*list) {
			sig.Set((*list)[i])
		}
	})
	ui.Watch(sig.Get, func(v, _ bool) {
		if i < len(*list) {
			(*list)[i] = v
		}
	})
	return sig
}

// indexOf finds an entry's place in the host's slice as it is now, looked
// up by what the entry is, not by where it stood when the view was
// built.
//
// A view is assembled once, so each face remembers its own entry and the
// index it happened to be handed at. The host may reorder the slice
// underneath - sort a week, move a calendar - and a face still reading
// its old index would light up a neighbour and change its data.
// Resolving by identity keeps the promise a label makes: the pill
// saying Fri 23 acts on Fri 23. It gives -1 when the entry is gone,
// and a face must then do nothing.
func indexOf[T any](list []T, want func(T) bool) int {
	for i, item := range list {
		if want(item) {
			return i
		}
	}
	return -1
}

// ticking keeps a clock moving: it starts at the given instant and steps by
// every, aligned to the first boundary after it, so a binding follows the
// app's clock the way a per-frame c.Now() did. The timer is cancelled
// when the component goes.
func ticking(at time.Time, every time.Duration) *ui.Signal[time.Time] {
	return tickingTo(at, every, nil)
}

// tickingTo is ticking for a clock with somewhere to be: once done reports
// the instant it was handed as the one it was waiting for, the clock stops
// re-arming and the view goes idle. A countdown uses this so a card whose
// event has started does not keep waking the app every second to redraw
// the same words; a wall clock passes no done and keeps walking.
func tickingTo(at time.Time, every time.Duration, done func(time.Time) bool) *ui.Signal[time.Time] {
	c := ui.Current()
	sig := ui.NewSignal(at)
	// The seed comes from the host but the window keeps its own clock, so
	// the two differ by however long ago the host's instant was - in a test,
	// by decades, since a Tester's clock starts after the Unix epoch.
	// Carrying the gap through every tick is what keeps a wall clock from
	// jumping back to the window's start the first time it moves.
	offset := at.Sub(c.Now())
	var cancel func()
	// Declared before the body so the callback can re-arm itself; c.After only runs
	// once, so a clock that keeps walking schedules the next step from within the last.
	var wait func(time.Duration)
	wait = func(d time.Duration) {
		cancel = c.After(d, func() {
			now := c.Now().Add(offset)
			sig.Set(now)
			if done == nil || !done(now) {
				wait(every)
			}
		})
	}
	// A clock that is already where it was going arms nothing: a card for an
	// event
	// that has started does not wake the app to find the same second again.
	if done == nil || !done(at) {
		wait(every - time.Duration(at.UnixNano()%int64(every)))
	}
	ui.OnCleanup(func() {
		if cancel != nil {
			cancel()
		}
	})
	return sig
}

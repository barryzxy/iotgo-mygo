package schedule

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWeekViewColumns(t *testing.T) {
	selected := ""
	tt := ui.NewTester(padded(func() { WeekView(testDays(), []Event{testEvent()}, &selected, WeekViewOptions{}) }), 700, 600)
	settles(t, tt)
	r, ok := tt.Find("Design review")
	if !ok || r.X < 300 {
		t.Errorf("event fills row instead of Friday column: %v", r)
	}
}

func TestWeekViewTimezone(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	days := testDays()
	for i := range days {
		days[i] = time.Date(2026, 10, 19+i, 0, 0, 0, 0, zone)
	}
	event := testEvent()
	event.Start = time.Date(2026, 10, 24, 2, 0, 0, 0, time.UTC)
	event.End = event.Start.Add(time.Hour)
	selected := ""
	tt := ui.NewTester(padded(func() { WeekView(days, []Event{event}, &selected, WeekViewOptions{}) }), 700, 600)
	settles(t, tt)
	r, ok := tt.Find("Design review")
	if !ok || r.X < 300 || r.X > 450 {
		t.Errorf("event is not in New York Friday: %v", r)
	}
}

func TestEventBlockReset(t *testing.T) {
	event := testEvent()
	tt := ui.NewTester(padded(func() { EventBlock(&event) }), 500, 300)
	settles(t, tt)
	r, _ := tt.Find("Design review")
	for range 2 {
		x, y := r.X+r.W/2, r.Y+r.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		tt.MoveTo(ui.Point{X: x, Y: y + 30})
		tt.Release(ui.Point{X: x, Y: y + 30})
		tt.Frame()
	}
	if event.Start.Hour() != 10 {
		t.Errorf("separate drags accumulated to %v", event.Start)
	}
}

func TestDragCreateInterval(t *testing.T) {
	start := time.Now()
	end := start
	created := false
	tt := ui.NewTester(padded(func() { DragCreate(&start, &end, &created, DragCreateOptions{}) }), 500, 250)
	settles(t, tt)
	r, _ := tt.Find("Drag to create")
	x, y := r.X+r.W/2, r.Y+10
	before := baseline()
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y + 48})
	tt.Release(ui.Point{X: x, Y: y + 48})
	tt.Frame()
	if !created || end.Sub(start) != time.Hour {
		t.Errorf("created %v interval %v", created, end.Sub(start))
	}
	cues(t, before, sound.Pop)
}

func TestDragMotion(t *testing.T) {
	event := testEvent()
	tt := ui.NewTester(padded(func() { EventBlock(&event) }), 500, 300)
	settles(t, tt)
	r, _ := tt.Find("Design review")
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + 20})
	if !tt.FrameRequested() {
		t.Error("drag has no visual motion")
	}
	tt.Release(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2 + 20})
}

func TestBookingInvalidSlot(t *testing.T) {
	day, slot, confirmed := 0, "10:00", false
	tt := ui.NewTester(padded(func() {
		Booking(testDays(), []string{"11:00"}, &day, &slot, &confirmed, BookingOptions{})
	}), 600, 350)
	settles(t, tt)
	click(t, tt, "Book")
	if confirmed {
		t.Error("unavailable slot confirmed")
	}
}

// TestBookingHostDayOutOfRange 钉的是双向桥带来的一处新输入面：轮询把宿主写的越界下标
// 也搬进了信号，而横幅那句 `days[dayBy.Peek()]` 只比过 `>= 0`，踩空就是 panic。修桥之前
// 这次写根本进不了视图，所以只有轮询装上去才可能崩——越界得算「没选中」，不是崩。
func TestBookingHostDayOutOfRange(t *testing.T) {
	day, slot, confirmed := 0, "10:00", false
	tt := ui.NewTester(padded(func() {
		Booking(testDays(), []string{"10:00"}, &day, &slot, &confirmed, BookingOptions{})
	}), 600, 350)
	settles(t, tt)
	day = 99
	settles(t, tt)
	tt.Frame()
	click(t, tt, "Book")
	if confirmed {
		t.Error("越界下标仍算选中，预订成功了")
	}
	for _, name := range []string{"Mon 19", "Tue 20", "Wed 21", "Thu 22", "Fri 23", "Sat 24", "Sun 25"} {
		if tt.Checked(name) {
			t.Errorf("越界下标点亮了 %q", name)
		}
	}
}

// TestResourceRowsAxis checks the mapping from an event's hours to its place on
// a room track. It builds two windows rather than editing one room's events in
// place: the block's position is read once while building, and a plain slice
// read records no dependency, so a running view cannot see a host that rewrote
// the data underneath it. The axis is what is under test, not that.
func TestResourceRowsAxis(t *testing.T) {
	at := func(shift time.Duration) float32 {
		event := testEvent()
		event.Start = event.Start.Add(-time.Hour + shift)
		event.End = event.Start.Add(time.Hour)
		resources := []Resource{{Name: "Room A", Events: []Event{event}}}
		tt := ui.NewTester(padded(func() { ResourceRows(resources, ResourceRowsOptions{}) }), 700, 220)
		settles(t, tt)
		box, ok := tt.Find("Design review")
		if !ok {
			t.Fatalf("no event box %v hours on from 09:00", shift)
		}
		return box.X
	}
	early, late := at(0), at(6*time.Hour)
	if late <= early {
		t.Errorf("event did not move on time axis: early %v late %v", early, late)
	}
}

func TestConflictsFlagged(t *testing.T) {
	a := testEvent()
	b := a
	b.ID, b.Title = "e2", "Overlap"
	other := a
	other.ID, other.Title = "e3", "Later"
	other.Start = other.Start.Add(2 * time.Hour)
	other.End = other.Start.Add(time.Hour)
	tt := ui.NewTester(padded(func() { Conflicts([]Event{a, b, other}, ConflictsOptions{}) }), 500, 400)
	settles(t, tt)
	if !tt.HasText("Overlaps Overlap") || !tt.HasText("Overlaps Design review") {
		t.Errorf("conflicting events not flagged: %q", tt.Texts())
	}
	n := 0
	for _, s := range tt.Texts() {
		if strings.HasPrefix(s, "Overlaps ") {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d events flagged, want 2", n)
	}
}

func TestYearViewWeekdays(t *testing.T) {
	tt := ui.NewTester(padded(func() { YearView(2025, YearViewOptions{}) }), 600, 500)
	settles(t, tt)
	first, _ := tt.Find("1")
	other := ui.NewTester(padded(func() { YearView(2026, YearViewOptions{}) }), 600, 500)
	second, _ := other.Find("1")
	if first.X == second.X {
		t.Errorf("weekday offsets match: %v %v", first.X, second.X)
	}
}

func TestFocusTimeValidation(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.NewTester(func() {
		ui.Box().Style(style.Height(1000))
		FocusTime([]FocusBlock{{Start: -1, End: 2}}, FocusTimeOptions{})
	}, 500, 100)
}

func TestTimesheetOverflow(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	ui.Render(func() {
		Timesheet([]float64{1e308, 1e308, 1, 1, 1, 1, 1}, TimesheetOptions{})
	}, 500, 200, 1)
}

func TestCalendarListDuplicate(t *testing.T) {
	visible := []bool{true, false}
	calendars := []Calendar{{Name: "Work", Tint: 0}, {Name: "Work", Tint: 1}}
	panics(t, `repeated calendar "Work"`, func() { CalendarList(calendars, &visible, CalendarListOptions{}) })
}

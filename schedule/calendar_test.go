package schedule

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestWeekView(t *testing.T) {
	selected := ""
	tt := ui.NewTester(padded(func() { WeekView(testDays(), []Event{testEvent()}, &selected, WeekViewOptions{}) }), 700, 600)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Design review")
	if selected != "e1" {
		t.Errorf("selected %q", selected)
	}
	cues(t, before, sound.Select)
}

func TestDayView(t *testing.T) {
	tt := ui.NewTester(padded(func() { DayView(testDays()[4], []Event{testEvent()}, DayViewOptions{}) }), 600, 500)
	settles(t, tt)
	if !tt.HasText("Design review") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestMonthView(t *testing.T) {
	selected := ""
	month := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	tt := ui.NewTester(padded(func() { MonthView(month, []Event{testEvent()}, &selected, MonthViewOptions{}) }), 700, 500)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Design review")
	if selected != "e1" {
		t.Errorf("selected %q", selected)
	}
	cues(t, before, sound.Select)
}

func TestEventCard(t *testing.T) {
	tt := ui.NewTester(padded(func() { EventCard(testEvent(), EventCardOptions{}) }), 500, 180)
	settles(t, tt)
	if !tt.HasText("Design review") || !tt.HasText("Room A") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestEventBlock(t *testing.T) {
	event := testEvent()
	tt := ui.NewTester(padded(func() { EventBlock(&event) }), 500, 250)
	settles(t, tt)
	r, ok := tt.Find("Design review")
	if !ok {
		t.Fatal("event missing")
	}
	before := baseline()
	x, y := r.X+r.W/2, r.Y+r.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(ui.Point{X: x, Y: y + 48})
	tt.Release(ui.Point{X: x, Y: y + 48})
	tt.Frame()
	if event.Start.Hour() != 11 {
		t.Errorf("start %v", event.Start)
	}
	cues(t, before, sound.Drop)
}

func TestNowLine(t *testing.T) {
	tt := ui.NewTester(padded(func() { NowLine(time.Now()) }), 500, 120)
	settles(t, tt)
	if !tt.HasText(":") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestBooking(t *testing.T) {
	day, slot, confirmed := -1, "", false
	tt := ui.NewTester(padded(func() {
		Booking(testDays(), []string{"10:00", "11:00"}, &day, &slot, &confirmed, BookingOptions{})
	}), 600, 350)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Fri 23")
	click(t, tt, "10:00")
	click(t, tt, "Book")
	if day != 4 || slot != "10:00" || !confirmed {
		t.Errorf("day %d slot %q confirmed %v", day, slot, confirmed)
	}
	cues(t, before, sound.Select, sound.Select, sound.Success)
	// 宿主从别处换选中（日历上点另一天、表单恢复上一次填的时段）：亮的那颗药丸得跟着挪。
	// 桥原本只有写回那一头，这次外写进不了信号，高亮就停在点过的那一格。
	done := tt.Checked("Fri 23")
	slotTaken := tt.Checked("10:00")
	day = 0
	slot = "11:00"
	settles(t, tt)
	tt.Frame()
	if !done || !slotTaken {
		t.Errorf("点过的那两颗该是亮的: Fri 23=%v 10:00=%v", done, slotTaken)
	}
	if !tt.Checked("Mon 19") || tt.Checked("Fri 23") || !tt.Checked("11:00") || tt.Checked("10:00") {
		t.Errorf("宿主写 day=0 slot=11:00 后: Mon 19=%v Fri 23=%v 11:00=%v 10:00=%v",
			tt.Checked("Mon 19"), tt.Checked("Fri 23"), tt.Checked("11:00"), tt.Checked("10:00"))
	}
	// 横幅跟着 confirmed 走：宿主撤销预订要收起，重新置真要再挂回来，
	// 且挂回来那一刻读的是外写进去的那天那时段。
	if !tt.HasText("Booked for Fri 23 at 10:00") {
		t.Errorf("点完 Book 之后没有横幅: %q", tt.Texts())
	}
	confirmed = false
	settles(t, tt)
	tt.Frame()
	if tt.HasText("Booked for") {
		t.Errorf("宿主写 confirmed=false 后横幅还在: %q", tt.Texts())
	}
	confirmed = true
	settles(t, tt)
	tt.Frame()
	if !tt.HasText("Booked for Mon 19 at 11:00") {
		t.Errorf("宿主写 confirmed=true 后: %q", tt.Texts())
	}
}

func TestAvailability(t *testing.T) {
	cells := []bool{true, false}
	selected := []bool{false, false}
	tt := ui.NewTester(padded(func() { Availability(&cells, &selected, AvailabilityOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Free")
	if !selected[0] {
		t.Errorf("selected %v", selected)
	}
	cues(t, before, sound.Toggle)
	// 宿主从别处取消勾选（一键清空、撤销那次选择）：格子的对勾得跟着收。
	// ptrFlag 只有写回那一头，镜像听不见这次就地改，对勾就停在点出来的那个真值上。
	picked := tt.Checked("Free")
	selected[0] = false
	settles(t, tt)
	tt.Frame()
	if !picked || tt.Checked("Free") {
		t.Errorf("宿主写 selected[0]=false 后: 点过=%v 现在=%v", picked, tt.Checked("Free"))
	}
}

func TestMeetingCard(t *testing.T) {
	joined := false
	tt := ui.NewTester(padded(func() {
		MeetingCard("Review", time.Now(), []string{"Ana", "Kai"}, &joined, MeetingCardOptions{})
	}), 500, 250)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Join")
	if !joined {
		t.Error("meeting not joined")
	}
	cues(t, before, sound.Tap)
}

func TestAttendees(t *testing.T) {
	people := []Attendee{{Name: "Ana Lima", Response: Yes}, {Name: "Kai Moreno", Response: Maybe}}
	tt := ui.NewTester(padded(func() { Attendees(people, AttendeesOptions{}) }), 500, 260)
	settles(t, tt)
	if !tt.HasText("Going") || !tt.HasText("Maybe") || !tt.HasText("1 going") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestRSVP(t *testing.T) {
	response := RSVPNone
	tt := ui.NewTester(padded(func() { RSVP(&response, RSVPOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Yes")
	if response != Yes {
		t.Errorf("response %v", response)
	}
	cues(t, before, sound.Select)
	// 宿主从别处改答案（邀请同步过来的、别人代答的）：亮的那颗得换。RSVPResponse
	// 是本包自定义的可比较类型，走的正是 ptrState 那条通用镜像。
	yes := tt.Checked("Yes")
	response = No
	settles(t, tt)
	tt.Frame()
	if !yes || !tt.Checked("No") || tt.Checked("Yes") {
		t.Errorf("宿主写 response=No 后: 点过的 Yes=%v 现在的 No=%v", yes, tt.Checked("No"))
	}
}

func TestReminder(t *testing.T) {
	choice := ""
	tt := ui.NewTester(padded(func() { Reminder(&choice, []string{"10m", "1h"}, ReminderOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "10m")
	if choice != "10m" {
		t.Errorf("choice %q", choice)
	}
	cues(t, before, sound.Select)
	// 宿主从别处换档（设置同步下来的默认值）：亮的药丸与卡头的图样都得跟。
	ten := tt.Checked("10m")
	choice = "1h"
	settles(t, tt)
	tt.Frame()
	if !ten || !tt.Checked("1h") || tt.Checked("10m") {
		t.Errorf("宿主写 choice=1h 后: 点过的 10m=%v 现在的 1h=%v", ten, tt.Checked("1h"))
	}
}

func TestUpcoming(t *testing.T) {
	tt := ui.NewTester(padded(func() { Upcoming([]Event{testEvent()}, UpcomingOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Design review") {
		t.Errorf("texts %q", tt.Texts())
	}
}

func TestCalendarList(t *testing.T) {
	visible := []bool{true}
	calendars := []Calendar{{Name: "Work", Tint: 0}}
	tt := ui.NewTester(padded(func() { CalendarList(calendars, &visible, CalendarListOptions{}) }), 500, 180)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Work")
	if visible[0] {
		t.Errorf("visible %v", visible)
	}
	cues(t, before, sound.Toggle)
	if tt.HasText("1 of 1") {
		t.Errorf("点掉之后卡头还数着全开: %q", tt.Texts())
	}
	// 宿主从别处把这本重新打开（同步下来的可见性、撤销那次勾选）：行首对勾与
	// 卡头的计数都得回来。
	visible[0] = true
	settles(t, tt)
	tt.Frame()
	if !tt.Checked("Work") || !tt.HasText("1 of 1") {
		t.Errorf("宿主写 visible[0]=true 后: Work=%v %q", tt.Checked("Work"), tt.Texts())
	}
}

func TestResourceRows(t *testing.T) {
	resources := []Resource{{Name: "Room A", Events: []Event{testEvent()}}}
	tt := ui.NewTester(padded(func() { ResourceRows(resources, ResourceRowsOptions{}) }), 500, 220)
	settles(t, tt)
	if !tt.HasText("Room A") || !tt.HasText("Design review") {
		t.Errorf("texts %q", tt.Texts())
	}
}

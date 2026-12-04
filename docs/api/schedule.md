# schedule

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Attendees(c *ui.Context, people []Attendee; o AttendeesOptions)`

Attendees shows avatars with responses.

### `Availability(c *ui.Context, cells *[]bool; selected *[]bool; o AvailabilityOptions)`

Availability picks free cells; busy ones stay shut; cue Toggle.

### `Booking(c *ui.Context, days []time.Time; slots []string; day *int; slot *string; confirmed *bool; o BookingOptions)`

Booking chooses day and slot then confirms; cue Success.

### `CalendarList(c *ui.Context, calendars []Calendar; visible *[]bool; o CalendarListOptions)`

CalendarList toggles calendar colors; cue Toggle.

### `Classes(c *ui.Context, classes []ClassSession; o ClassesOptions)`

Classes shows a weekly class timetable, one column per day.

### `Conflicts(c *ui.Context, events []Event; o ConflictsOptions)`

Conflicts flags overlapping events.

### `DayView(c *ui.Context, day time.Time; events []Event; o DayViewOptions)`

DayView shows hours with events and a moving now line.

### `DragCreate(c *ui.Context, start *time.Time; end *time.Time; created *bool; o DragCreateOptions)`

DragCreate drags over hours to create an event; cue Pop.

### `EventBlock(c *ui.Context, event *Event)`

EventBlock drags a duration block; cue Drop.

### `EventCard(c *ui.Context, event Event; o EventCardOptions)`

EventCard shows title, time, place, and a color bar.

### `FocusTime(c *ui.Context, blocks []FocusBlock; o FocusTimeOptions)`

FocusTime shows focus blocks in a day bar.

### `Itinerary(c *ui.Context, days []TripDay)`

Itinerary shows trip days with stops on a rail.

### `MeetingCard(c *ui.Context, title string; when time.Time; attendees []string; joined *bool; o MeetingCardOptions)`

MeetingCard shows a meeting with join and attendees; cue Tap.

### `MonthView(c *ui.Context, month time.Time; events []Event; selected *string; o MonthViewOptions)`

MonthView shows month cells with event chips; cue Select.

### `NextEvent(c *ui.Context, event Event; o NextEventOptions)`

NextEvent shows the next event with countdown.

### `NowLine(c *ui.Context, now time.Time)`

NowLine shows a line at the current time.

### `QuickEvent(c *ui.Context, title *string; created *bool; o QuickEventOptions)`

QuickEvent enters a one-line event; cue Pop.

### `RSVP(c *ui.Context, response *RSVPResponse; o RSVPOptions)`

RSVP selects yes, maybe, or no; cue Select.

### `Reminder(c *ui.Context, choice *string; options []string; o ReminderOptions)`

Reminder selects remind-me options; cue Select.

### `ResourceRows(c *ui.Context, resources []Resource; o ResourceRowsOptions)`

ResourceRows shows rooms as rows on a time axis.

### `ScheduleSend(c *ui.Context, choice *time.Time; options []time.Time; o ScheduleSendOptions)`

ScheduleSend selects send-later choices; cue Select.

### `Shifts(c *ui.Context, shifts []Shift; o ShiftsOptions)`

Shifts shows staff shifts grouped by day.

### `SlotCalendar(c *ui.Context, days []SlotDay; picked *int; o SlotCalendarOptions)`

SlotCalendar picks a date with free slots; cue Select.

### `TimeOff(c *ui.Context, requests []TimeOffRequest; o TimeOffOptions)`

TimeOff shows requests with status.

### `Timesheet(c *ui.Context, hours []float64; o TimesheetOptions)`

Timesheet shows hours per day and total.

### `Upcoming(c *ui.Context, events []Event; o UpcomingOptions)`

Upcoming shows the next events, grouped by day.

### `Waitlist(c *ui.Context, position int; o WaitlistOptions)`

Waitlist shows a position with rolling digits.

### `WeekView(c *ui.Context, days []time.Time; events []Event; selected *string; o WeekViewOptions)`

WeekView shows days with hours and event blocks; cue Select.

### `YearView(c *ui.Context, year int; o YearViewOptions)`

YearView shows twelve mini months; today is ringed.

### `ZoneCompare(c *ui.Context, hour int; zones []Zone; o ZoneCompareOptions)`

ZoneCompare shows one UTC hour across zones, with work hours.

## 类型

### `type Attendee { Name string; Response RSVPResponse }`

### `type AttendeesOptions { Title, Going, Yes, Maybe, No, Waiting string }`

### `type AvailabilityOptions { Free, Busy, Mine string; Days, Hours []string }`

### `type BookingOptions { Title, Confirm, DayFormat, Done string }`

### `type Calendar { Name string; Tint int }`

### `type CalendarListOptions { Title, Shown string }`

### `type ClassSession { Name, Day, Start, End, Room string }`

### `type ClassesOptions { Days []string }`

### `type ConflictsOptions { Title, Format, One, Clear, With string }`

### `type DayViewOptions { Now time.Time; Format, Count, One string }`

### `type DragCreateOptions { Label string }`

### `type Event { ID, Title, Place string; Start, End time.Time; Tint int }`

### `type EventCardOptions { DateFormat string }`

### `type FocusBlock { Start, End float64 }`

### `type FocusTimeOptions { Title, Total string }`

### `type MeetingCardOptions { Join, Joined, DateFormat, People string }`

### `type MonthViewOptions { Format, More string; Weekdays [7]string; Now time.Time }`

### `type NextEventOptions { Label, In, Started, DateFormat string }`

### `type QuickEventOptions { Placeholder, Create, Hint, Added string }`

### `type RSVPOptions { Prompt, Yes, Maybe, No string }`

### `type RSVPResponse { uint8 }`

### `type ReminderOptions { Label string }`

### `type Resource { Name string; Events []Event }`

### `type ResourceRowsOptions { Title string; From, To int }`

### `type ScheduleSendOptions { Label, DateFormat string }`

### `type Shift { Name, Role, Day, Start, End string }`

### `type ShiftsOptions { Title string }`

### `type SlotCalendarOptions { Full, Left, One string }`

### `type SlotDay { Date string; Available int }`

### `type Stop { Time, Title, Place, Icon string }`

### `type TimeOffOptions { Title, Waiting, Pending, Approved, Declined string }`

### `type TimeOffRequest { Name, Kind, Range string; Status TimeOffStatus }`

### `type TimeOffStatus { uint8 }`

### `type TimesheetOptions { Title, Total string; Days [7]string; Target float64 }`

### `type TripDay { Label, Date string; Stops []Stop }`

### `type UpcomingOptions { Title, DayFormat, Empty string }`

### `type WaitlistOptions { Label, Place, Of, Ahead, Next string; Total int }`

### `type WeekViewOptions { DayFormat string; Now time.Time }`

### `type YearViewOptions { Weekdays [7]string; Months [12]string; Now time.Time }`

### `type Zone { Name string; Offset int }`

### `type ZoneCompareOptions { Next, Prev string }`

## 常量

### `Approved `

### `Declined `

### `Maybe `

### `No `

### `Pending TimeOffStatus`

### `RSVPNone RSVPResponse`

### `Yes `


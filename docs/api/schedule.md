# schedule

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Attendees(people []Attendee; o AttendeesOptions) ui.Element`

Attendees shows avatars with responses.

### `Availability(cells *[]bool; selected *[]bool; o AvailabilityOptions) ui.Element`

Availability picks free cells; busy ones stay shut; cue Toggle.

### `Booking(days []time.Time; slots []string; day *int; slot *string; confirmed *bool; o BookingOptions) ui.Element`

Booking chooses day and slot then confirms; cue Success.

### `CalendarList(calendars []Calendar; visible *[]bool; o CalendarListOptions) ui.Element`

CalendarList toggles calendar colors; cue Toggle.

### `Classes(classes []ClassSession; o ClassesOptions) ui.Element`

Classes shows a weekly class timetable, one column per day.

### `Conflicts(events []Event; o ConflictsOptions) ui.Element`

Conflicts flags overlapping events.

### `DayView(day time.Time; events []Event; o DayViewOptions) ui.Element`

DayView shows hours with events and a moving now line.

### `DragCreate(start *time.Time; end *time.Time; created *bool; o DragCreateOptions) ui.Element`

DragCreate drags over hours to create an event; cue Pop.

### `EventBlock(event *Event) ui.Element`

EventBlock drags a duration block; cue Drop.

### `EventCard(event Event; o EventCardOptions) ui.Element`

EventCard shows title, time, place, and a color bar.

### `FocusTime(blocks []FocusBlock; o FocusTimeOptions) ui.Element`

FocusTime shows focus blocks in a day bar.

### `Itinerary(days []TripDay) ui.Element`

Itinerary shows trip days with stops on a rail.

### `MeetingCard(title string; when time.Time; attendees []string; joined *bool; o MeetingCardOptions) ui.Element`

MeetingCard shows a meeting with join and attendees; cue Tap.

### `MonthView(month time.Time; events []Event; selected *string; o MonthViewOptions) ui.Element`

MonthView shows month cells with event chips; cue Select.

### `NextEvent(event Event; o NextEventOptions) ui.Element`

NextEvent shows the next event with countdown.

### `NowLine(now time.Time) ui.Element`

NowLine shows a line at the current time.

### `QuickEvent(title *string; created *bool; o QuickEventOptions) ui.Element`

QuickEvent enters a one-line event; cue Pop.

### `RSVP(response *RSVPResponse; o RSVPOptions) ui.Element`

RSVP selects yes, maybe, or no; cue Select.

### `Reminder(choice *string; options []string; o ReminderOptions) ui.Element`

Reminder selects remind-me options; cue Select.

### `ResourceRows(resources []Resource; o ResourceRowsOptions) ui.Element`

ResourceRows shows rooms as rows on a time axis.

### `ScheduleSend(choice *time.Time; options []time.Time; o ScheduleSendOptions) ui.Element`

ScheduleSend selects send-later choices; cue Select.

### `Shifts(shifts []Shift; o ShiftsOptions) ui.Element`

Shifts shows staff shifts grouped by day.

### `SlotCalendar(days []SlotDay; picked *int; o SlotCalendarOptions) ui.Element`

SlotCalendar picks a date with free slots; cue Select.

### `TimeOff(requests []TimeOffRequest; o TimeOffOptions) ui.Element`

TimeOff shows requests with status.

### `Timesheet(hours []float64; o TimesheetOptions) ui.Element`

Timesheet shows hours per day and total.

### `Upcoming(events []Event; o UpcomingOptions) ui.Element`

Upcoming shows the next events, grouped by day.

### `Waitlist(position int; o WaitlistOptions) ui.Element`

Waitlist shows a position with rolling digits.

### `WeekView(days []time.Time; events []Event; selected *string; o WeekViewOptions) ui.Element`

WeekView shows days with hours and event blocks; cue Select.

### `YearView(year int; o YearViewOptions) ui.Element`

YearView shows twelve mini months; today is ringed.

### `ZoneCompare(hour int; zones []Zone; o ZoneCompareOptions) ui.Element`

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


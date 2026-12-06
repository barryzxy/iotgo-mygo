# datetime

> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。

## 组件

### `Age(c *ui.Context, birth time.Time; o AgeOptions)`

Age counts whole years since birth; digits roll.

### `Agenda(c *ui.Context, label string; events []Event; picked *int; o AgendaOptions)`

Agenda lists events under their days; a click picks one.

### `AlarmRow(c *ui.Context, label string; at time.Time; days *[7]bool; on *bool; o AlarmRowOptions)`

AlarmRow shows time, days and a switch; off dims it.

### `AnalogClock(c *ui.Context, o AnalogClockOptions)`

AnalogClock shows the time with sweeping hands.

### `BirthdayPicker(c *ui.Context, label string; date *time.Time; o BirthdayPickerOptions)`

BirthdayPicker is day, month and year selects.

### `BusinessHours(c *ui.Context, label string; week *[7]Hours; o BusinessHoursOptions)`

BusinessHours sets open and close times for each weekday.

### `Calendar(c *ui.Context, date *time.Time; o CalendarOptions)`

Calendar picks a day; months slide as they change.

### `CalendarHeat(c *ui.Context, label string; from time.Time; counts []int; o CalendarHeatOptions)`

CalendarHeat shades day cells by count, one column per week.

### `Countdown(c *ui.Context, total time.Duration; o CountdownOptions)`

Countdown runs a ring down to zero, then cues Warning.

### `CronField(c *ui.Context, label string; fields *[5]string; o CronFieldOptions)`

CronField edits five cron fields and summarizes them.

### `DateBadge(c *ui.Context, day time.Time)`

DateBadge shows month over day on a leaf that flips.

### `DateInput(c *ui.Context, label string; date *time.Time)`

DateInput is a field opening MyGo's calendar; it rises in.

### `DateNav(c *ui.Context, day *time.Time; o DateNavOptions)`

DateNav steps a date back, to today, or forward.

### `DatePill(c *ui.Context, day time.Time)`

DatePill shows a weekday and day; changes cross-fade.

### `DateRangePicker(c *ui.Context, label string; start *time.Time; end *time.Time; o DateRangePickerOptions)`

DateRangePicker is a field opening a range calendar popover.

### `DateTimePicker(c *ui.Context, label string; at *time.Time; o DateTimePickerOptions)`

DateTimePicker edits one moment's date and time; it rises in.

### `DateWheel(c *ui.Context, label string; date *time.Time; o DateWheelOptions)`

DateWheel is day, month and year wheels that snap.

### `DayProgress(c *ui.Context, label string; o DayProgressOptions)`

DayProgress fills a bar with the day elapsed.

### `DeadlineBadge(c *ui.Context, due time.Time; o DeadlineBadgeOptions)`

DeadlineBadge says how far off due is; overdue pulses.

### `DigitalClock(c *ui.Context, o DigitalClockOptions)`

DigitalClock rolls its digits; the colon blinks each second.

### `DueChip(c *ui.Context, due time.Time; o DueChipOptions)`

DueChip shows a due date tinted by its nearness.

### `DurationPicker(c *ui.Context, label string; d *time.Duration; o DurationPickerOptions)`

DurationPicker sets hours and minutes with two steppers.

### `FiscalYear(c *ui.Context, label string; start time.Time; o FiscalYearOptions)`

FiscalYear fills four quarter bars by the time elapsed.

### `HolidayList(c *ui.Context, label string; holidays []Holiday; o HolidayListOptions)`

HolidayList lists dated rows; today's row is marked.

### `MiniCalendar(c *ui.Context, date *time.Time; marks []time.Time; o MiniCalendarOptions)`

MiniCalendar is a compact month; marked days carry a dot.

### `MonthPicker(c *ui.Context, date *time.Time; o MonthPickerOptions)`

MonthPicker picks a month from a year's twelve.

### `MoonPhase(c *ui.Context, day time.Time; o MoonPhaseOptions)`

MoonPhase draws the moon as lit on day.

### `MultiMonth(c *ui.Context, date *time.Time; o MultiMonthOptions)`

MultiMonth picks a day from two months side by side.

### `Pomodoro(c *ui.Context, o PomodoroOptions)`

Pomodoro alternates work and break; each switch cues Notify.

### `PresetRange(c *ui.Context, label string; start *time.Time; end *time.Time; o PresetRangeOptions)`

PresetRange picks a preset range, or custom dates.

### `QuarterPicker(c *ui.Context, date *time.Time; o QuarterPickerOptions)`

QuarterPicker picks a quarter; *date becomes its first day.

### `RangeCalendar(c *ui.Context, start *time.Time; end *time.Time; o RangeCalendarOptions)`

RangeCalendar picks start then end, previewing the range.

### `Recurrence(c *ui.Context, label string; rule *Rule; o RecurrenceOptions)`

Recurrence edits a repeat rule and summarizes it.

### `RelativeDate(c *ui.Context, label string; date *time.Time; o RelativeDateOptions)`

RelativeDate picks "in N days" chips and shows the date.

### `Stopwatch(c *ui.Context, o StopwatchOptions)`

Stopwatch counts up with start, lap and reset.

### `SunArc(c *ui.Context, sunrise time.Time; sunset time.Time)`

SunArc moves the sun along an arc, sunrise to sunset.

### `TimeAgo(c *ui.Context, at time.Time; o TimeAgoOptions)`

TimeAgo says how long ago at was, updating on time.

### `TimeInput(c *ui.Context, label string; at *time.Time; o TimeInputOptions)`

TimeInput is TimePicker under MyGo's native name; both stay in sync.

### `TimePicker(c *ui.Context, label string; at *time.Time; o TimePickerOptions)`

TimePicker turns hour and minute wheels in the region's cycle.

### `TimeRangeSlider(c *ui.Context, label string; from *time.Duration; to *time.Duration; o TimeRangeSliderOptions)`

TimeRangeSlider is two thumbs over one day.

### `TimeSlots(c *ui.Context, label string; slots []time.Time; taken []time.Time; selected *time.Time)`

TimeSlots picks one of a day's slots; taken ones dim.

### `WeekPicker(c *ui.Context, week *time.Time; o WeekPickerOptions)`

WeekPicker picks a whole week; *week becomes its first day.

### `WeekStrip(c *ui.Context, label string; day *time.Time)`

WeekStrip picks a day in its week; the mark slides.

### `WorldClock(c *ui.Context, zones []Zone; o WorldClockOptions)`

WorldClock lists zones with their local times and offsets.

### `YearPicker(c *ui.Context, date *time.Time; o YearPickerOptions)`

YearPicker picks a year from a decade; decades slide.

### `ZoneSelect(c *ui.Context, label string; zone *string; o ZoneSelectOptions)`

ZoneSelect picks a time zone from a filtered list.

## 类型

### `type AgeOptions { Unit string (Unit follows the number; "years" when empty.) }`

### `type AgendaOptions { Empty string (Empty shows when there are no events.) }`

### `type AlarmRowOptions { Days choice.DayTogglesOptions (Days names the day toggles.) }`

### `type AnalogClockOptions { Location *time.Location (Location is the zone shown; local time when nil.); Size float32 (Size is the face's width; 40 spaces when zero.) }`

### `type BirthdayPickerOptions { Years int (Years counts back from this year; 120 when zero.); Day, Month, Year string (Day, Month and Year name the three selects.) }`

### `type BusinessHoursOptions { Closed, From, To string (Closed shows on closed days; From and To name inputs.) }`

### `type CalendarHeatOptions { Caption string (Caption formats a hovered day's count and date.) }`

### `type CalendarOptions { Previous, Next string (Previous and Next name the month buttons.) }`

### `type CountdownOptions { Start, Pause, Reset string (Start, Pause and Reset are button copy.) }`

### `type CronFieldOptions { Names [5]string (Names label the five fields, minute first.); Every, Invalid string (Every summarizes all stars; Invalid formats a bad field.) }`

### `type DateNavOptions { Unit Unit (Unit is one step's size; a day when zero.); Previous, Next, Today string (Previous, Next and Today are button copy.) }`

### `type DateRangePickerOptions { Calendar RangeCalendarOptions (Calendar names its month buttons.) }`

### `type DateTimePickerOptions { Date, Time string (Date and Time name the two inputs.) }`

### `type DateWheelOptions { First, Last int (First and Last bound the years; 100 back, 10 ahead.); Day, Month, Year string (Day, Month and Year name the three wheels.) }`

### `type DayProgressOptions { Format string (Format writes the elapsed percent; "%s of the day".) }`

### `type DeadlineBadgeOptions { Overdue, Today, Later string (Overdue and Today are copy; Later formats days left.) }`

### `type DigitalClockOptions { Location *time.Location (Location is the zone shown; local time when nil.); Seconds bool (Seconds adds a seconds field.) }`

### `type DueChipOptions { Soon int (Soon is the days ahead that warn; 2 when zero.) }`

### `type DurationPickerOptions { MaxHours, Step int (MaxHours caps hours, 23 when zero; Step steps minutes, 5.); Hours, Minutes, HourFormat, MinuteFormat string (Hours and Minutes name the steppers; the formats write them.) }`

### `type Event { Title string; Start, End time.Time }`

### `type FiscalYearOptions { Quarters [4]string (Quarters name the four quarters.) }`

### `type Holiday { Name string; Date time.Time }`

### `type HolidayListOptions { Today string (Today marks the row dated today.) }`

### `type Hours { Open bool; From, To time.Duration }`

### `type MiniCalendarOptions { Previous, Next string (Previous and Next name the month buttons.) }`

### `type MonthPickerOptions { Previous, Next string (Previous and Next name the year buttons.) }`

### `type MoonPhaseOptions { Names [8]string (Names name the eight phases from new moon.) }`

### `type MultiMonthOptions { Previous, Next string (Previous and Next name the month buttons.) }`

### `type PomodoroOptions { Work, Break time.Duration (Work and Break default to 25 and 5 minutes.); Focus, Rest, Start, Pause string (Phase names and button copy.) }`

### `type Preset { Label string; Days int }`

### `type PresetRangeOptions { Presets []Preset (Presets default to today, 7 days and 30 days.); Custom, From, To string (Custom, From and To label the custom choice.) }`

### `type QuarterPickerOptions { Previous, Next, Format string (Previous and Next name the year buttons; Format writes "Q%d".) }`

### `type RangeCalendarOptions { Previous, Next string (Previous and Next name the month buttons.) }`

### `type RecurrenceOptions { Units [4]string (Units name the units in the select.); One, Many [4]string (One summarizes a single unit; Many formats a count.); On string (On joins a summary and its weekdays.); Interval, Unit, Days string (Interval, Unit and Days name the three controls.) }`

### `type Relative { Label string; Days int }`

### `type RelativeDateOptions { Choices []Relative (Choices default to today through next week.) }`

### `type Rule { Every int; Unit Unit; Days [7]bool (Days are weekdays, Sunday first.) }`

### `type StopwatchOptions { Start, Stop, Lap, Reset string (Button copy; Lap formats the lap number in.) }`

### `type TimeAgoOptions { Now, Minutes, Hours, Days string (Now covers under a minute; Minutes, Hours, Days format counts.) }`

### `type TimeInputOptions { TimePickerOptions }`

### `type TimePickerOptions { Step int (Step is minutes between choices, dividing 60; 5 when zero.); Hours, Minutes, Period string (Hours, Minutes and Period name the wheels.) }`

### `type TimeRangeSliderOptions { Step time.Duration (Step divides a day; 30 minutes when zero.) }`

### `type Unit { int }`

### `type WeekPickerOptions { Previous, Next string (Previous and Next name the month buttons.) }`

### `type WorldClockOptions { Same, Ahead, Behind string (Same, Ahead and Behind describe offsets; two take hours.) }`

### `type YearPickerOptions { Previous, Next string (Previous and Next name the decade buttons.) }`

### `type Zone { Name string; Location *time.Location }`

### `type ZoneSelectOptions { Zones []string (Zones are the choices; common IANA zones when nil.); Search choice.SearchDropdownOptions (Search tunes the filter's copy.) }`

## 常量

### `UnitDay Unit`

### `UnitMonth `

### `UnitWeek `

### `UnitYear `


package datetime

import (
	"fmt"
	"slices"
	"strings"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Unit is a step of calendar time.
type Unit int

// Units of calendar time.
const (
	UnitDay Unit = iota
	UnitWeek
	UnitMonth
	UnitYear
)

// Rule repeats every Every units, on Days for weeks.
type Rule struct {
	Every int
	Unit  Unit
	// Days are weekdays, Sunday first.
	Days [7]bool
}

// RecurrenceOptions tune a Recurrence.
type RecurrenceOptions struct {
	// Units name the units in the select.
	Units [4]string
	// One summarizes a single unit; Many formats a count.
	One, Many [4]string
	// On joins a summary and its weekdays.
	On string
	// Interval, Unit and Days name the three controls.
	Interval, Unit, Days string
}

// Recurrence edits a repeat rule and summarizes it.
func Recurrence(label string, rule *Rule, o RecurrenceOptions) ui.Element {
	c := ui.Current()
	if label == "" || rule == nil || rule.Every < 1 || rule.Every > 99 || rule.Unit < UnitDay || rule.Unit > UnitYear {
		panic("datetime: Recurrence needs a label and a rule of 1 to 99 known units")
	}
	if o.Units == ([4]string{}) {
		o.Units = [4]string{"Days", "Weeks", "Months", "Years"}
	}
	if o.One == ([4]string{}) {
		o.One = [4]string{"Every day", "Every week", "Every month", "Every year"}
	}
	if o.Many == ([4]string{}) {
		o.Many = [4]string{"Every %d days", "Every %d weeks", "Every %d months", "Every %d years"}
	}
	def(&o.On, "%s on %s")
	def(&o.Interval, "Interval")
	def(&o.Unit, "Unit")
	def(&o.Days, "Days")
	t := ui.Untrack(c.Theme)
	loc := locale()
	first := int(c.Region().Peek().FirstWeekday)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Gap(t.Space(3))).Label(label)
	// 三个控件各写宿主的一格，概要读信号重写；视图只装配一轮。
	every := ui.NewSignal(float64(rule.Every))
	unit := ui.NewSignal(int(rule.Unit))
	days := ui.NewSignal(rule.Days)
	// 控件仍收指针：本地值即镜像，OnChange 时把宿主和信号一起更新。通报来的时候
	// 控件刚写完自己的信号，本地镜像还是上一档，所以这活推到下一拍再做，
	// 和 data/density_switch 同一口径。
	count, name, week := float64(rule.Every), o.Units[rule.Unit], rule.Days
	report := func() {
		ui.Current().After(0, func() {
			rule.Every = int(count)
			rule.Unit = Unit(slices.Index(o.Units[:], name))
			rule.Days = week
			every.Set(count)
			unit.Set(int(rule.Unit))
			days.Set(week)
			root.SetChanged()
			kit.Log("Recurrence", "changed", "every", rule.Every, "unit", int(rule.Unit))
		})
	}
	return kit.Arrive(root, style.Transform{Y: 4}, 0).Children(func() {
		ui.Row().Style(style.Gap(t.Space(2)), style.Align(style.Center)).Children(func() {
			choice.Stepper(o.Interval, &count, 1, 99, 1, choice.StepperOptions{}).OnChange(report)
			choice.Dropdown(o.Unit, o.Units[:], &name).OnChange(report)
		})
		// 星期只在按周重复时出现：分支随单位重建，值仍在本地镜像里。
		ui.Show(func() bool { return Unit(unit.Get()) == UnitWeek }, func() {
			ui.Box().Style(kit.Enter).Children(func() {
				choice.DayToggles(o.Days, &week, choice.DayTogglesOptions{
					Letters: i18n.Weekdays(loc, i18n.Narrow, true), Names: i18n.Weekdays(loc, i18n.Wide, true),
				}).OnChange(report)
			}).Key("days")
		})
		kit.Muted(func() string {
			return summary(Rule{Every: int(every.Get()), Unit: Unit(unit.Get()), Days: days.Get()}, o, loc, first)
		}).ContentTransition(ui.ContentTransition{})
	})
}

// summary writes a rule in words.
func summary(r Rule, o RecurrenceOptions, loc string, first int) string {
	s := o.One[r.Unit]
	if r.Every > 1 {
		s = fmt.Sprintf(o.Many[r.Unit], r.Every)
	}
	if r.Unit != UnitWeek {
		return s
	}
	names := i18n.Weekdays(loc, i18n.Abbreviated, true)
	var on []string
	for i := range 7 {
		if d := (first + i) % 7; r.Days[d] {
			on = append(on, names[d])
		}
	}
	if len(on) == 0 {
		return s
	}
	return fmt.Sprintf(o.On, s, strings.Join(on, ", "))
}

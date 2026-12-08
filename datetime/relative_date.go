package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Relative is a choice some days from today.
type Relative struct {
	Label string
	Days  int
}

// RelativeDateOptions tune a RelativeDate.
type RelativeDateOptions struct {
	// Choices default to today through next week.
	Choices []Relative
}

// RelativeDate picks "in N days" chips and shows the date.
func RelativeDate(label string, date *time.Time, o RelativeDateOptions) ui.Element {
	c := ui.Current()
	if label == "" || date == nil {
		panic("datetime: RelativeDate needs a label and a date")
	}
	if o.Choices == nil {
		o.Choices = []Relative{{"Today", 0}, {"Tomorrow", 1}, {"In 3 days", 3}, {"Next week", 7}}
	}
	for _, r := range o.Choices {
		if r.Label == "" {
			panic(fmt.Sprintf("datetime: RelativeDate choice of %d days needs a label", r.Days))
		}
	}
	t := ui.Untrack(c.Theme)
	loc := locale()
	held := dateState(date)
	// 「今天」只在午夜改口：几个档位都挂在它上面。
	today := waking(func(now time.Time) time.Duration { return tomorrow(now).Sub(now) })
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup).Label(label)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1.5))).Children(func() {
			for _, r := range o.Choices {
				// 选中与否每次重算：宿主那格和今天一起读，过了午夜档位自己换。
				on := func() bool { return sameDay(today.Get().AddDate(0, 0, r.Days), held.Get()) }
				chip := kit.Press(ui.ButtonBase().Label(r.Label).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).Checked(on)
				chip.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					if on() {
						return s.Palette.Accent
					}
					return s.Palette.Surface
				}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
					if on() {
						return s.Palette.AccentText
					}
					return s.Palette.Text
				}, ui.Snappy).Get)).Children(func() { ui.Text(r.Label) })
				chip.OnClick(func() {
					held.Set(onDay(today.Peek().AddDate(0, 0, r.Days), held.Peek()))
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RelativeDate", "picked", "days", r.Days)
				})
			}
		})
		kit.Muted(func() string {
			return i18n.FormatDate(loc, held.Get(), i18n.DateOptions{Skeleton: "yMMMEd"})
		}).ContentTransition(ui.ContentTransition{})
	})
}

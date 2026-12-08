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
	t := c.Theme()
	today := c.Now()
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup).Label(label)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(1.5))).Children(func() {
			for _, r := range o.Choices {
				day := today.AddDate(0, 0, r.Days)
				on := sameDay(day, *date)
				chip := kit.Press(ui.ButtonBase().Label(r.Label).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(999))).Checked(on)
				bg, fg := s.Palette.Surface, s.Palette.Text
				if on {
					bg, fg = s.Palette.Accent, s.Palette.AccentText
				}
				chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).
					Children(func() { ui.Text(r.Label) })
				chip.OnClick(func() {
					*date = onDay(day, *date)
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("RelativeDate", "picked", "days", r.Days)
				})
			}
		})
		kit.Muted(i18n.FormatDate(locale(), *date, i18n.DateOptions{Skeleton: "yMMMEd"})).
			ContentTransition(ui.ContentTransition{})
	})
}

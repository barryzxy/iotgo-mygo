package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Preset is the last Days days, today included.
type Preset struct {
	Label string
	Days  int
}

// PresetRangeOptions tune a PresetRange.
type PresetRangeOptions struct {
	// Presets default to today, 7 days and 30 days.
	Presets []Preset
	// Custom, From and To label the custom choice.
	Custom, From, To string
}

// PresetRange picks a preset range, or custom dates.
func PresetRange(label string, start, end *time.Time, o PresetRangeOptions) ui.Element {
	c := ui.Current()
	if label == "" || start == nil || end == nil {
		panic("datetime: PresetRange needs a label and dates")
	}
	if o.Presets == nil {
		o.Presets = []Preset{{"Today", 1}, {"7 days", 7}, {"30 days", 30}}
	}
	labels := make([]string, 0, len(o.Presets)+1)
	for _, p := range o.Presets {
		if p.Label == "" || p.Days < 1 {
			panic(fmt.Sprintf("datetime: PresetRange preset %q needs a label and a day or more", p.Label))
		}
		labels = append(labels, p.Label)
	}
	def(&o.Custom, "Custom")
	def(&o.From, "From")
	def(&o.To, "To")
	labels = append(labels, o.Custom)
	t := c.Theme()
	today := c.Now()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	custom := ui.Local(root, "custom", func() bool { return false })
	pick := len(o.Presets)
	for i, p := range o.Presets {
		if !*custom && sameDay(*end, today) && sameDay(*start, today.AddDate(0, 0, 1-p.Days)) {
			pick = i
		}
	}
	return root.Children(func() {
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		choice.Segments(label, labels, &pick).OnChange(func() {
			if *custom = pick == len(o.Presets); !*custom {
				*start, *end = onDay(today.AddDate(0, 0, 1-o.Presets[pick].Days), *start), onDay(today, *end)
			}
			root.SetChanged()
			kit.Log("PresetRange", "picked", "index", pick)
		})
		if pick == len(o.Presets) {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
			ui.Row().Key("custom").Style(s.Gap(t.Space(2))).Transition(ui.ElementTransition{Enter: &ui.Motion{Y: -t.Space(2)},
				Exit: &ui.Motion{Collapse: true}}).Children(func() {
				from := ui.DateInput(start).Label(o.From)
				to := ui.DateInput(end).Label(o.To)
				if kit.Changed(from, sound.Select) || kit.Changed(to, sound.Select) {
					if dayBefore(*end, *start) {
						*start, *end = onDay(*end, *start), onDay(*start, *end)
					}
					root.SetChanged()
					kit.Log("PresetRange", "custom")
				}
			})
		}
	})
}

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
	t := ui.Untrack(c.Theme)
	today := c.Now()
	lo, hi := dateState(start), dateState(end)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)))
	// 自定义是唯一的一个开关：预设写两端日期，自定义才展开两个框。
	custom := ui.NewSignal(false)
	pick := len(o.Presets)
	for i, p := range o.Presets {
		if sameDay(hi.Peek(), today) && sameDay(lo.Peek(), today.AddDate(0, 0, 1-p.Days)) {
			pick = i
		}
	}
	// 两头倒着挑时对调，日期照挑，钟点跟着原来那端走。
	settle := func() {
		if dayBefore(hi.Peek(), lo.Peek()) {
			a, b := hi.Peek(), lo.Peek()
			lo.Set(onDay(a, b))
			hi.Set(onDay(b, a))
		}
		root.SetChanged()
		kit.Log("PresetRange", "custom")
	}
	return root.Children(func() {
		choice.Segments(label, labels, &pick).OnChange(func() {
			// 分段控件在这一次通报之后才把选中项写进 pick，通报里读到的还是
			// 正要退场的那个下标；挑日期的活推到下一拍再做，和
			// data/density_switch 同一口径。
			c := ui.Current()
			c.After(0, func() {
				custom.Set(pick == len(o.Presets))
				if !custom.Peek() {
					lo.Set(onDay(today.AddDate(0, 0, 1-o.Presets[pick].Days), lo.Peek()))
					hi.Set(onDay(today, hi.Peek()))
				}
				root.SetChanged()
				kit.Log("PresetRange", "picked", "index", pick)
			})
		})
		ui.Show(custom.Get, func() {
			ui.Row().Key("custom").Style(s.Gap(t.Space(2)), kit.Enter).Children(func() {
				kit.Change(ui.DateInput(lo).Label(o.From), sound.Select, settle)
				kit.Change(ui.DateInput(hi).Label(o.To), sound.Select, settle)
			})
		})
	})
}

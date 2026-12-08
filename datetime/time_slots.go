package datetime

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TimeSlots picks one of a day's slots; taken ones dim.
func TimeSlots(label string, slots, taken []time.Time, selected *time.Time) ui.Element {
	c := ui.Current()
	if label == "" || len(slots) == 0 || selected == nil {
		panic("datetime: TimeSlots needs a label, slots and a selection")
	}
	busy := make([]bool, len(slots))
	for i, s := range slots {
		if slices.ContainsFunc(slots[:i], s.Equal) {
			panic(fmt.Sprintf("datetime: TimeSlots slot %d repeats an earlier one", i))
		}
		busy[i] = slices.ContainsFunc(taken, s.Equal)
	}
	for i, s := range taken {
		if !slices.ContainsFunc(slots, s.Equal) {
			panic(fmt.Sprintf("datetime: TimeSlots taken %d is not a slot", i))
		}
	}
	pick := -1
	if !selected.IsZero() {
		if pick = slices.IndexFunc(slots, selected.Equal); pick < 0 || busy[pick] {
			panic("datetime: TimeSlots selection must be a free slot")
		}
	}
	t := ui.Untrack(c.Theme)
	loc := locale()
	// 宿主那格是最终答案：点了就写回去，外面改了也回到它指的格子。
	held := dateState(selected)
	sel := ui.NewSignal(pick)
	ui.Watch(held.Get, func(v, _ time.Time) {
		if v.IsZero() {
			return
		}
		if i := slices.IndexFunc(slots, v.Equal); i >= 0 {
			sel.Set(i)
		}
	})
	// root 先声明后赋值：格子是在 RadioGroup 的构造回调里建的，那时的 root 还没到手，
	// 但处理器要到点下去之后才跑，那时它已经指向这组按钮。
	var root ui.Element
	root = ui.RadioGroup(func() {
		for i, s := range slots {
			name := i18n.FormatDate(loc, s, i18n.DateOptions{Skeleton: "jm"})
			b := ui.RadioBase(sel, i).Label(name).Disabled(busy[i]).Style(style.Padding(t.Space(1.5), t.Space(3)), style.Radius(t.Radius)).Key(i)
			bHot := kit.Hover(b)
			// 选中、悬停与占掉的三种装束都在闭包里算，读取信号才知道换没换格。
			b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
				switch {
				case i == sel.Get():
					return style.Palette.Accent
				case !busy[i] && bHot.Get():
					return style.Palette.SurfaceHover
				}
				return style.Palette.Background
			}, ui.Snappy).Get)).Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
				if i == sel.Get() {
					return style.Palette.Accent
				}
				return style.Palette.Border
			}, ui.Snappy).Get)).Style(style.TextColor(ui.AnimateColorTo(func() style.Color {
				if i == sel.Get() {
					return style.Palette.AccentText
				}
				return style.Palette.Text
			}, ui.Snappy).Get))
			kit.Press(b).Children(func() {
				text := kit.Numeric(name)
				if busy[i] {
					text.Style(style.Strikethrough(true))
				}
			})
			kit.Change(b, sound.Select, func() {
				held.Set(slots[i])
				root.SetChanged()
				kit.Log("TimeSlots", "picked", "index", i)
			})
		}
	}).Label(label).Style(style.Direction(style.Horizontal), style.Wrap(true), style.Gap(t.Space(2)))
	return root
}

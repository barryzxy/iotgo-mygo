package choice

import (
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MultiDropdown is a select of checks with a count.
func MultiDropdown(label string, options []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("MultiDropdown", label), options)
	subset(who("MultiDropdown", label), options, selected)
	if label == "" {
		panic("choice: " + who("MultiDropdown", label) + " needs a label")
	}
	t := c.Theme()
	root := ui.ButtonBase().Label(label)
	open := ui.NewSignal(false)
	rev := ui.NewSignal(0)
	root.OnClick(func() {
		open.Set(!open.Get())
	})
	trigger(root, open, 0, func() {
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			ui.Text(label).Style(s.SingleLine(true))
			count := kit.Numeric(func() string { rev.Get(); return strconv.Itoa(len(*selected)) }).Style(s.FontSize(t.Rem(0.85)), s.Padding(0, t.Space(1.5)), s.Radius(999), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText))
			k := ui.AnimateTo(func() float32 { rev.Get(); return unit(len(*selected) > 0) }, ui.Bouncy)
			count.Style(s.ScaleX(func() float32 { return k.Get() }), s.ScaleY(func() float32 { return k.Get() }), ui.LiveOpacity(func() float32 { return min(max(k.Get(), 0), 1) }))
		})
	})
	width := ui.NewSignal(root.LayoutBounds().W)
	kit.Settle(root, []float32{width.Get()}, func() []float32 {
		width.Set(root.LayoutBounds().W)
		return []float32{width.Get()}
	})
	ui.PopoverBase(root, open, func(p ui.Element) {
		panel(p).Style(s.MinWidth(func() float32 { return width.Get() }), s.Width(func() float32 { return width.Get() }))
		optionList(func() {
			for _, option := range options {
				opt := option
				state := ui.NewSignal(slices.Contains(*selected, opt))
				row := ui.CheckboxBase(state).Label(opt).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius)).Key(opt)
				rowHot := wireHover(row)
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return s.Palette.Surface.Alpha(unit(rowHot.Get()))
				}, quick).Get))
				row.Children(func() {
					box(state.Get, func() bool { return false })
					ui.Text(opt).Style(s.SingleLine(true))
				})
				kit.Change(row, sound.Toggle, func() {
					*selected = flip(*selected, opt)
					state.Set(slices.Contains(*selected, opt))
					rev.Set(rev.Get() + 1)
					root.SetChanged()
					kit.Log("MultiDropdown", "toggled", "count", len(*selected))
				})
			}
		})
	})
	return root
}
package data

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AccordionListOptions 用于配置 AccordionList。
type AccordionListOptions struct {
	// AllowCollapse 允许点击收起已展开行；nil 默认为 true。
	// 设为 false 则始终保持恰好一行展开。
	AllowCollapse *bool
}

// AccordionList 一次只展开一行的明细。
func AccordionList(label string, titles []string, open *int, detail func(i int), o AccordionListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(titles) == 0 || open == nil || detail == nil || *open < -1 || *open >= len(titles) {
		panic(fmt.Sprintf("data: AccordionList %q needs titles, an open row or -1, and a detail", label))
	}
	allowCollapse := o.AllowCollapse == nil || *o.AllowCollapse
	unique("AccordionList", label, titles)
	t := ui.Untrack(c.Theme)
	root := frame(label).Dividers(s.Rule{Width: 1, Color: s.Palette.Border})
	// 两侧都能展开行：此处点击与应用设置 *open。
	// signal 跟随字段，明细与箭头落在上次应用选中的行，
	// 而非构建时看到的那一行。
	opened := host(open)
	root.Children(func() {
		for i, title := range titles {
			on := func() bool { return opened.Get() == i }
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				b := kit.Press(ui.ButtonBase().Label(title).Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)))).Expanded(on)
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get)).Children(func() {
					ui.Text(title).Style(s.FontWeight(s.Bold), s.Grow(1))
					chevron(on)
				})
				b.OnClick(func() {
					next := i
					if on() && allowCollapse {
						next = -1
					}
					if next != opened.Get() {
						opened.Set(next)
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("AccordionList", "toggled", "index", i, "open", next >= 0)
					}
				})
				kids(on, func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(0, t.Space(3), t.Space(3), t.Space(3))).Children(func() { detail(i) })
				})
			}).Key(title)

		}
	})
	return root
}

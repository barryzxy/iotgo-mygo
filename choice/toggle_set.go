package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToggleSet is joined toggles choosing several.
func ToggleSet(label string, items []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("ToggleSet", label), items)
	subset(who("ToggleSet", label), items, selected)
	if label == "" {
		panic("choice: " + who("ToggleSet", label) + " needs a label")
	}
	t := ui.Untrack(c.Theme)
	raised := s.Palette.Background
	if t.Dark {
		raised = s.Palette.SurfacePressed
	}
	var root ui.Element
	root = ui.ToggleGroup(func() {
		for _, item := range items {
			opt := item
			state := ui.NewSignal(slices.Contains(*selected, opt))
			// 切片不能直接做 comparable 镜像；每项只接回成员资格，外写不发用户通知。
			kit.EveryTick(func() { state.Set(slices.Contains(*selected, opt)) })
			b := ui.ToggleBase(state).Label(opt).Style(s.Padding(t.Space(1), t.Space(3)), s.Radius(theme.Inner(t.Radius, t.Space(0.5)))).Key(opt)
			// 抬起的那面跟着选中变色：动画建一次，compute 里读 state，别在 Dynamic 里现造。
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if state.Get() {
					return raised
				}
				return raised.Alpha(0)
			}, quick).Get), s.Dynamic(func() s.Attr {
				if state.Get() {
					return theme.Cast(theme.LayerCard)
				}
				return s.Shadow(s.BoxShadow{})
			}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
			kit.Press(b).Children(func() { ui.Text(opt).Style(s.SingleLine(true)) })
			kit.Change(b, sound.Toggle, func() {
				*selected = flip(*selected, opt)
				root.SetChanged()
				kit.Log("ToggleSet", "toggled", "count", len(*selected))
			})
		}
	}).Label(label).Style(s.AlignSelf(s.Start))
	return root
}

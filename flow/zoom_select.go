package flow

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZoomSelectOptions 调节缩放下拉框。
type ZoomSelectOptions struct {
	// Graph 支撑 Best Fit 项；没有则省略该项。
	Graph *FlowGraph
	// Open 控制弹出层；宿主由其触发按钮切换。
	Open *ui.Signal[bool]
	// Change 在缩放级别落到相机上之后运行。
	Change func()
}

// zoomLevel 是下拉框的一项，0 表示适配图。
type zoomLevel struct {
	label string
	value float64
}

// zoomLevels 是 React Flow 的固定选项，适配合在前，与其菜单一致。
func zoomLevels() []zoomLevel {
	return []zoomLevel{
		{"Best Fit", 0}, {"50%", 0.5}, {"75%", 0.75},
		{"100%", 1}, {"150%", 1.5}, {"200%", 2},
	}
}

// ZoomSelect 是将相机固定到所选比例的下拉框。
func ZoomSelect(st *EditorState, o ZoomSelectOptions) (root ui.Element) {
	t := ui.Untrack(ui.Current().Theme)
	if o.Open == nil {
		panic("diagram: ZoomSelect needs Open")
	}
	root = panel(104).Style(s.Padding(t.Space(1)))
	root.Children(func() {
		// 收起时面板仍报告相机当前比例，宿主触发器可显示而无需读状态类型；
		// 计数变化时再说一遍：Children 只运行一次，故跟相机制部分在 Dynamic 里做。
		ui.Dynamic(func() {
			st.following()
			pct := strconv.Itoa(int(st.Zoom()*100 + 0.5))
			ui.Show(o.Open, func() {
				for _, lv := range zoomLevels() {
					item := lv
					row := pressFace(ui.ButtonBase().Style(s.Width(s.Percent(100)), s.Height(24), s.Padding(0, t.Space(2)), s.Radius(t.Radius*0.6), s.Align(s.Center), s.FontSize(11.5), s.TextColor(s.Palette.
						Text), s.Cursor(s.CursorPointer), s.Hover(s.Background(s.Palette.SurfaceHover))).Label(item.label))
					row.OnClick(func() {
						applyZoom(st, o, item)
					})
				}
			}, func() {
				ui.Text(pct+"%").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
		})
	})
	return root
}

// applyZoom 应用所选级别并关闭宿主拥有的弹出层。
func applyZoom(st *EditorState, o ZoomSelectOptions, item zoomLevel) {
	if item.value == 0 && o.Graph != nil {
		st.fit(o.Graph)
	} else if item.value > 0 {
		st.setZoom(item.value)
	} else {
		return
	}
	o.Open.Set(false)
	sound.Play(sound.Select)
	st.note("zoom", item.label, "camera pinned")
	poke(st, o.Change)
}

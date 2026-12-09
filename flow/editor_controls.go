package flow

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// EditorControlsOptions 调节浮动控制条。
type EditorControlsOptions struct {
	// Graph 供撤销、重做、适配滚动此图；nil 则隐藏它们。
	Graph *FlowGraph
	// Labels 是方按钮自名的文案，供读屏与测试。默认英文，与屏幕工具栏一致；
	// 应用翻译时传入与 Diagram 同一套，避免半中半英。
	Labels Labels
	// ZoomStep 为单次点击缩放倍率，同 React Flow 默认 1.2。
	ZoomStep float64
	// Change 在任意按钮完成相机移动后运行。
	Change func()
}

// EditorControls 是缩放、适配并滚动图的浮动条。
//
// 通过 o.Controls 与 NodeEditor 画布并列构建，点击编辑共享状态并一次 pass 重绘画布。
func EditorControls(st *EditorState, o EditorControlsOptions) (root ui.Element) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	step := o.ZoomStep
	if step <= 1 {
		step = 1.2
	}
	l := withDefaults(o.Labels)
	root = ui.Box().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Radius(t.Radius), s.Padding(t.Space(1), t.Space(1.5)), s.Shadow(s.BoxShadow{X: 0, Y: 4, Blur: 12, Spread: 0, Color: s.RGB(0, 0, 0).Alpha(0.18)}))
	root.Children(func() {
		controlBtn("\u2212", l.ZoomOut, func() {
			st.zoomBy(1 / step)
			poke(st, o.Change)
		})
		controlBtn("+", l.ZoomIn, func() {
			st.zoomBy(step)
			poke(st, o.Change)
		})
		if o.Graph != nil {
			controlBtn("\u229a", l.Fit, func() {
				st.fit(o.Graph)
				poke(st, o.Change)
			})
		}
		if o.Graph != nil && o.Graph.hist != nil {
			controlBtn("\u21a9", l.Undo, func() {
				if o.Graph.Undo() {
					st.note("undo", "", "from controls")
					poke(st, o.Change)
				}
			})
			controlBtn("\u21aa", l.Redo, func() {
				if o.Graph.Redo() {
					st.note("redo", "", "from controls")
					poke(st, o.Change)
				}
			})
		}
	})
	return root
}

// controlBtn 绘制仅编辑共享状态的一个方按钮。
//
// 字形给眼睛，tip 给读屏与测试；节点 Label 命名可访问性却不绘制：
// 只设 Label 的按钮是空方块。
func controlBtn(glyph, tip string, run func()) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	btn := pressFace(ui.ButtonBase().Style(s.Width(24), s.Height(24)).Style(s.Radius(t.Radius*0.6), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer),
		s.Hover(s.Background(s.Palette.SurfaceHover))).Label(tip).
		Tooltip(tip))
	btn.Children(func() {
		ui.Text(glyph).Style(s.TextColor(s.Palette.Text))
	})
	btn.OnClick(func() {
		sound.Play(sound.Pop)
		run()
	})
}

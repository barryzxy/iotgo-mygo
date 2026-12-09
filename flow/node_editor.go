package flow

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 编辑器尺寸（DIPs），避免漂入 options。
const (
	edNodeW    = 140.0
	edNodeH    = 48.0
	edPortR    = 6.0
	edGrabR    = 12.0
	edMapW     = 128.0
	edMapH     = 96.0
	edMinZoom  = 0.2
	edMaxZoom  = 4.0
	edEdgeStep = 16
)

// NodeEditorOptions 调节 NodeEditor。
type NodeEditorOptions struct {
	// Height 限制视图高度；0 则填满父级。
	Height float32
	// EdgeKind 为连线路由；默认直线。
	EdgeKind EdgeKind
	// Background 为画布色；零用 surface。
	Background s.Color
	// Grid 在节点下绘制格子；GridNone 保持素面。
	Grid GridKind
	// Change 在编辑落地后于 UI 线程运行。
	Change func()
	// Controls 在画布上构建浮动面板，同 React Flow Panel；经 st 共享编辑器状态。
	Controls func(st *EditorState)
}

// editState 在帧间保存相机与手势；EditorState 为浮动控件与画布共享的句柄。
type EditorState = editState

// NodeEditor 在可平移缩放的画布上绘制可编辑的 g。
func NodeEditor(label string, g *FlowGraph, o NodeEditorOptions) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("diagram: NodeEditor needs a label")
	}
	if g == nil {
		panic("diagram: NodeEditor needs a graph")
	}
	t := ui.Untrack(c.Theme)
	if o.Background.A == 0 {
		o.Background = s.Palette.Surface
	}
	if g.hist == nil {
		g.Reset(DefaultHistory)
	}
	root := ui.Column().Style(s.Width(s.Fill))
	if o.Height > 0 {
		root.Style(s.Height(o.Height))
	} else {
		root.Style(s.Width(s.Fill), s.Height(s.Fill))
	}
	// 状态属编辑器自身，创建一次：手势与面板所写经 st.edits 跟随。
	st := newEditState()
	root.Children(func() {
		// 画布与编辑器同寿，移动时重绘：每次编辑新建元素会丢指针握持，节点滑出拖拽、连线画不到终点。
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(o.Background), s.Cursor(func() s.CursorShape { return cursorOf(st) })).Role(ui.RoleImage).Label(label).Focusable()
		// 画布应答自身手势：按下抓住什么决定移动是平移板还是拖节点。
		canvas = canvas.
			OnPointer(func(ev ui.PointerEvent) { drag(st, g, o, ev) }).
			OnScroll(func(ev ui.ScrollEvent) bool { return wheel(st, ev) }).
			OnPinch(func(p ui.Pinch) { pinch(st, p) }).
			OnKey(func(k ui.KeyEvent) bool { return navigateKeys(st, g, o, k) })
		canvas.Draw(func(p *ui.Painter, r ui.Rect) {
			st.vw, st.vh = float64(r.W), float64(r.H)
			paint(p, view{cam: st.cam, r: r, t: *t, col: theme.Palette(), kind: o.EdgeKind, grid: o.Grid}, g, st)
		})
		// 编辑后跟随时请求画布再绘，显示当前相机、选择与图。
		ui.Effect(func() {
			st.edits.Get()
			canvas.Repaint()
		})
		if o.Controls != nil {
			ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0), s.Width(s.Fill), s.Height(s.Fill)).PassThrough(true).Children(func() {
				// 面板逐次编辑重建：无一能在手势间握住指针。
				ui.Dynamic(func() {
					st.following()
					o.Controls(st)
				})
			})
		}
	})
	return root
}

// drag 为画布握指针：按下处决定移动平移或拖节点，释放含义随之。
func drag(st *editState, g *FlowGraph, o NodeEditorOptions, ev ui.PointerEvent) {
	world := st.cam.ToWorld(Pt{X: float64(ev.X), Y: float64(ev.Y)})
	at := Pt{X: float64(ev.X), Y: float64(ev.Y)}
	switch ev.Kind {
	case ui.PointerPress:
		press(st, g, world, at, ev.Button, ev.Mods&ui.Shift != 0)
	case ui.PointerMove:
		move(st, g, world, at)
	case ui.PointerRelease, ui.PointerCancel:
		release(st, g, o, world)
	default:
		return
	}
	st.changed()
}

// wheel 按滚轮或触控板位移平移板，属画布自身而非滚动容器。
func wheel(st *editState, ev ui.ScrollEvent) bool {
	st.cam.Pan.X -= float64(ev.DX)
	st.cam.Pan.Y -= float64(ev.DY)
	st.changed()
	return true
}

// pinch 以双指位置为枢轴缩放板。
func pinch(st *editState, p ui.Pinch) {
	st.cam = clampZoom(st.cam.ZoomAt(float64(p.Scale), Pt{X: float64(p.X), Y: float64(p.Y)}))
	st.changed()
}

// navigateKeys 用键编辑图：画布无法用按钮做的事，同 Inspector。
func navigateKeys(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	return undoRedo(st, g, o, k) || editKeys(st, g, o, k)
}

// editKeys 用普通键删除或复制整组选中。
func editKeys(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	sel := st.SelectedNodes()
	switch k.Key {
	case ui.KeyDelete, ui.KeyBackspace:
		if n := g.RemoveNodes(sel); n > 0 {
			st.ClearSelection()
			st.note("delete", "", "removed selected nodes")
			changed(o)
			st.changed()
			return true
		}
	case ui.KeyD:
		if k.Mods&ui.Cmd != 0 && len(sel) > 0 {
			if ids := g.DuplicateNodes(sel, 24, 24); len(ids) > 0 {
				st.note("duplicate", ids[0], "cloned selection")
				changed(o)
				st.changed()
				return true
			}
		}
	}
	return false
}

// undoRedo 在键事件上直接读 control-Z / control-shift-Z 滚动图，处理器不能碰画布句柄。
func undoRedo(st *editState, g *FlowGraph, o NodeEditorOptions, k ui.KeyEvent) bool {
	if k.Mods&ui.Cmd == 0 {
		return false
	}
	switch k.Key {
	case ui.KeyZ:
		if k.Mods&ui.Shift != 0 {
			if g.Redo() {
				st.note("redo", "", "restored one edit")
				changed(o)
				st.changed()
				return true
			}
			return false
		}
		if g.Undo() {
			st.note("undo", "", "rolled one edit back")
			changed(o)
			st.changed()
			return true
		}
	case ui.KeyY:
		if g.Redo() {
			st.note("redo", "", "restored one edit")
			changed(o)
			st.changed()
			return true
		}
	}
	return false
}

// changed 通知宿主编辑已落地；返回 true 会重绘画布。
func changed(o NodeEditorOptions) {
	if o.Change != nil {
		o.Change()
	}
}

// clampZoom 将相机缩限制在带内。
func clampZoom(c Camera) Camera {
	if c.Zoom < edMinZoom {
		c.Zoom = edMinZoom
	}
	if c.Zoom > edMaxZoom {
		c.Zoom = edMaxZoom
	}
	return c
}

// cursorOf 为当前手势选指针形状。
func cursorOf(st *editState) s.CursorShape {
	switch {
	case st.panning || st.drag >= 0:
		return s.CursorGrabbing
	case st.link >= 0:
		return s.CursorCrosshair
	default:
		return s.CursorGrab
	}
}

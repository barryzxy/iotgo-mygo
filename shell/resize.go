package shell

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// resizeHandle overlays the sidebar's edge, using MyGo's pointer capture.
// Dragging, arrow keys and a double click all report back through SideResized.
func (f *Frame) resizeHandle(shown *ui.Memo[float32]) {
	handle := ui.Box().Key("side-resize").Style(
		s.Position(s.Absolute), s.Left(func() float32 { return shown.Get() - 3 }),
		s.Top(0), s.Bottom(0), s.Width(6), s.Cursor(s.CursorResizeEW),
	).Focusable().Role(ui.RoleSplitter).Label("Resize sidebar")
	// 1.0 的拖拽是一次性回调：按下即捕获，之后指针移出盒子也照样收到 Move。
	// 锚点记的是窗口坐标——把手的左边界跟着侧栏宽度走，用元素坐标会自反馈。
	var anchorX, anchorW float32
	held := false
	handle.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			// 键盘微调要把手持有焦点，OnShortcut 才收得到。
			handle.Focus()
			held = ev.Button == 0
			anchorX, anchorW = ev.Window.X, f.width.Peek()
			if ev.Clicks == 2 {
				// 双击回到宿主开窗口时要的宽度，这一次不算拖拽。
				held = false
				f.reportSideWidth(float32(f.options.SideWidth))
			}
		case ui.PointerMove:
			if held {
				f.reportSideWidth(anchorW + ev.Window.X - anchorX)
			}
		case ui.PointerRelease, ui.PointerCancel:
			held = false
		}
	})
	handle.OnShortcut(0, ui.KeyLeft, func() { f.reportSideWidth(f.width.Peek() - 10) })
	handle.OnShortcut(0, ui.KeyRight, func() { f.reportSideWidth(f.width.Peek() + 10) })
}

// reportSideWidth 记下新宽度并告诉宿主。夹到窗口边以内是 sideWidth 显示层的活，
// 这里只按选项的上下限夹一次，免得窗口尺寸变化把用户挑的宽度悄悄改掉。
func (f *Frame) reportSideWidth(width float32) {
	next := clampSide(f.options, width)
	f.width.Set(next)
	if f.options.SideResized != nil {
		f.options.SideResized(next)
	}
}

// divider marks the sidebar's edge without reserving layout space.
func divider() {
	ui.Box().Key("divider").Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Bottom(0), s.Width(1), s.Background(s.Palette.Border))
}

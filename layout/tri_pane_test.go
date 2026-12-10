package layout

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TriPane 的两只手柄各拖各的：左柄写 LeftSize，右柄写 CenterSize，右栏拿剩余。
func TestTriPaneDragsBothHandles(t *testing.T) {
	left, center, changes := float32(200), float32(0), 0
	tt := ui.NewTester(func() {
		TriPane(TriPaneOptions{
			Left:       func() { ui.Text("Left") },
			Center:     func() { ui.Text("Center") },
			Right:      func() { ui.Text("Right") },
			LeftSize:   &left,
			CenterSize: &center,
			LeftOpen:   true,
			RightOpen:  true,
			OnChange:   func() { changes++ },
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 900, 200)
	// CenterSize 从未拖过时按窗口宽扣掉左栏与右栏期望宽（默认 320）来播种。
	if center != 380 {
		t.Fatalf("seeded center %v, want 380", center)
	}
	movePtr(tt, 200, 100)
	pressPtr(tt, 200, 100)
	movePtr(tt, 240, 100)
	releasePtr(tt, 240, 100)
	if left != 240 || changes == 0 {
		t.Errorf("left %v, changes %d", left, changes)
	}
	// 左栏拖宽到 240 后，中栏手柄跟着挪到 240+380。
	movePtr(tt, 620, 100)
	pressPtr(tt, 620, 100)
	movePtr(tt, 660, 100)
	releasePtr(tt, 660, 100)
	if center != 420 {
		t.Errorf("center %v, want 420", center)
	}
	if x := find(t, tt, "Right").X; x < 660 {
		t.Errorf("right pane at %v", x)
	}
	quiet(t, tt)
}

// 右栏合上后第二只手柄跟着消失，中栏直通到右缘；误传的输入当场 panic。
func TestTriPaneFoldedRightHasNoHandle(t *testing.T) {
	center := float32(0)
	tt := ui.NewTester(func() {
		TriPane(TriPaneOptions{
			Center:     func() { ui.Text("Center") },
			Right:      func() { ui.Text("Right") },
			CenterSize: &center,
			RightOpen:  false,
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 800, 200)
	if center != 0 {
		t.Errorf("folded right seeded center %v, want untouched", center)
	}
	movePtr(tt, 480, 100)
	pressPtr(tt, 480, 100)
	movePtr(tt, 520, 100)
	releasePtr(tt, 520, 100)
	if center != 0 {
		t.Errorf("a drag with no handle moved center to %v", center)
	}
	quiet(t, tt)
	panics(t, "no center", func() {
		ui.Render(func() { TriPane(TriPaneOptions{}) }, 10, 10, 1)
	})
	panics(t, "open left without size", func() {
		ui.Render(func() {
			TriPane(TriPaneOptions{Center: func() {}, Left: func() {}, LeftOpen: true})
		}, 10, 10, 1)
	})
	panics(t, "open right without size", func() {
		ui.Render(func() {
			TriPane(TriPaneOptions{Center: func() {}, Right: func() {}, RightOpen: true})
		}, 10, 10, 1)
	})
}

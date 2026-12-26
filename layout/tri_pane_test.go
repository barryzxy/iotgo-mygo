package layout

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TriPane 的两只手柄各拖各的：左柄写 LeftSize，右柄写 CenterSize，右栏拿剩余。
func TestTriPaneDragsBothHandles(t *testing.T) {
	left, center, changes := float32(200), float32(0), 0
	tt := uitest.Open(t, func() {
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

// 三栏要自己报满高。曾只报了 Grow(1)，而内核不把子件沿交叉轴拉满：放进一根 Row
// （工具箱页的 root 便是）时格子的父高不定，栏里 Height(Fill) 解析不出来，三栏塌成
// 内容高并被竖着居中——整页缩成中间一条。上面几支都自己链了 Height(Fill)，量不到这条。
func TestTriPaneFillsItsRow(t *testing.T) {
	left, center := float32(200), float32(0)
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			TriPane(TriPaneOptions{
				Left: func() {
					ui.Column().Label("Left").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
						Children(func() { ui.Text("a") })
				},
				Center: func() {
					ui.Column().Label("Center").Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).
						Children(func() { ui.Text("b") })
				},
				LeftSize:   &left,
				CenterSize: &center,
				LeftOpen:   true,
			})
		})
	}, 900, 680)
	if h := find(t, tt, "Left").H; h < 679 {
		t.Errorf("left pane %v DIP tall in a 680 DIP row, want it filled", h)
	}
	if h := find(t, tt, "Center").H; h < 679 {
		t.Errorf("center pane %v DIP tall in a 680 DIP row, want it filled", h)
	}
	quiet(t, tt)
}

// 右栏合着时拖左柄：工具条得贴住窗口缘，让出宽度的是中栏。
//
// 中栏一度按装配那一刻的窗口宽钉成一个 DIP 数，左柄一拖它就过期：中栏抱着
// 旧宽度不动，多出来（或不够）的那一段全落进工具条那一格，而定宽的条只贴在
// 那一格的头里，于是条和窗口缘之间空出一条带，看着就是「拖左栏，工具条不跟着走」。
func TestTriPaneFoldedRailStaysAtTheEdge(t *testing.T) {
	left, center := float32(200), float32(0)
	tt := uitest.Open(t, func() {
		TriPane(TriPaneOptions{
			Left:       func() { ui.Text("Left") },
			Center:     func() { ui.Text("Center") },
			Right:      func() { ui.Text("Right") },
			RightRail:  func() { ui.Text("Rail") },
			RailWidth:  40,
			LeftSize:   &left,
			CenterSize: &center,
			LeftOpen:   true,
			RightOpen:  false,
		}).Style(s.Width(s.Fill), s.Height(s.Fill))
	}, 900, 200)
	if x := find(t, tt, "Rail").X; x != 860 {
		t.Fatalf("rail before the drag at %v, want it flush with the window edge", x)
	}
	movePtr(tt, 200, 100)
	pressPtr(tt, 200, 100)
	movePtr(tt, 300, 100)
	releasePtr(tt, 300, 100)
	if left != 300 {
		t.Fatalf("left pane %v, want 300", left)
	}
	trail := find(t, tt, "Rail")
	if trail.X != 860 {
		t.Errorf("rail after the drag at %v, want it still flush with the window edge", trail.X)
	}
	if mid := find(t, tt, "Center"); mid.X+mid.W > trail.X {
		t.Errorf("middle runs to %v past the rail at %v", mid.X+mid.W, trail.X)
	}
	quiet(t, tt)
}

// 右栏合上后第二只手柄跟着消失，中栏直通到右缘；误传的输入当场 panic。
func TestTriPaneFoldedRightHasNoHandle(t *testing.T) {
	center := float32(0)
	tt := uitest.Open(t, func() {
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

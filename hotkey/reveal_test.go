package hotkey

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 浮旗只在按住揭示键时出现：没按时画不出任何东西，也就不会占住布局、把
// 按钮往上顶。这是 ui.Overlay 而非行内子元素的意义所在。
func TestFloatAppearsOnlyWhileRevealed(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Row().Style(s.Padding(24)).Children(func() {
			open := ui.ButtonBase().Label("Open")
			Float(open, "mod+shift+o", Options{Variant: Outlined})
		})
	}, 320, 240)
	tt.Frame()
	if _, ok := tt.Find("Ctrl"); ok {
		t.Fatal("caps showed without the reveal key held")
	}
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	caps, ok := tt.Find("Ctrl")
	if !ok {
		t.Fatalf("holding the reveal key drew no caps, only %v", tt.Texts())
	}
	anchor, ok := tt.Find("Open")
	if !ok {
		t.Fatal("the anchor button is gone")
	}
	// 浮在按钮下方，而不是叠在它脸上盖住文字。
	if caps.Y <= anchor.Y+anchor.H {
		t.Fatalf("caps landed at %v, on top of the button at %v", caps, anchor)
	}
}

// 裸单键不走浮旗：它该画在控件脸上，看见就是按得到，再浮一层只是噪声。
func TestFloatSkipsBareKeys(t *testing.T) {
	tt := uitest.Open(t, func() {
		ui.Row().Children(func() {
			open := ui.ButtonBase().Label("Open")
			Float(open, "f1", Options{Variant: Outlined})
		})
	}, 320, 240)
	tt.Frame()
	tt.HoldModifiers(ui.Alt)
	tt.Frame()
	if _, ok := tt.Find("F1"); ok {
		t.Fatal("a bare key floated when it belongs on the control's face")
	}
}

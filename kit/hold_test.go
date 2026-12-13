package kit_test

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/choice"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Hold 挡住 DynamicOn：弹层开着时推 rev 不能把 body 再跑一遍，否则弹层拆再建就是闪。
func TestHoldSkipsDynamicOnWhileSelectOpen(t *testing.T) {
	size := 10
	rev := ui.NewSignal(0)
	builds := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(kit.Hold(rev.Get), func(int) {
				builds++
				choice.Select("Size", choice.SelectOptions[int]{
					Ident: "hold-size", Items: []int{10, 20, 200}, Selected: &size,
					Text: func(n int) string {
						if n == 200 {
							return "200 px"
						}
						if n == 20 {
							return "20 px"
						}
						return "10 px"
					},
				})
			})
		})
	}, 300, 260)
	tt.Frame()
	if builds != 1 {
		t.Fatalf("first build count %d", builds)
	}
	if err := tt.Click("Size"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("200 px") {
		t.Fatalf("popup never opened: %q", tt.Texts())
	}
	before := builds
	for i := 1; i <= 5; i++ {
		rev.Set(i)
		tt.Frame()
		if builds != before {
			t.Fatalf("rebuild %d remounted the page while popup open (builds %d→%d)", i, before, builds)
		}
		if !tt.HasText("200 px") {
			t.Fatalf("popup vanished on rebuild %d: %q", i, tt.Texts())
		}
	}
	if err := tt.Click("200 px"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	// TrackOpen 把「合上」延到 After(0)，先让它跑完再推 rev。
	tt.Advance(0)
	tt.Frame()
	if size != 200 {
		t.Errorf("size %d, want 200", size)
	}
	rev.Set(rev.Peek() + 1)
	tt.Frame()
	if builds <= before {
		t.Fatalf("closing the popup never released Hold: builds still %d", builds)
	}
}

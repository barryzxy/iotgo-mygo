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

// 登记按窗口分账：A 扇开着的下拉只冻住 A 扇的重装，B 扇照旧跟 rev。原先 tracks
// 是进程级的，多窗口（以及同进程里前后两个测试留下的那一扇）会把别人的页面按住。
func TestHoldFreezesOnlyItsOwnWindow(t *testing.T) {
	size := 10
	revA := ui.NewSignal(0)
	revB := ui.NewSignal(0)
	buildsA, buildsB := 0, 0
	ttA := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(kit.Hold(revA.Get), func(int) {
				buildsA++
				choice.Select("SizeA", choice.SelectOptions[int]{
					Ident: "hold-a", Items: []int{10, 200}, Selected: &size,
					Text: func(n int) string {
						if n == 200 {
							return "200 px"
						}
						return "10 px"
					},
				})
			})
		})
	}, 300, 260)
	ttB := ui.NewTester(func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(kit.Hold(revB.Get), func(int) {
				buildsB++
				ui.Text("Other")
			})
		})
	}, 220, 140)
	ttA.Frame()
	ttB.Frame()
	if buildsA != 1 || buildsB != 1 {
		t.Fatalf("first build counts a=%d b=%d", buildsA, buildsB)
	}
	if err := ttA.Click("SizeA"); err != nil {
		t.Fatal(err)
	}
	ttA.Frame()
	if !ttA.HasText("200 px") {
		t.Fatalf("A's popup never opened: %q", ttA.Texts())
	}
	if !kit.PeekBusy() {
		t.Fatal("PeekBusy outside a window no longer sees the open popup")
	}
	builtA, builtB := buildsA, buildsB
	for i := 1; i <= 3; i++ {
		revA.Set(i)
		revB.Set(i)
		ttA.Frame()
		ttB.Frame()
		if buildsA != builtA {
			t.Fatalf("A remounted while its own popup open (builds %d→%d)", builtA, buildsA)
		}
		if buildsB != builtB+i {
			t.Fatalf("B froze over A's popup: builds %d, want %d", buildsB, builtB+i)
		}
	}
	if err := ttA.Click("200 px"); err != nil {
		t.Fatal(err)
	}
	ttA.Frame()
	// TrackOpen 把「合上」延到 After(0)，先让它跑完。
	ttA.Advance(0)
	ttA.Frame()
	if kit.PeekBusy() {
		t.Fatal("tracks outlived the popup")
	}
	revA.Set(revA.Peek() + 1)
	ttA.Frame()
	if buildsA == builtA {
		t.Fatal("closing A's popup never released Hold")
	}
}

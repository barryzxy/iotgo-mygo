package main

import (
	"strings"
	"testing"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// TestAutoRenderSurvives 逐包走完示例页：自动造参必然会把某些组件推到
// panic 分支（上游把参数校验写成了 panic），靠 stage 里的 guard 兜住。
// 去掉那层 recover、或某类参数造出来直接要了窗口的命，这个测试就崩在这里。
func TestAutoRenderSurvives(t *testing.T) {
	a := newApp()
	if len(a.items) == 0 {
		t.Fatal("注册表里没有可自动渲染的导出件，生成物大概是空的")
	}
	tt := ui.NewTester(a.view, 1280, 860)
	// 示例页单页铺开整张列表，逐包切换把每帧卡片数压下来，让每个可自渲染的件
	// 都进过一次 stage；每包多跑几帧是给造参自学与 halted 逐轮推进留出收敛时间。
	// 视图只跑一次，换包得推一次 rev 才会重画。
	for nav := 1; nav <= len(a.pkgs); nav++ {
		a.nav = nav
		a.bump()
		for settle := 0; settle < 12; settle++ {
			tt.Frame()
		}
	}
	// 造参整体错的话会全部进不了 stage，一条都没崩反而说明根本没渲染。
	if len(a.broken) >= len(a.items) {
		t.Fatalf("%d 个组件全都渲染不出来，多半是造参整体错了", len(a.broken))
	}
}

// TestLogEventInBodyQueuesInsteadOfWriting 事件在组件体里只许进队列，推信号得等
// 回到窗口线程（drain）：在体里写信号，真窗口上会被 mygo 报「组件体里写信号」，那条
// 诊断自己走 log.Printf 又回到同一个 handler，日志锁重入——go run ./examples/demo
// 一开窗就 all goroutines are asleep 死锁，就是这么来的。
func TestLogEventInBodyQueuesInsteadOfWriting(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(func() {
		c := ui.Current()
		a.useCtx(c)
		a.note("iotgo-mygo: button click") // 开窗这几帧里 kit.Log 就是这么叫进来的
		kit.Muted("舞台")
	}, 400, 300)
	if got := tt.OwnedWrites(); len(got) != 0 {
		t.Fatalf("组件体里推了信号: %q", got)
	}
	// NewTester 的第一帧就跑完了 Post 交出去的 drain，事件该已经落在状态栏上。
	if got := a.lastNote(); !strings.Contains(got, "button click") {
		t.Fatalf("事件没搬进状态栏，最后一条是 %q", got)
	}
}

// TestThemePageControls 点主题页的强调色与明暗：这两处是把状态写回 App 再让
// install 装主题的，绑定断了页面就只是好看的方块。
func TestThemePageControls(t *testing.T) {
	a := newApp()
	tt := ui.NewTester(a.view, 1280, 860)
	a.tab = 2
	a.bump()
	tt.Frame()
	if err := tt.Click("紫 强调色"); err != nil {
		t.Fatalf("强调色选项点不到: %v", err)
	}
	tt.Frame()
	if a.accent != 4 {
		t.Fatalf("选紫之后的强调色下标是 %d，想要 4", a.accent)
	}
	c := a.applied
	if c != accents[4].color {
		t.Fatalf("装出去的主题强调色是 %v，没跟着选中的预设走", c)
	}
	if err := tt.Click("深色"); err != nil {
		t.Fatalf("明暗档位点不到: %v", err)
	}
	tt.Frame()
	if a.mode != 2 {
		t.Fatalf("选深色之后的明暗档位是 %d，想要 2", a.mode)
	}
	if !a.dark {
		t.Fatal("明暗档位没有真的把深色主题装出去")
	}
}

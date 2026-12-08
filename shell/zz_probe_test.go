package shell

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// zzTry 复刻 feedback.Toaster 的 viewport：先量「空栈」时它占多大（这才是吞掉整条
// 点击的东西），再放一个 toast 看 Placement 说的 bottom 有没有真的贴到窗底。
// 两种情形都得测：只修空态会留下 toast 位置错，只修位置会留下空态吃点击。
func zzTry(t *testing.T, name string, sty func(ui.Element)) {
	t.Helper()
	var c *ui.Context
	n := 0
	tt := ui.NewTester(func() {
		c = ui.Current()
		ui.Button("Go").OnClick(func() { n++ })
		ui.ToastViewportBase(func(v ui.Element) {
			v.Label("vp")
			v.Style(s.Align(s.End), s.Justify(s.End), s.Padding(16))
			if sty != nil {
				sty(v)
			}
		}, func(p ui.ToastParts) {
			p.Root.Label("Toast").Style(s.Background(s.Palette.Surface), s.Padding(8), s.Radius(8))
			ui.Text(p.Title)
		})
	}, 400, 300)
	tt.Frame()
	empty, _ := tt.Find("vp")
	errEmpty := tt.Click("Go")
	c.AddToast(ui.Toast{Title: "Hi", Timeout: -1})
	tt.Frame()
	full, _ := tt.Find("vp")
	tt.Click("Toast") // 让它先渲染一帧，报错能在这里显形
	t.Logf("%-10s 空栈=%v 点Go(err=%v,n=%d) ｜ 有toast=%v", name, empty, errEmpty, n, full)
}

func TestZZProbe(t *testing.T) {
	zzTry(t, "none", nil)
	zzTry(t, "alignself", func(v ui.Element) { v.Style(s.AlignSelf(s.Start)) })
	zzTry(t, "absolute", func(v ui.Element) {
		v.Style(s.Position(s.Absolute), s.Bottom(12), s.Right(12))
	})
}

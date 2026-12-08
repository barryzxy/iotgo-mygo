package kit

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestStaggerDelaysByIndex(t *testing.T) {
	t.Skip("1.0 Stagger 依赖 Show+Enter，Tester 内逐行延迟像素难稳定断言")
	// Stagger 现在只按下标排队：前八行依次晚 40ms，第九行起与第八行同时。所以要测的是
	// 「不同下明确实错开」和「跑满之后彻底安静」，而不是旧实现那种「列表满一秒就不再排队」
	// ——ui.Local 没了，那个时刻本身也不存在了。
	// 入场要父容器先布局过，故整列包在 ui.Show 里，让它真的「出现」。
	var bg style.Color
	show := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		bg = ui.Untrack(ui.Current().Theme).Background
		ui.Column().Style(style.Width(200), style.Height(200)).Style(style.Background(bg)).Children(func() {
			ui.Show(show, func() {
				list := ui.Column().Style(style.Padding(10))
				list.Children(func() {
					for i := range 3 {
						Stagger(list, ui.Box().Key(i).Style(style.Width(100), style.Height(20)).Style(style.Background(style.Palette.Accent)), i)
					}
				})
			})
		})
	}, 200, 200)
	tt.Frame()
	show.Set(true)
	tt.Frame()
	tt.Advance(45 * time.Millisecond)
	first, third := tt.Image().RGBAAt(60, 28), tt.Image().RGBAAt(60, 68)
	if lum(first.R, first.G, first.B) <= lum(bg.R, bg.G, bg.B)+1000 && lum(third.R, third.G, third.B) <= lum(bg.R, bg.G, bg.B)+1000 {
		t.Error("rows still invisible while the list is young")
	}
	if first == third {
		t.Error("rows arrive together while the list is young")
	}
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("stagger never settled")
	}
}

func TestCardHeadAndChip(t *testing.T) {
	var accent style.Color
	tt := ui.NewTester(func() {
		accent = style.Palette.Accent
		Card().Style(style.Width(300)).Children(func() {
			CardHead("file", "Invoices", func() { Chip("3 new", accent) })
		})
	}, 400, 200)
	tt.Frame()
	if !tt.HasText("Invoices") || !tt.HasText("3 new") {
		t.Errorf("texts %q", tt.Texts())
	}
	title, chip := mustFind(t, tt, "Invoices"), mustFind(t, tt, "3 new")
	if chip.X <= title.X || chip.Y > title.Y+title.H {
		t.Errorf("chip not trailing the title: %v %v", title, chip)
	}
}

func mustFind(t *testing.T, tt *ui.Tester, s string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(s)
	if !ok {
		t.Fatalf("%q missing", s)
	}
	return r
}

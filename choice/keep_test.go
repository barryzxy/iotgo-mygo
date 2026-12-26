package choice

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// sizes 是那两项，pxText 念出它们——原始帧抓包工具条上那几个下拉就是这形状。
var sizes = []int{10, 20, 200}

func pxText(n int) string { return fmt.Sprintf("%d px", n) }

// 认得自己的下拉，宿主整页重装配时弹层不能跟着散架。回归的是串口那台机器：连着端口
// 每半秒推一格 rev 把工具条重来一遍，操作员点开的列表下一帧就随旧作用域一起没了，看
// 上去是「点开一闪就关」，根本来不及选。
func TestSelectPopupStaysOpenOnRebuild(t *testing.T) {
	size := 10
	rev := ui.NewSignal(0)
	before := baseline()
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(rev.Get, func(int) {
				Select("Size", SelectOptions[int]{
					Ident: "size", Items: sizes, Selected: &size, Text: pxText,
				})
			})
		})
	}, 300, 260)
	tt.Frame()
	click(t, tt, "Size")
	tt.Frame()
	if !tt.HasText("200 px") {
		t.Fatalf("the popup never opened: %q", tt.Texts())
	}
	for _, n := range []int{1, 2, 3} {
		rev.Set(n)
		tt.Frame()
		if !tt.HasText("200 px") {
			t.Fatalf("rebuild %d closed the popup: %q", n, tt.Texts())
		}
	}
	// 重装配只该把弹层留着，不该再响一次「开」——听着像界面在自己点自己。
	cues(t, before, sound.Open)
	// 留着的不只是外观：旧树里的处理器已经没了，这一笔点击落在重装后的那一项上。
	click(t, tt, "200 px")
	if size != 200 {
		t.Errorf("the rebuilt popup chose nothing, size %d", size)
	}
	cues(t, before, sound.Open, sound.Select, sound.Close)
	quiet(t, tt)
}

// 页面真走掉了要把记忆放下：换页再回来时弹层不该自己张开，那一下没人点过。
func TestSelectPopupForgottenWhenThePageGoes(t *testing.T) {
	size := 10
	on := ui.NewSignal(true)
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.Show(on.Get, func() {
				Select("Size", SelectOptions[int]{
					Ident: "gone", Items: sizes, Selected: &size, Text: pxText,
				})
			})
		})
	}, 300, 260)
	tt.Frame()
	click(t, tt, "Size")
	tt.Frame()
	if !tt.HasText("200 px") {
		t.Fatalf("the popup never opened: %q", tt.Texts())
	}
	on.Set(false)
	tt.Advance(2 * time.Second)
	on.Set(true)
	tt.Advance(2 * time.Second)
	if tt.HasText("200 px") {
		t.Errorf("the popup came back by itself: %q", tt.Texts())
	}
	quiet(t, tt)
}

// 过滤弹层重装配时既不能关，也不能把敲进去的字洗掉：字一没，列表变回全部，正要点的那
// 一项就又沉到长列表里去了。
func TestSelectFilterSurvivesRebuild(t *testing.T) {
	size := 10
	rev := ui.NewSignal(0)
	before := baseline()
	tt := uitest.Open(t, func() {
		ui.Column().Style(style.Padding(20)).Children(func() {
			ui.DynamicOn(rev.Get, func(int) {
				Select("Size", SelectOptions[int]{
					Ident: "search", Items: sizes, Selected: &size, Search: true, Text: pxText,
				})
			})
		})
	}, 300, 300)
	tt.Frame()
	click(t, tt, "Size")
	tt.Type("200")
	tt.Advance(2 * time.Second)
	rev.Set(1)
	tt.Advance(2 * time.Second)
	if !tt.HasText("200 px") {
		t.Errorf("the rebuild closed the filter: %q", tt.Texts())
	}
	if tt.HasText("20 px") {
		t.Errorf("the rebuild washed the words out of the filter: %q", tt.Texts())
	}
	cues(t, before, sound.Open)
	quiet(t, tt)
}

// Package uitest 放组件测试共用的助手。
//
// 它不放在 internal 下：家族各应用仓（../tmai-iotgo-*）经 go.mod 的
// `replace => ../iotgo-mygo` 用同一个库，测试里那套 `ui.NewTester` 也想要同一份
// 收尾断言——藏在 internal 里就只有本仓够得着，宿主各自手写，于是漏掉的那一项
// （StoreWrites 此前一次都没被查过）永远不会红。
//
// 只能被测试 import：本包拖着 `testing`，被非测试文件引进来就把断言助手变成了
// 生产依赖。这条由 internal/archtest 的 checkImports 守住。
package uitest

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// upstream 是 MyGo 自己的模块路径前缀。
const upstream = "github.com/egoist/mygo"

// ours 把报告里指向上游内核的那几条剔掉。
//
// 内核文件里的裸读与静态效应（编辑器光标、缓冲区量尺那几处）不是本仓改得动的：
// 留着它们，每一件借了编辑器的件都得先学会怎么绕开别人的内核。本库自己的一条不放过。
func ours(at []string) []string {
	kept := make([]string, 0, len(at))
	for _, where := range at {
		if strings.HasPrefix(where, upstream) {
			continue
		}
		kept = append(kept, where)
	}
	return kept
}

// Open 造一扇 width×height 的测试窗跑 view，收尾时核对它的四项反应性报告。
func Open(t testing.TB, view func(), width, height float32) *ui.Tester {
	t.Helper()
	return OpenAt(t, time.Time{}, view, width, height)
}

// OpenAt 是 Open 加上时钟起点 now。
//
// 定 now 是为了「画出来的像素与秒针无关」：相位取自 ui.Current().Now 的动画与
// 文本，每次跑都落在不同时刻，golden 比对就永远在动。零值时与 NewTester 一致。
//
// 四项报告在 t.Cleanup 里查而不是在返回前查：视图只装配一轮，Untracked 与
// StaticEffects 记的是「这一轮读错地方」，而 OwnedWrites、StoreWrites 要等测试
// 真的点了、拖了之后才可能有料——收尾才准。
func OpenAt(t testing.TB, now time.Time, view func(), width, height float32) *ui.Tester {
	t.Helper()
	tt := ui.NewTesterWith(view, width, height, ui.TesterOptions{Now: now})
	t.Cleanup(func() {
		t.Helper()
		for _, r := range []struct {
			name string
			at   []string
		}{
			{"Untracked", ours(tt.Untracked())},
			{"OwnedWrites", ours(tt.OwnedWrites())},
			{"StaticEffects", ours(tt.StaticEffects())},
			{"StoreWrites", ours(tt.StoreWrites())},
		} {
			if len(r.at) > 0 {
				t.Errorf("%s: %q", r.name, r.at)
			}
		}
		tt.Close()
	})
	return tt
}

// Padded 把 view 摆进一列，四周与条间各留 10、8 DIP。
//
// 贴边的元素点不着也量不准：窗口只有 100×100 时，第一颗按钮正好压在边缘上，
// Click 落空看起来像是组件坏了。留白只为给测试留出可点的地方，不是版式。
func Padded(view func()) func() {
	return func() { ui.Column().Style(style.Padding(10), style.Gap(8)).Children(view) }
}

// Find 返回无障碍名或显示文字为 name 的元素所在的位置。
//
// 找不到就 Fatalf 并把屏上的文字全列出来：测试里 `r, _ := tt.Find(x)` 拿到零矩形
// 再 ClickAt(0,0)，点是点上了，点的却是左上角那颗，于是断言通过而功能其实是坏的。
func Find(t testing.TB, tt *ui.Tester, name string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("%q not shown in %q", name, tt.Texts())
	}
	return r
}

// Click 点击无障碍名或显示文字为 name 的元素。
func Click(t testing.TB, tt *ui.Tester, name string) {
	t.Helper()
	if err := tt.Click(name); err != nil {
		t.Fatalf("click %q: %v", name, err)
	}
}

// atRest 报这一帧之后画面还动不动。
//
// 两个都得问：Animating 是「还有缓动在跑」，FrameRequested 是「有人要下一帧」——
// 只有后者说明有人在帧轮询要重绘，那正是空闲界面该为零却没有为零的那一半毛病。
func atRest(tt *ui.Tester) bool { return !tt.Animating() && !tt.FrameRequested() }

// Settles 先要看到此刻确有东西在动，再等它静下来。
func Settles(t testing.TB, tt *ui.Tester, what string) {
	t.Helper()
	if atRest(tt) {
		t.Errorf("%s: no animation", what)
	}
	Rests(t, tt, what)
}

// Rests 要两秒之后画面是静的。
//
// 只断言「点了以后值变了」的测试放得过写坏的动画：值改对了但没人要重绘，屏幕
// 一直是旧样子。Rests 把「动画会自己收、且收完不再索要帧」钉住。
func Rests(t testing.TB, tt *ui.Tester, what string) {
	t.Helper()
	tt.Advance(2 * time.Second)
	if !atRest(tt) {
		t.Errorf("%s: animation never settled", what)
	}
}

// Panics 要 fn panic 且消息与 want 一字不差。
//
// 整串比对而不是 Contains：库里的报错文案是契约的一部分（宿主照它排查），只比
// 前缀就会放过「把两句拼成一句」的改动，而测试仍旧绿。
func Panics(t testing.TB, want string, fn func()) {
	t.Helper()
	defer func() {
		t.Helper()
		if r := recover(); r == nil || fmt.Sprint(r) != want {
			t.Errorf("panic %v, want %q", r, want)
		}
	}()
	fn()
}

// Baseline 把 sound.Recent 填到满，好让 Cues 事后还能分出「这之后响了哪几声」。
//
// recent 只留最近 32 声：不先填满，delta 就没法从一段更短的历史里对齐出来——
// 看见 before 与 after 相同，分不清是真的没响还是把基线挤掉了。
func Baseline() []sound.Cue {
	all := sound.Cues()
	for i := range 2 * len(all) {
		sound.Play(all[i%len(all)])
	}
	return sound.Recent()
}

// Cues 查 before（一次 Baseline）之后响了哪几声，顺序须与 want 完全一致。
func Cues(t testing.TB, before []sound.Cue, want ...sound.Cue) {
	t.Helper()
	after := sound.Recent()
	if len(before) != len(after) {
		t.Fatalf("%d cues before, %d after: before is no Baseline", len(before), len(after))
	}
	// 环形历史丢的是头，所以从「少丢一个」起试：对上的那一档就是新增的声数。
	n := 0
	for !slices.Equal(before[n:], after[:len(after)-n]) {
		n++
	}
	if got := after[len(after)-n:]; !slices.Equal(got, want) {
		t.Errorf("cues %v, want %v", got, want)
	}
}

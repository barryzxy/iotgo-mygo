package navigation

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// 导出的名字保持引擎里的次序。
func TestTabBarNamesMap(t *testing.T) {
	for l, want := range []tabLook{lookLine, lookBar, lookCard, lookSegment, lookHighlight} {
		if tabLook(l) != want {
			t.Errorf("TabLook %d maps to %d, want %d", l, tabLook(l), want)
		}
	}
	for s, want := range []tabSize{sizeMedium, sizeSmall, sizeLarge} {
		if tabSize(s) != want {
			t.Errorf("TabSize %d maps to %d, want %d", s, tabSize(s), want)
		}
	}
	for f, want := range []tabFlow{flowScroll, flowWrap, flowNone} {
		if tabFlow(f) != want {
			t.Errorf("TabOverflow %d maps to %d, want %d", f, tabFlow(f), want)
		}
	}
}

// 一个条目的图标名只在给了值时才解析。
func TestBarItems(t *testing.T) {
	items := barItems([]TabItem{{Label: "One", Icon: "x"}, {Label: "Two"}})
	if items[0].Icon == nil || items[1].Icon != nil {
		t.Errorf("icons: first %v, second %v", items[0].Icon != nil, items[1].Icon != nil)
	}
	panics(t, "an unknown icon", func() { barItems([]TabItem{{Label: "One", Icon: "not-an-icon"}}) })
}

// 条带会报告切换、关闭与新增。
func TestTabBarEvents(t *testing.T) {
	selected, picked, closed, added := 0, -1, -1, 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}, {Label: "Three"}}, TabBarOptions{
			Look: TabLookCard, Overflow: TabOverflowNone, Closable: true, Addable: true,
			Changed: func(i int) { picked = i }, Closed: func(i int) { closed = i },
			Added: func() { added++ },
		})
	}, 500, 100)
	click(t, tt, "Two")
	if selected != 1 || picked != 1 {
		t.Errorf("pick Two: selected %d, callback %d", selected, picked)
	}
	click(t, tt, "Close Three")
	if closed != 2 || selected != 1 {
		t.Errorf("close Three: closed %d, selected %d", closed, selected)
	}
	click(t, tt, "Add tab")
	if added != 1 {
		t.Errorf("add ran %d times, want once", added)
	}
	quiet(t, tt)
}

// 否决的切换不改 *selected 且不上报。
func TestTabBarBeforeLeave(t *testing.T) {
	selected, picked := 0, 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Overflow: TabOverflowNone, BeforeLeave: func(from, to int) bool { return from == to },
			Changed: func(int) { picked++ },
		})
	}, 400, 100)
	click(t, tt, "Two")
	if selected != 0 || picked != 0 {
		t.Errorf("vetoed switch: selected %d, changed %d", selected, picked)
	}
	quiet(t, tt)
}

// 提示音是跟着切换走的，不是跟着门面：宿主经 TabBar 自己画条带，听到的也是那些
// 具名条带听到的同一声挑选；而在落定之前被否决的切换保持安静，
// 于是拒绝不会伪装成一次成功。
func TestTabBarSwitchCue(t *testing.T) {
	selected := 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Overflow: TabOverflowNone,
		})
	}, 400, 100)
	before := baseline()
	click(t, tt, "Two")
	if selected != 1 {
		t.Fatalf("active %d, want the click to land", selected)
	}
	settles(t, tt, "switched")
	cues(t, before, sound.Select)

	vetoed := 0
	tt = uitest.Open(t, func() {
		TabBar(&vetoed, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Overflow: TabOverflowNone, BeforeLeave: func(from, to int) bool { return from == to },
		})
	}, 400, 100)
	before = baseline()
	click(t, tt, "Two")
	settles(t, tt, "vetoed")
	if vetoed != 0 {
		t.Fatalf("active %d, want the veto to hold", vetoed)
	}
	cues(t, before)
}

// 条带在这里给自己命名、也给自己做标记：直接画 TabBar 的宿主拿到的无障碍 tablist
// 与那些具名门面拿到的是同一个，root 的变更也是同一个。
func TestTabBarNamesAndMarksItself(t *testing.T) {
	selected, marks := 0, 0
	tt := uitest.Open(t, func() {
		TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
			Label: "Connection modes", Overflow: TabOverflowNone,
			Changed: func(int) { marks++ },
		})
	}, 400, 100)
	if _, ok := tt.AccessNamed("Connection modes"); !ok {
		t.Error("the bare bar carries no accessible name")
	}
	click(t, tt, "Two")
	settles(t, tt, "named bar")
	if marks == 0 {
		t.Error("the root never reported the switch")
	}
}

// 门面里那几种铺开方式全都通到引擎，包括那两种要在边缘花掉空间的：宿主让一对标签
// 在行里均匀分布时，它分不清是没把面孔传下去，还是这一行本来就窄得装不下。
func TestTabBarJustifyMaps(t *testing.T) {
	for j, want := range []tabJust{justifyStart, justifyCenter, justifyEnd, justifyBetween,
		justifyAround, justifyEvenly, justifyFill} {
		if got := barJustify(TabJustify(j+1), justifyStart); got != want {
			t.Errorf("TabJustify %d maps to %d, want %d", j+1, got, want)
		}
	}
	spread := func(t *testing.T, j TabJustify) (left, middle, right float32) {
		t.Helper()
		selected := 0
		tt := uitest.Open(t, func() {
			TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
				Justify: j, Overflow: TabOverflowNone,
			})
		}, 400, 80)
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleTab, "One")
		if !ok {
			t.Fatal("no tab named One")
		}
		b, ok := tt.AccessByRole(ui.RoleTab, "Two")
		if !ok {
			t.Fatal("no tab named Two")
		}
		// 下一个 tester 一建立就把水位抬高，这一座的站点得当场结掉。
		quiet(t, tt)
		return a.Bounds.X, b.Bounds.X - a.Bounds.X - a.Bounds.W, 400 - b.Bounds.X - b.Bounds.W
	}
	if left, _, right := spread(t, TabJustifyBetween); left > 1 || right > 1 {
		t.Errorf("Between left the edges alone: left %g, right %g", left, right)
	}
	left, middle, right := spread(t, TabJustifyEvenly)
	if left <= 1 || right <= 1 || abs(left-right) > 1 || middle <= left {
		t.Errorf("Evenly did not spend the room evenly: left %g, middle %g, right %g", left, middle, right)
	}
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

// 指示器标量若从 0 再 Set，首帧（以及 DynamicOn 拆掉重装那一帧）会从左上角
// 飞进选中项。首帧应 Jump 到位：底线立刻落在当前页签下，而不是从角落刷过来。
func TestTabBarIndicatorSeedsUnderSelectedOnMount(t *testing.T) {
	accentAt := func(tt *ui.Tester, tab string) bool {
		t.Helper()
		r, ok := tt.AccessByRole(ui.RoleTab, tab)
		if !ok {
			t.Fatalf("missing tab %q", tab)
		}
		img, accent := tt.Image(), ui.LightTheme().Accent
		x := int(r.Bounds.X + r.Bounds.W/2)
		for y := int(r.Bounds.Y+r.Bounds.H) - 4; y < int(r.Bounds.Y+r.Bounds.H)+4; y++ {
			if y < 0 {
				continue
			}
			p := img.RGBAAt(x, y)
			if p.R == accent.R && p.G == accent.G && p.B == accent.B {
				return true
			}
		}
		return false
	}

	selected := 1
	rev := ui.NewSignal(0)
	tt := uitest.Open(t, func() {
		ui.DynamicOn(rev.Get, func(int) {
			TabBar(&selected, []TabItem{{Label: "One"}, {Label: "Two"}}, TabBarOptions{
				Look: TabLookBar, Overflow: TabOverflowNone, Justify: TabJustifyEvenly,
			})
		})
	}, 400, 80)
	tt.Frame()
	if !accentAt(tt, "Two") {
		t.Fatal("after mount the bar indicator is not under the selected tab")
	}
	if accentAt(tt, "One") {
		t.Fatal("after mount the bar indicator still lit under the first tab (flew from the origin)")
	}

	rev.Set(1)
	tt.Frame()
	if !accentAt(tt, "Two") {
		t.Fatal("after remount the bar indicator left the selected tab")
	}
	quiet(t, tt)
}

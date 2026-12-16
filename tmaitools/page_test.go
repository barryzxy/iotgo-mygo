package tmaitools

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// TestPageFallsBack 钉两根指针空着时页面自己补齐：进来看的第一件永远有着落，
// 补齐的结果同时写回宿主的指针（宿主拿它画面包屑、存档案，读到的得是同一个数）。
// 补齐那一趟不算一次选择，所以 OnPick 不会在装配时平白响一声。
func TestPageFallsBack(t *testing.T) {
	section, tool := "", ""
	picks := 0
	tt := page(t, &section, &tool, fixture(), PageOptions{
		OnPick: func(Tool, Section) { picks++ },
	})
	if section != "a1" || tool != "text" {
		t.Fatalf("pointers %q/%q, want a1/text", section, tool)
	}
	find(t, tt, "pane a1")
	if picks != 0 {
		t.Errorf("OnPick fired %d times during assembly", picks)
	}
	// 宿主在别处写指针（快捷键、存档恢复、rail 上的最近使用），页面下一帧跟上：
	// 选中住在指针里，靠 kit.MirrorPtr 那条轮询桥接进来。
	tool = "other"
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("pane a2") {
		t.Errorf("the page did not follow the host's write: %q", tt.Texts())
	}
}

// TestPagePicking 钉点分节与点工具行是两件事：前者把人挪到另一档，顺带选中
// 该档第一件；后者是在一堆里挑中一个，左栏不该跟着跳。
func TestPagePicking(t *testing.T) {
	section, tool := "a1", "text"
	var picked string
	tt := page(t, &section, &tool, fixture(), PageOptions{
		OnPick: func(tl Tool, sec Section) { picked = sec.ID + "/" + tl.ID },
	})
	click(t, tt, "Alpha two")
	if section != "a2" || tool != "fill" {
		t.Fatalf("section click left %q/%q, want a2/fill", section, tool)
	}
	find(t, tt, "pane b1")
	if picked != "a2/fill" {
		t.Errorf("OnPick got %q", picked)
	}
	// 抬头副行报的是当前分节，搜索时才换成「匹配到的工具」那句。
	find(t, tt, "Alpha two")
	click(t, tt, "Alpha one")
	if section != "a1" || tool != "text" {
		t.Fatalf("back to a1 left %q/%q", section, tool)
	}
	find(t, tt, "pane a1")
	click(t, tt, "Other pane")
	if tool != "other" || section != "a1" {
		t.Fatalf("row click left %q/%q", section, tool)
	}
	// 换件要把上一件的脸收掉：面板区留着两块，读的人不知道现在在用哪一件。
	if !tt.HasText("pane a2") || tt.HasText("pane a1") {
		t.Errorf("panes did not swap: %q", tt.Texts())
	}
}

// TestPageSearchCross 钉搜索态的三件事：列的是跨节命中（行上标出所属分节）、
// 搜索期间选中不动（人搜的就是手里那件之外东西）、点跨节命中后左栏跟着挪，
// 清掉词也不把人刚点的换回去。
func TestPageSearchCross(t *testing.T) {
	section, tool := "a1", "text"
	tt := page(t, &section, &tool, fixture(), PageOptions{})
	typeInto(t, tt, "Search tools", "scroll")
	if section != "a1" || tool != "text" {
		t.Errorf("typing moved the selection to %q/%q", section, tool)
	}
	find(t, tt, "Matching tools")
	find(t, tt, "Filling pane")
	// 计数跟着命中数走，不是本节条数。
	find(t, tt, "1 tools")
	if tt.HasText("Text pane") {
		t.Errorf("search still listed the section: %q", tt.Texts())
	}
	click(t, tt, "Filling pane")
	if section != "a2" || tool != "fill" {
		t.Fatalf("cross hit left %q/%q, want a2/fill", section, tool)
	}
	find(t, tt, "pane b1")
	click(t, tt, "Clear")
	settles(t, tt, "search cleared")
	if section != "a2" || tool != "fill" {
		t.Errorf("clearing the word fell back to %q/%q", section, tool)
	}
	if tt.HasText("Matching tools") {
		t.Errorf("the head still says matching after clearing: %q", tt.Texts())
	}
}

// TestPageEmptyStates 钉三种空态各说各的话，且都不炸：本节没有工具、这个词没命中、
// 选中的工具没有面板。文案用 Words 换成可辨认的三句——默认英文彼此太像，
// 断言分不出页面在说哪一件。
func TestPageEmptyStates(t *testing.T) {
	words := PageWords{SectionEmpty: "slot is empty", SearchEmpty: "no such word", MainEmpty: "no panel"}
	// 空档：选中没处填，页面就让它空着，面板区报「这件没有自己的面板」。
	section, tool := "a3", ""
	tt := page(t, &section, &tool, fixture(), PageOptions{Words: words})
	find(t, tt, "slot is empty")
	missing(t, tt, "no such word")
	find(t, tt, "no panel")
	if tool != "" {
		t.Errorf("an empty section picked %q", tool)
	}
	typeInto(t, tt, "Search tools", "zzz")
	find(t, tt, "no such word")
	click(t, tt, "Clear")
	settles(t, tt, "empty search cleared")
	find(t, tt, "slot is empty")

	// 存档里剩个陌生的节 id（目录换过版本）也只画空态，不把整个目录倒进中栏。
	other, tl := "gone", "text"
	stale := page(t, &other, &tl, fixture(), PageOptions{Words: words})
	find(t, stale, "slot is empty")
	if other != "gone" {
		t.Errorf("an unknown id was rewritten to %q", other)
	}
}

// TestPageSidePanel 钉右栏插槽：没给就没有第四栏，开合那颗也跟着省（承诺不了
// 打不开的面板）；给了则默认合上，点工具条那颗才展开，再点收回去。
func TestPageSidePanel(t *testing.T) {
	section, tool := "a1", "text"
	quiet := page(t, &section, &tool, fixture(), PageOptions{})
	missing(t, quiet, "Toggle side panel")

	open := false
	tt := page(t, &section, &tool, fixture(), PageOptions{
		Right:     func() { ui.Text("host sidebar") },
		RightOpen: &open,
	})
	if open {
		t.Error("the side panel starts open")
	}
	missing(t, tt, "host sidebar")
	click(t, tt, "Toggle side panel")
	settles(t, tt, "side open")
	if !open {
		t.Fatal("the toggle did not report the panel open")
	}
	find(t, tt, "host sidebar")
	// 展开以后面板区还画着：右栏加进来不该把工具挤没。
	find(t, tt, "pane a1")
	click(t, tt, "Toggle side panel")
	settles(t, tt, "side closed")
	if open {
		t.Error("the toggle did not report the panel closed")
	}
	missing(t, tt, "host sidebar")

	// 宿主只给面板、不给指针：开合归页面自记那个数，初值必须是合上的。
	// 这一路走的是 ui.NewSignal 而不是 kit.MirrorPtr，上面那段没经过它，
	// 只测传指针的那一路就等于没钉住页面自己那份的默认值。
	solo := page(t, &section, &tool, fixture(), PageOptions{
		Right: func() { ui.Text("host sidebar") },
	})
	missing(t, solo, "host sidebar")
	click(t, solo, "Toggle side panel")
	settles(t, solo, "self-owned open")
	find(t, solo, "host sidebar")
}

// TestPageGuards 钉两处传错就炸：指针没有，页面无处记路由；目录空着，
// 左栏连第一档都报不出名字。这两种都是宿主的接线错，得在装配那趟说清楚。
func TestPageGuards(t *testing.T) {
	section, tool := "a1", "text"
	panics(t, "page without pointers", func() {
		render(func() { Page(nil, nil, fixture(), PageOptions{}) })
	})
	panics(t, "page without a catalog", func() {
		render(func() { Page(&section, &tool, nil, PageOptions{}) })
	})
}

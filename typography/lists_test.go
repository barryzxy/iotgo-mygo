package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestLists(t *testing.T) {
	// 一次建好整列时 1.0 不播逐行 Enter（见 helpers_test.go 的 rests），所以这里
	// 验的是「画齐了、也安静」；逐行入场的路子由 ui.Show 换出来的内容负责。
	t.Run("BulletList", func(t *testing.T) {
		tt := uitest.Open(t, func() { BulletList([]string{"First", "Second"}) }, 300, 200)
		rests(t, tt, "BulletList")
		find(t, tt, "First")
		find(t, tt, "Second")
	})
	t.Run("NumberedList", func(t *testing.T) {
		tt := uitest.Open(t, func() { NumberedList([]string{"First", "Second"}) }, 300, 200)
		rests(t, tt, "NumberedList")
		find(t, tt, "1.")
		find(t, tt, "Second")
	})
	t.Run("DefinitionList", func(t *testing.T) {
		tt := uitest.Open(t, func() {
			DefinitionList([]Definition{{Term: "Name", Description: "iotgo-mygo"}})
		}, 400, 200)
		rests(t, tt, "DefinitionList")
		find(t, tt, "Name")
		find(t, tt, "iotgo-mygo")
	})
	t.Run("Prose", func(t *testing.T) {
		tt := appears(t, func() { Prose([]string{"One paragraph", "Two paragraphs"}) }, 300, 200)
		settles(t, tt, "Prose")
		find(t, tt, "One paragraph")
		find(t, tt, "Two paragraphs")
	})
}

func TestDiffText(t *testing.T) {
	deleted := ui.NewSignal("remove me")
	inserted := ui.NewSignal("add me")
	tt := uitest.Open(t, func() { DiffText(deleted, inserted) }, 300, 200)
	deleted.Set("gone")
	inserted.Set("added")
	tt.Frame()
	settles(t, tt, "DiffText")
	if !tt.HasText("gone") || !tt.HasText("added") || tt.HasText("remove me") || tt.HasText("add me") {
		t.Errorf("texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestDiffTextAppearance(t *testing.T) {
	inserted := ui.NewSignal("")
	tt := uitest.Open(t, func() { DiffText("old", inserted) }, 300, 200)
	inserted.Set("new")
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("new insertion did not fade in")
	}
	tt.Advance(2 * time.Second)
	find(t, tt, "new")
	quiet(t, tt)
}

func TestMonogram(t *testing.T) {
	// 用 appears 而不是直接建：Monogram 的缩放进场走 s.Enter，
	// 而 1.0 只在「父容器已布局、元素这一轮才出现」时播入场动画。
	tt := appears(t, func() { Monogram("Jane doe") }, 300, 200)
	settles(t, tt, "Monogram")
	find(t, tt, "JD")
	panics(t, "Monogram empty", func() { ui.Render(func() { Monogram(" ") }, 10, 10, 1) })
}

func TestRuby(t *testing.T) {
	// 注音标与基文在同一轮里做出来，1.0 不让它们各自入场。
	tt := uitest.Open(t, func() { Ruby("base", "reading") }, 300, 200)
	rests(t, tt, "Ruby")
	if find(t, tt, "reading").Y >= find(t, tt, "base").Y {
		t.Error("annotation is not above the base")
	}
	quiet(t, tt)
}

func TestLoadingDots(t *testing.T) {
	tt := uitest.Open(t, func() { LoadingDots("Loading") }, 300, 200)
	find(t, tt, "Loading")
	if !tt.FrameRequested() {
		t.Error("dots did not start their loop")
	}
	tt.Advance(300 * time.Millisecond)
	if !tt.FrameRequested() {
		t.Error("dots stopped their loop")
	}
	quiet(t, tt)
}

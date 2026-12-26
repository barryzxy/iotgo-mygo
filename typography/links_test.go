package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestTextLink(t *testing.T) {
	tt := uitest.Open(t, func() {
		TextLink("Documentation", "https://example.com/docs")
	}, 400, 200)
	r := find(t, tt, "Documentation")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "TextLink underline")
	taps := fresh(sound.Tap)
	if err := tt.Click("Documentation"); err != nil {
		t.Fatal(err)
	}
	opened := tt.OpenedURLs()
	if count(sound.Tap) != taps+1 || len(opened) != 1 || opened[0] != "https://example.com/docs" {
		t.Errorf("cues %d, opened %q", count(sound.Tap)-taps, opened)
	}
	quiet(t, tt)
}

func TestExternalLink(t *testing.T) {
	tt := uitest.Open(t, func() {
		ExternalLink("Repository", "https://example.com/repo")
	}, 400, 200)
	r := find(t, tt, "Repository")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "ExternalLink hover")
	taps := fresh(sound.Tap)
	if err := tt.Click("Repository"); err != nil {
		t.Fatal(err)
	}
	opened := tt.OpenedURLs()
	if count(sound.Tap) != taps+1 || len(opened) != 1 || opened[0] != "https://example.com/repo" {
		t.Errorf("cues %d, opened %q", count(sound.Tap)-taps, opened)
	}
	quiet(t, tt)
}

func TestAnchorHeading(t *testing.T) {
	// 不在测试里再挂一次 OnClick：OnClick 是一个字段而不是列表，挂上去会把组件自己
	// 那份写剪贴板的处理器顶掉。剪贴板与音效本身就证明那一下走到了。
	tt := uitest.Open(t, func() {
		AnchorHeading("Introduction", "intro")
	}, 400, 200)
	r := find(t, tt, "Introduction")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "AnchorHeading hash")
	pops := fresh(sound.Pop)
	if err := tt.Click("Copy anchor"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != "#intro" || count(sound.Pop) != pops+1 {
		t.Errorf("clipboard %q, cues %d", tt.Clipboard(), count(sound.Pop)-pops)
	}
	panics(t, "AnchorHeading anchor", func() { ui.Render(func() { AnchorHeading("Title", "") }, 10, 10, 1) })
	quiet(t, tt)
}

func TestFootnote(t *testing.T) {
	open := ui.NewSignal(false)
	changed := 0
	tt := uitest.Open(t, func() {
		Footnote(1, "A supporting note", open).OnChange(func() { changed++ })
	}, 400, 200)
	opens := fresh(sound.Open)
	if err := tt.Click("Footnote 1"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if !open.Peek() || changed != 1 || count(sound.Open) != opens+1 || !tt.HasText("A supporting note") {
		t.Errorf("open %v, changed %d, cues %d", open.Peek(), changed, count(sound.Open)-opens)
	}
	tt.ClickAt(ui.Point{X: 390, Y: 190})
	tt.Advance(2 * time.Second)
	if open.Peek() || changed != 2 || tt.HasText("A supporting note") {
		t.Errorf("dismissed %v, changed %d, texts %q", open.Peek(), changed, tt.Texts())
	}
	quiet(t, tt)
}

func TestLinkValidation(t *testing.T) {
	panics(t, "TextLink label", func() { ui.Render(func() { TextLink("", "https://example.com") }, 10, 10, 1) })
	panics(t, "TextLink URL", func() { ui.Render(func() { TextLink("Link", "") }, 10, 10, 1) })
	panics(t, "Footnote number", func() { ui.Render(func() { Footnote(0, "Note", ui.NewSignal(false)) }, 10, 10, 1) })
	panics(t, "Footnote open", func() { ui.Render(func() { Footnote(1, "Note", nil) }, 10, 10, 1) })
}

package overlay

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pressable 是一颗按钮，把它的点击次数计进 hits。
func pressable(label string, hits *int) {
	ui.ButtonBase().Label(label).Style(style.Width(120), style.Height(40)).OnClick(func() {
		*hits++
	})
}

func TestBusyVeil(t *testing.T) {
	busy, hits := ui.NewSignal(false), 0
	tt := newView(t, func() {
		BusyVeil(busy, "Saving", func() { pressable("Edit", &hits) })
	}, 400, 300)
	click(t, tt, "Edit")
	if hits != 1 || tt.HasText("Saving") {
		t.Fatalf("idle: hits %d, %q", hits, tt.Texts())
	}
	busy.Set(true)
	tt.Frame()
	if !tt.HasText("Saving") || !tt.FrameRequested() {
		t.Fatalf("busy: no veil fading in: %q", tt.Texts())
	}
	r := find(t, tt, "Edit") // the veil takes it
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if hits != 1 {
		t.Errorf("the veil let a click or key through: hits %d", hits)
	}
	busy.Set(false)
	tt.Frame()
	if !tt.FrameRequested() {
		t.Error("the veil did not fade out")
	}
	settles(t, tt, "veil gone")
	if _, ok := tt.Find("Saving"); ok {
		t.Errorf("veil stayed: %q", tt.Texts())
	}
	panics(t, "no message", func() { render(func() { BusyVeil(ui.NewSignal(true), "", func() {}) }) })
}

func TestDropOverlay(t *testing.T) {
	var files []string
	changed := 0
	center := ui.Point{X: 200, Y: 150}
	tt := newView(t, func() {
		DropOverlay(&files, DropOverlayOptions{}, func() { ui.Text("Inbox") }).OnChange(func() { changed++ })
	}, 400, 300)
	if tt.HasText("Drop files here") {
		t.Fatal("veil shown with nothing dragged")
	}
	if !tt.DragFiles(center) {
		t.Fatal("drag files over the drop zone")
	}
	tt.Frame()
	if !tt.HasText("Drop files here") {
		t.Fatalf("drag over: %q", tt.Texts())
	}
	before := baseline()
	if !tt.DropFiles(center, "a.png", "b.txt") {
		t.Fatal("drop files onto the zone")
	}
	tt.Frame()
	if !slices.Equal(files, []string{"a.png", "b.txt"}) || changed != 1 {
		t.Errorf("drop: files %q, changed %d", files, changed)
	}
	cues(t, before, sound.Drop)
	settles(t, tt, "veil gone")
	render(func() { DropOverlay(&files, DropOverlayOptions{}, func() {}) })
	panics(t, "no files", func() { render(func() { DropOverlay(nil, DropOverlayOptions{}, func() {}) }) })
}

func TestLockOverlay(t *testing.T) {
	locked, hits, changed := true, 0, 0
	tt := newView(t, func() {
		LockOverlay("Vault", &locked, LockOverlayOptions{Text: "Unlock to see notes."}, func() { pressable("Edit", &hits) }).OnChange(func() { changed++ })
	}, 400, 400)
	settles(t, tt, "locked")
	if !tt.HasText("Unlock to see notes.") {
		t.Fatalf("no lock panel: %q", tt.Texts())
	}
	r := find(t, tt, "Edit")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	tt.Frame()
	if hits != 0 {
		t.Errorf("locked content took a click")
	}
	before := baseline()
	// Tab 键跳过被锁住的内容，直接到 Unlock。
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if locked || changed != 1 {
		t.Fatalf("unlock: locked %v, changed %d", locked, changed)
	}
	cues(t, before, sound.Success)
	settles(t, tt, "unlocked")
	click(t, tt, "Edit")
	if hits != 1 {
		t.Errorf("unlocked content took no click")
	}
	// 宿主在别处重新上锁（会话超时、应用切走）：蒙层要再盖回来。旧桥只写回
	// 宿主的指针，画面听不到这一笔，内容一直点得动。
	locked = true
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	settles(t, tt, "relocked")
	if !tt.HasText("Unlock to see notes.") {
		t.Errorf("宿主写 locked 后没有再上锁: %q", tt.Texts())
	}
	r = find(t, tt, "Edit")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	tt.Frame()
	if hits != 1 {
		t.Errorf("重新上锁后内容还点得动: hits %d", hits)
	}
}

func TestPaywall(t *testing.T) {
	hits, upgrades := 0, 0
	tt := newView(t, func() {
		Paywall("Go Pro", "Charts need Pro.", PaywallOptions{OnUpgrade: func() { upgrades++ }}, func() { pressable("Chart", &hits) })
	}, 400, 400)
	settles(t, tt, "paywall")
	r := find(t, tt, "Chart")
	tt.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	before := baseline()
	click(t, tt, "Upgrade")
	if hits != 0 || upgrades != 2 {
		t.Errorf("hits %d, upgrades %d", hits, upgrades)
	}
	cues(t, before, sound.Open)
	panics(t, "no title", func() { render(func() { Paywall("", "", PaywallOptions{}, func() {}) }) })
}

func TestEmojiPicker(t *testing.T) {
	groups := []EmojiGroup{
		{"Smileys", []Emoji{{"😀", "grinning"}, {"😂", "joy"}}},
		{"Animals", []Emoji{{"🐶", "dog"}, {"🐱", "cat"}}},
	}
	chosen, changed := "", 0
	tt := newView(t, func() {
		EmojiPicker("Emoji", groups, &chosen, EmojiPickerOptions{}).OnChange(func() { changed++ })
	}, 400, 400)
	before := baseline()
	click(t, tt, "dog")
	if chosen != "🐶" || changed != 1 {
		t.Fatalf("pick: %q, changed %d", chosen, changed)
	}
	cues(t, before, sound.Select)
	click(t, tt, "Emoji")
	tt.Type("ca")
	tt.Frame()
	if _, ok := tt.Find("dog"); ok || !tt.HasText("Animals") {
		t.Errorf("search ca: %q", tt.Texts())
	}
	if _, ok := tt.Find("Smileys"); ok {
		t.Errorf("a group without matches stayed")
	}
	find(t, tt, "cat")
	tt.Type("zz")
	tt.Frame()
	if !tt.HasText("No emoji found") {
		t.Errorf("no matches: %q", tt.Texts())
	}
	panics(t, "twin names", func() {
		render(func() {
			s := ""
			EmojiPicker("x", []EmojiGroup{{"A", []Emoji{{"🐶", "dog"}}}, {"B", []Emoji{{"🐕", "dog"}}}}, &s, EmojiPickerOptions{})
		})
	})
}

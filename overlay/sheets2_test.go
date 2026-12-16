package overlay

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// pull 按帧分步从一个点拖动，然后松开。
func pull(tt *ui.Tester, x, y, dx, dy float32, steps int) {
	tt.Press(ui.Point{X: x, Y: y}, 0)
	for i := 1; i <= steps; i++ {
		tt.MoveTo(ui.Point{X: x + dx*float32(i)/float32(steps), Y: y + dy*float32(i)/float32(steps)})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Release(ui.Point{X: x + dx, Y: y + dy})
	tt.Frame()
}

func TestShareSheet(t *testing.T) {
	targets := []ShareTarget{{"Mail", "mail"}, {"Messages", "message-circle"}}
	chosen, open, changed := -1, true, 0
	tt := newView(t, func() {
		ShareSheet("Share", "https://iotgo-mygo.dev/a", targets, &chosen, &open, ShareSheetOptions{}).OnChange(func() { changed++ })
	}, 500, 500)
	settles(t, tt, "sheet")
	before := baseline()
	click(t, tt, "Copy link")
	tt.Frame()
	if tt.Clipboard() != "https://iotgo-mygo.dev/a" || !tt.HasText("Copied") || changed != 1 {
		t.Fatalf("copy: clipboard %q, changed %d, %q", tt.Clipboard(), changed, tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("Copied") {
		t.Error("Copied stayed")
	}
	click(t, tt, "Messages")
	if chosen != 1 || open || changed != 2 {
		t.Errorf("share: chosen %d, open %v, changed %d", chosen, open, changed)
	}
	cues(t, before, sound.Pop, sound.Pop)
	panics(t, "no link", func() {
		render(func() { ch, o := -1, true; ShareSheet("x", "", targets, &ch, &o, ShareSheetOptions{}) })
	})
}

func TestActionSheet(t *testing.T) {
	actions := []MenuItem{{"Archive", "archive", "", "", false}, {"Delete", "trash-2", "", "", false}}
	chosen, open := -1, true
	tt := newView(t, func() {
		ActionSheet("Message", actions, &chosen, &open, ActionSheetOptions{})
	}, 500, 500)
	settles(t, tt, "sheet")
	before := baseline()
	click(t, tt, "Delete")
	if chosen != 1 || open {
		t.Fatalf("pick: chosen %d, open %v", chosen, open)
	}
	open = true
	tt.Frame()
	settles(t, tt, "reopened")
	click(t, tt, "Cancel")
	if chosen != 1 || open {
		t.Errorf("cancel: chosen %d, open %v", chosen, open)
	}
	cues(t, before, sound.Select, sound.Close)
}

func TestMiniPlayer(t *testing.T) {
	th := ui.LightTheme()
	playing, progress, changed := false, float32(0.5), 0
	tt := newView(t, func() {
		MiniPlayer("Song", "Band", &playing, &progress, MiniPlayerOptions{}).OnChange(func() { changed++ })
	}, 400, 200)
	if !tt.FrameRequested() {
		t.Fatal("no slide up")
	}
	settles(t, tt, "player")
	r := find(t, tt, "Song")
	// 标签条坐在底边框那一行的上面。
	lit, y := 0, int(r.Y+r.H)-2
	for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
		if p := tt.Image().RGBAAt(x, y); p.R == th.Accent.R && p.G == th.Accent.G && p.B == th.Accent.B {
			lit++
		}
	}
	if w := int(r.W) - 16; lit < w*4/10 || lit > w*6/10 {
		t.Errorf("progress lit %d of %d px, want half", lit, w)
	}
	before := baseline()
	click(t, tt, "Play")
	click(t, tt, "Pause")
	if playing || changed != 2 {
		t.Errorf("toggle twice: playing %v, changed %d", playing, changed)
	}
	cues(t, before, sound.Toggle, sound.Toggle)
	panics(t, "progress 2", func() {
		render(func() { p := false; q := float32(2); MiniPlayer("x", "", &p, &q, MiniPlayerOptions{}) })
	})
}

// 宿主把进度往后推，条子得跟着长。progress 原先是个普通数，动画的读数里一个信号
// 都没有，登记那一趟就定住了——后台把歌放到九成，屏上仍是装配那一刻的比例。
func TestMiniPlayerProgressFollowsHost(t *testing.T) {
	th := ui.LightTheme()
	playing, progress := false, float32(0.1)
	tt := newView(t, func() {
		MiniPlayer("Song", "Band", &playing, &progress, MiniPlayerOptions{})
	}, 400, 200)
	settles(t, tt, "player")
	r := find(t, tt, "Song")
	lit := func() int {
		n, y := 0, int(r.Y+r.H)-2
		for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
			if p := tt.Image().RGBAAt(x, y); p.R == th.Accent.R && p.G == th.Accent.G && p.B == th.Accent.B {
				n++
			}
		}
		return n
	}
	before := lit()
	progress = 0.9
	tt.Advance(2 * time.Second)
	after := lit()
	if after <= before+after/5 {
		t.Errorf("推进到九成后亮着的像素从 %d 变到 %d：条子没跟宿主的新进度", before, after)
	}
}

func TestFloatingPanel(t *testing.T) {
	at, changed := ui.Point{}, 0
	tt := newView(t, func() {
		FloatingPanel("Tools", &at, FloatingPanelOptions{Height: 300}, func() { ui.Text("Brush") }).OnChange(func() { changed++ })
	}, 400, 300)
	settles(t, tt, "panel")
	r := find(t, tt, "Brush")
	before := baseline()
	pull(tt, r.X+4, r.Y+4, 100, 50, 10)
	settles(t, tt, "moved")
	if at.X < 98 || at.X > 102 || at.Y < 48 || at.Y > 52 || changed != 1 {
		t.Fatalf("drag: at %+v, changed %d", at, changed)
	}
	pull(tt, r.X+104, r.Y+54, 600, 0, 10)
	settles(t, tt, "sprung back")
	if edge := 400 - ui.LightTheme().Space(60); at.X < edge-1 || at.X > edge+1 {
		t.Errorf("past the edge: at %+v, want x %v", at, edge)
	}
	cues(t, before, sound.Drop, sound.Drop)
	// 宿主把自己的点位挪回左边（恢复记住的位置、程序化对齐）：面板得跟着走。
	// 桥只有写回没有轮询时，画面冻在拖过的那一点，宿主怎么改都没人听见。
	from, was := find(t, tt, "Brush"), at
	at = ui.Point{X: 12, Y: 4}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	settles(t, tt, "host moved")
	// 位移要正好等于宿主写的差值：旧断言只钉「至少挪了 60px」，而这一段实测要挪 148px，
	// 桥只跟一半（74px）它照样报绿，所以现往两头都钉。
	to := find(t, tt, "Brush")
	if got, want := from.X-to.X, was.X-at.X; got < want-2 || got > want+2 {
		t.Errorf("宿主把 at 从 %+v 写到 %+v，面板挪了 %v，应挪 %v", was, at, got, want)
	}
}

// 宿主记住的上一次位置（非零 at）得坐得住：装配那一轮 room 量不到盒子，界限被写成
// {0,0}，紧接着 Draggable 绑 offset 就把位置夹回原点，还把这个 0 写回宿主的指针。
func TestFloatingPanelKeepsPlace(t *testing.T) {
	at := ui.Point{X: 60, Y: 30}
	tt := newView(t, func() {
		FloatingPanel("Tools", &at, FloatingPanelOptions{Height: 300}, func() { ui.Text("Brush") })
	}, 400, 300)
	settles(t, tt, "panel")
	// root 带 1 DIP 边框，所以面板落在 at 外一格；夹回原点时它会在 (1,1)。
	if r := find(t, tt, "Tools"); r.X < 60 || r.X > 62 || r.Y < 30 || r.Y > 32 {
		t.Errorf("宿主记住的点位没坐住，面板在 %+v", r)
	}
	if at != (ui.Point{X: 60, Y: 30}) {
		t.Errorf("面板把宿主的指针改成了 %+v", at)
	}
}

func TestPiPBox(t *testing.T) {
	corner, changed := 0, 0
	tt := newView(t, func() {
		PiPBox("Call", &corner, PiPBoxOptions{Height: 300}, func() { ui.Text("Ada") }).OnChange(func() { changed++ })
	}, 400, 300)
	settles(t, tt, "box")
	before := baseline()
	pull(tt, 92, 60, 200, 170, 10)
	settles(t, tt, "thrown")
	if corner != 3 || changed != 1 {
		t.Fatalf("drag to bottom right: corner %d, changed %d", corner, changed)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	tt.Frame()
	if corner != 2 {
		t.Errorf("Left: corner %d", corner)
	}
	cues(t, before, sound.Drop, sound.Drop)
	panics(t, "corner 4", func() { render(func() { k := 4; PiPBox("x", &k, PiPBoxOptions{}, func() {}) }) })
}

func TestSheetStack(t *testing.T) {
	titles := []string{"Settings", "Account", "Password"}
	depth, changed := 0, 0
	tt := newView(t, func() {
		SheetStack(titles, &depth, func(i int) {
			ui.Text(titles[i] + " body")
			btn := ui.ButtonBase().Label("Deeper "+titles[i]).Style(style.Width(120), style.Height(32))
			btn.OnClick(func() { depth++ })
		}, SheetStackOptions{}).OnChange(func() { changed++ })
	}, 500, 600)
	before := baseline()
	depth = 1
	tt.Frame()
	settles(t, tt, "first sheet")
	click(t, tt, "Deeper Settings")
	if depth != 2 || !tt.FrameRequested() {
		t.Fatalf("push: depth %d, moving %v", depth, tt.FrameRequested())
	}
	settles(t, tt, "second sheet")
	if !tt.HasText("Account body") {
		t.Fatalf("second sheet %q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if depth != 1 || changed != 1 {
		t.Fatalf("Escape: depth %d, changed %d", depth, changed)
	}
	settles(t, tt, "popped")
	click(t, tt, "Close")
	if depth != 0 || changed != 2 {
		t.Errorf("close: depth %d, changed %d", depth, changed)
	}
	cues(t, before, sound.Open, sound.Open, sound.Close, sound.Close)
	panics(t, "too deep", func() {
		render(func() { d := 4; SheetStack(titles, &d, func(int) {}, SheetStackOptions{}) })
	})
}

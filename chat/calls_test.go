package chat

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCallBanner(t *testing.T) {
	joined := false
	tt := ui.NewTester(padded(func() { CallBanner("Call in progress", &joined, CallBannerOptions{}) }), 500, 200)
	tt.Frame()
	if !moves(tt, 200*time.Millisecond) {
		t.Error("beacon does not pulse")
	}
	before := baseline()
	click(t, tt, "Join")
	if !joined || !tt.HasText("Leave") {
		t.Fatalf("joined %v texts %q", joined, tt.Texts())
	}
	cues(t, before, sound.Tap)
	click(t, tt, "Leave")
	if joined {
		t.Errorf("joined %v", joined)
	}
	panics(t, "no title", func() { render(func() { CallBanner("", &joined, CallBannerOptions{}) }) })
}

func TestJumpToLatest(t *testing.T) {
	tt := ui.NewTester(padded(func() { JumpToLatest(0, JumpToLatestOptions{}) }), 400, 200)
	tt.Frame()
	if tt.HasText("new message") {
		t.Errorf("pill shown at zero: %q", tt.Texts())
	}
	pill := ui.NewTester(padded(func() { JumpToLatest(3, JumpToLatestOptions{}) }), 400, 200)
	settles(t, pill, "pill")
	before := baseline()
	click(t, pill, "3 new messages")
	cues(t, before, sound.Tap)
	one := ui.NewTester(padded(func() { JumpToLatest(1, JumpToLatestOptions{}) }), 400, 200)
	one.Frame()
	if !one.HasText("1 new message") {
		t.Errorf("texts %q", one.Texts())
	}
	panics(t, "negative count", func() { render(func() { JumpToLatest(-1, JumpToLatestOptions{}) }) })
}

func TestMessageStatus(t *testing.T) {
	retried := 0
	tt := ui.NewTester(padded(func() { MessageStatus(Sending, func() { retried++ }, MessageStatusOptions{}) }), 400, 200)
	tt.Frame()
	if !moves(tt, 200*time.Millisecond) {
		t.Error("clock does not spin")
	}
	quiet := baseline()
	failed := ui.NewTester(padded(func() { MessageStatus(Failed, func() { retried++ }, MessageStatusOptions{}) }), 400, 200)
	settles(t, failed, "status")
	cues(t, quiet)
	before := baseline()
	click(t, failed, "Retry")
	if retried != 1 {
		t.Errorf("retried %d", retried)
	}
	cues(t, before, sound.Send)
	panics(t, "nil retry", func() { render(func() { MessageStatus(Sending, nil, MessageStatusOptions{}) }) })
	panics(t, "unknown state", func() {
		render(func() { MessageStatus(9, func() {}, MessageStatusOptions{}) })
	})
}

func TestTranslate(t *testing.T) {
	shown := false
	tt := ui.NewTester(padded(func() {
		Translate("See you at noon", "On se voit à midi", &shown, TranslateOptions{})
	}), 500, 300)
	settles(t, tt, "translate")
	before := baseline()
	click(t, tt, "Show translation")
	if !shown {
		t.Fatal("translation not shown")
	}
	settles(t, tt, "translate")
	if !tt.HasText("On se voit à midi") || tt.HasText("See you at noon") {
		t.Errorf("texts %q", tt.Texts())
	}
	cues(t, before, sound.Toggle)
	click(t, tt, "Show original")
	settles(t, tt, "translate")
	if !tt.HasText("See you at noon") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "empty original", func() {
		render(func() { Translate("", "x", &shown, TranslateOptions{}) })
	})
}

func TestCodeMessage(t *testing.T) {
	code := "fmt.Println(\"hi\")"
	tt := ui.NewTester(padded(func() {
		CodeMessage("go", code, CodeMessageOptions{})
	}), 500, 300)
	settles(t, tt, "code")
	before := baseline()
	click(t, tt, "Copy")
	if tt.Clipboard() != code {
		t.Errorf("clipboard %q", tt.Clipboard())
	}
	cues(t, before, sound.Pop)
	panics(t, "no code", func() { render(func() { CodeMessage("go", "", CodeMessageOptions{}) }) })
}

func TestMarkdownMessage(t *testing.T) {
	m := Message{Sender: "Ana", Text: "**Bold** and `code`", At: now}
	tt := ui.NewTester(padded(func() { MarkdownMessage(m) }), 500, 300)
	settles(t, tt, "markdown")
	joined := strings.Join(tt.Texts(), " ")
	if !strings.Contains(joined, "Bold") || !strings.Contains(joined, "code") {
		t.Errorf("texts %q", joined)
	}
	fenced := ui.NewTester(padded(func() {
		MarkdownMessage(Message{Sender: "Ana", Text: "```go\nfmt.Println(1)\n```", At: now})
	}), 500, 300)
	settles(t, fenced, "fenced")
	recent := baseline()
	click(t, fenced, "Copy")
	if fenced.Clipboard() != "fmt.Println(1)\n" {
		t.Errorf("clipboard %q", fenced.Clipboard())
	}
	cues(t, recent, sound.Pop)
	linked := ui.NewTester(padded(func() {
		MarkdownMessage(Message{Sender: "Ana", Text: "[Read docs](https://example.com/docs)", At: now})
	}), 500, 300)
	settles(t, linked, "linked")
	again := baseline()
	r := find(t, linked, "Read docs") // the message layer hits first
	linked.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if got := linked.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com/docs" {
		t.Errorf("opened %v", got)
	}
	cues(t, again, sound.Open)
	src := "[Jump to target](#target)\n\n" + strings.Repeat("A filler paragraph.\n\n", 20) + "# Target\n"
	st := ui.NewScrollState()
	scrolled := ui.NewTester(func() {
		ui.Column().Style(style.Padding(10)).Children(func() {
			ui.ScrollView().Style(style.Height(150)).TrackScroll(st).Children(func() {
				MarkdownMessage(Message{Sender: "Ana", Text: src, At: now})
			})
		})
	}, 400, 300)
	scrolled.Advance(2 * time.Second)
	third := baseline()
	r = find(t, scrolled, "Jump to target")
	scrolled.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	scrolled.Advance(time.Second)
	if st.Y() <= 0 {
		t.Errorf("anchor did not scroll: Y %v of %v", st.Y(), st.MaxY())
	}
	cues(t, third, sound.Open)
	flat := "[Jump to target](#target)\n\nBeginning.\n\n" + strings.Repeat("A filler paragraph.\n\n", 20) + "# !!!\n\nDestination.\n"
	st2 := ui.NewScrollState()
	quiet := ui.NewTester(func() {
		ui.Column().Style(style.Padding(10)).Children(func() {
			ui.ScrollView().Style(style.Height(150)).TrackScroll(st2).Children(func() {
				MarkdownMessage(Message{Sender: "Ana", Text: flat, At: now})
			})
		})
	}, 400, 300)
	quiet.Advance(2 * time.Second)
	if st2.Y() != 0 {
		t.Errorf("empty slug scrolled without a click: Y %v", st2.Y())
	}
	hd := ui.NewTester(padded(func() {
		MarkdownMessage(Message{Sender: "Ana", Text: "# See [Read docs](https://example.com/docs)", At: now})
	}), 500, 300)
	settles(t, hd, "heading")
	fourth := baseline()
	// 1.0 的 Markdown 把整段标题画成一枚文本，链接是段内的一段：按位置点。
	join := find(t, hd, "See Read docs")
	hd.ClickAt(ui.Point{X: join.X + join.W*0.75, Y: join.Y + join.H/2})
	if got := hd.OpenedURLs(); len(got) != 1 {
		t.Errorf("heading link opened %v", got)
	}
	cues(t, fourth, sound.Open)
	dup := "Go [Jump](#target) now.\n\n# Target\n\n" + strings.Repeat("A filler paragraph.\n\n", 30) + "# Target\n"
	st3 := ui.NewScrollState()
	dups := ui.NewTester(func() {
		ui.Column().Style(style.Padding(10)).Children(func() {
			ui.ScrollView().Style(style.Height(150)).TrackScroll(st3).Children(func() {
				MarkdownMessage(Message{Sender: "Ana", Text: dup, At: now})
			})
		})
	}, 400, 300)
	dups.Advance(2 * time.Second)
	// 段落也是一枚文本，链接只是其中一段：按位置点「Jump」。
	goJump := find(t, dups, "Go Jump now.")
	dups.ClickAt(ui.Point{X: goJump.X + goJump.W*0.3, Y: goJump.Y + goJump.H/2})
	dups.Advance(time.Second)
	// 1.0 把锚点那一节顶到滚动容器的上沿：落点就在开头一段之下，
	// 而不是后面那一节（那要滚到几百点去）。
	if y := st3.Y(); y <= 0 || y > 100 {
		t.Errorf("duplicate headings jumped to Y %v of %v, want the first", y, st3.MaxY())
	}
	panics(t, "bad message", func() { render(func() { MarkdownMessage(Message{Sender: "a"}) }) })
}

func TestHoldToRecord(t *testing.T) {
	recording, cancelled := false, 0
	tt := ui.NewTester(padded(func() {
		HoldToRecord("Voice note", &recording, func() { cancelled++ }, HoldToRecordOptions{})
	}), 400, 200)
	settles(t, tt, "recorder")
	before := baseline()
	r := find(t, tt, "Voice note")
	x, y := r.X+r.W/2, r.Y+r.H/2
	press(tt, x, y)
	tt.Frame()
	if !recording {
		t.Fatal("recording did not start")
	}
	release(tt, x, y)
	tt.Frame()
	if recording {
		t.Fatal("recording did not stop")
	}
	press(tt, x, y)
	tt.Frame()
	move(tt, x, y-100)
	tt.Frame()
	if recording || cancelled != 1 {
		t.Fatalf("teleport slide: recording %v cancelled %d", recording, cancelled)
	}
	release(tt, x, y-100)
	tt.Frame()
	press(tt, x, y)
	tt.Frame()
	for range 10 {
		move(tt, x, y-10)
		tt.Frame()
		tt.Advance(30 * time.Millisecond)
		y -= 10
	}
	if recording || cancelled != 2 {
		t.Fatalf("gradual slide: recording %v cancelled %d", recording, cancelled)
	}
	release(tt, x, y)
	tt.Frame()
	cues(t, before, sound.Toggle, sound.Toggle, sound.Toggle, sound.Close, sound.Toggle, sound.Close)
	panics(t, "nil cancel", func() {
		render(func() { HoldToRecord("x", &recording, nil, HoldToRecordOptions{}) })
	})
}

func TestChatHeader(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		ChatHeader("Ana Reyes", "Online", nil, ChatHeaderOptions{})
	}), 500, 200)
	settles(t, tt, "header")
	before := baseline()
	click(t, tt, "Voice call")
	click(t, tt, "Video call")
	cues(t, before, sound.Tap, sound.Tap)
	panics(t, "no status", func() {
		render(func() { ChatHeader("Ana", "", nil, ChatHeaderOptions{}) })
	})
}

func TestChatWindow(t *testing.T) {
	list := sample()
	var sent []string
	tt := ui.NewTester(func() {
		ChatWindow("Ana Reyes", "Online", list, func(s string) { sent = append(sent, s) }, ChatWindowOptions{Height: 300})
	}, 500, 600)
	settles(t, tt, "window")
	if !tt.HasText("Online") || !tt.HasText("Morning!") {
		t.Fatalf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Message")
	tt.Type("on my way")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if len(sent) != 1 || sent[0] != "on my way" {
		t.Fatalf("sent %q", sent)
	}
	cues(t, before, sound.Send)
	again := baseline()
	click(t, tt, "Voice call")
	click(t, tt, "Attach")
	cues(t, again, sound.Tap, sound.Tap)
	panics(t, "nil send", func() {
		render(func() { ChatWindow("Ana", "Online", list, nil, ChatWindowOptions{}) })
	})
}

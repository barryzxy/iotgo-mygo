package chat

import (
	"slices"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func sample() []Message {
	return []Message{
		{Sender: "Ana", Text: "Morning!", At: now},
		{Sender: "Ana", Text: "Lunch at noon?", At: now.Add(time.Minute)},
		{Sender: "me", Text: "Sure", Mine: true, At: now.Add(2 * time.Minute)},
	}
}

func TestMessageList(t *testing.T) {
	list := sample()
	tt := ui.NewTester(padded(func() { MessageList("Chat", list, MessageListOptions{}) }), 500, 400)
	settles(t, tt, "list")
	if n := count(tt, "Ana"); n != 1 {
		t.Errorf("sender shown %d times, want once per group", n)
	}
	a, b := find(t, tt, "Morning!"), find(t, tt, "Sure")
	if a.X >= b.X {
		t.Errorf("theirs at %v, mine at %v: mine should sit right", a.X, b.X)
	}
	before := baseline()
	// 1.0 的视图只装配一次：新的一行要交给一个新的 tester，而不是再画一遍。
	grown := append(slices.Clone(list), Message{Sender: "Ana", Text: "Great", At: now.Add(20 * time.Minute)})
	more := ui.NewTester(padded(func() { MessageList("Chat", grown, MessageListOptions{}) }), 500, 400)
	settles(t, more, "list")
	if n := count(more, "Ana"); n != 2 {
		t.Errorf("sender shown %d times after a new group, want 2", n)
	}
	cues(t, before)
	quiet := baseline()
	mine := append(slices.Clone(grown), Message{Sender: "me", Text: "Bye", Mine: true, At: now.Add(21 * time.Minute)})
	next := ui.NewTester(padded(func() { MessageList("Chat", mine, MessageListOptions{}) }), 500, 400)
	settles(t, next, "list")
	cues(t, quiet)
	panics(t, "no label", func() { render(func() { MessageList("", list, MessageListOptions{}) }) })
	panics(t, "bad message", func() {
		render(func() { MessageList("x", []Message{{Sender: "a"}}, MessageListOptions{}) })
	})
	panics(t, "negative height", func() {
		render(func() { MessageList("x", list, MessageListOptions{Height: -1}) })
	})
}

func TestConversationList(t *testing.T) {
	items := []Conversation{
		{Name: "Ana Reyes", Last: "See you", At: now, Unread: 2},
		{Name: "Kai Mori", Last: "ok", At: now.Add(-time.Hour)},
		{Name: "Team", Last: "Standup moved", At: now.Add(-2 * time.Hour), Avatar: red},
	}
	selected := -1
	tt := ui.NewTester(padded(func() {
		ConversationList("Chats", items, &selected)
	}), 500, 400)
	settles(t, tt, "rows")
	if !tt.HasText("2") {
		t.Errorf("no unread count in %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Kai Mori")
	if selected != 1 {
		t.Fatalf("selected %d", selected)
	}
	click(t, tt, "Kai Mori")
	cues(t, before, sound.Select)
	panics(t, "no items", func() { render(func() { ConversationList("x", nil, &selected) }) })
	panics(t, "no time", func() {
		render(func() { ConversationList("x", []Conversation{{Name: "a"}}, &selected) })
	})
}

func TestChatSearch(t *testing.T) {
	list := sample()
	query, jump := "", -1
	tt := ui.NewTester(padded(func() {
		ChatSearch("Search", list, &query, &jump, ChatSearchOptions{})
	}), 500, 400)
	settles(t, tt, "search")
	tt.Key(0, ui.KeyTab)
	tt.Type("lunch")
	tt.Frame()
	if query != "lunch" {
		t.Fatalf("query %q", query)
	}
	settles(t, tt, "hits")
	before := baseline()
	click(t, tt, "Lunch at noon?")
	if jump != 1 {
		t.Errorf("jump %d", jump)
	}
	cues(t, before, sound.Select)
	// 宿主的写入由镜像轮询带进来，推进一拍才轮到画面。
	query = "zzz"
	tt.Advance(50 * time.Millisecond)
	settles(t, tt, "empty")
	if !tt.HasText("No messages match") || tt.HasText("Lunch at noon?") {
		t.Errorf("texts %q", tt.Texts())
	}
	panics(t, "nil jump", func() {
		render(func() { ChatSearch("x", list, &query, nil, ChatSearchOptions{}) })
	})
}

func TestPinned(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		Pinned("Ana", "Standup at 10", PinnedOptions{})
	}), 500, 200)
	settles(t, tt, "bar")
	before := baseline()
	click(t, tt, "Pinned message")
	cues(t, before, sound.Tap)
	panics(t, "no text", func() { render(func() { Pinned("a", "", PinnedOptions{}) }) })
}

func TestMessageMenu(t *testing.T) {
	chosen := -1
	tt := ui.NewTester(padded(func() {
		MessageMenu("Message", &chosen, MessageMenuOptions{}, func() {
			shell(false).Children(func() { ui.Text("Can you review the deck?") })
		})
	}), 500, 300)
	settles(t, tt, "message")
	if _, ok := tt.Find("Reply"); ok {
		t.Error("menu shown before hover")
	}
	r := find(t, tt, "Can you review the deck?")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Frame()
	settles(t, tt, "menu")
	before := baseline()
	click(t, tt, "Reply")
	if chosen != 0 {
		t.Fatalf("chosen %d", chosen)
	}
	cues(t, before, sound.Tap)
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	tt.Frame()
	settles(t, tt, "menu")
	if _, ok := tt.Find("Reply"); ok {
		t.Error("menu stays after the pointer leaves")
	}
	panics(t, "nil content", func() {
		render(func() { MessageMenu("x", &chosen, MessageMenuOptions{}, nil) })
	})
	chosen = -1
	short := ui.NewTester(func() {
		ui.Column().Style(s.Padding(150)).Children(func() {
			MessageMenu("Short", &chosen, MessageMenuOptions{}, func() { ui.Text("Hi") })
		})
	}, 500, 400)
	short.Advance(2 * time.Second)
	r = find(t, short, "Hi")
	short.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	short.Frame()
	short.Advance(2 * time.Second)
	click(t, short, "Reply")
	if chosen != 0 {
		t.Errorf("short message: chosen %d, want 0", chosen)
	}
}

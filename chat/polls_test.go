package chat

import (
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestPollMessage(t *testing.T) {
	options := []string{"Pizza", "Sushi"}
	votes := []int{1, 2}
	chosen := 1
	tt := ui.NewTester(padded(func() {
		PollMessage("Lunch?", options, &votes, &chosen, PollMessageOptions{})
	}), 500, 300)
	settles(t, tt, "poll")
	if !tt.HasText("67%") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Pizza")
	if chosen != 0 || votes[0] != 2 || votes[1] != 1 {
		t.Fatalf("chosen %d votes %v", chosen, votes)
	}
	cues(t, before, sound.Select)
	settles(t, tt, "poll")
	if !tt.HasText("67%") || !tt.HasText("33%") || !tt.HasText("3 votes") {
		t.Errorf("texts %q", tt.Texts())
	}
	click(t, tt, "Pizza")
	if votes[0] != 2 {
		t.Errorf("revote on the same option: votes %v", votes)
	}
	panics(t, "votes out of step", func() {
		v := []int{1}
		render(func() { PollMessage("q", options, &v, &chosen, PollMessageOptions{}) })
	})
	panics(t, "negative vote", func() {
		v := []int{-1, 0}
		render(func() { PollMessage("q", options, &v, &chosen, PollMessageOptions{}) })
	})
	panics(t, "empty option", func() {
		v := []int{0, 0}
		render(func() { PollMessage("q", []string{"a", ""}, &v, &chosen, PollMessageOptions{}) })
	})
	panics(t, "chosen without a vote", func() {
		v := []int{0, 1}
		n := 0
		render(func() { PollMessage("q", options, &v, &n, PollMessageOptions{}) })
	})
}

func TestChannelList(t *testing.T) {
	channels := []Channel{{Name: "general", Unread: 2}, {Name: "random"}, {Name: "design", Unread: 1}}
	selected := 0
	tt := ui.NewTester(padded(func() {
		ChannelList("Channels", channels, &selected)
	}), 400, 300)
	settles(t, tt, "channels")
	before := baseline()
	click(t, tt, "random")
	if selected != 1 {
		t.Fatalf("selected %d", selected)
	}
	click(t, tt, "random")
	cues(t, before, sound.Select)
	panics(t, "negative unread", func() {
		render(func() { ChannelList("x", []Channel{{Name: "a", Unread: -1}}, &selected) })
	})
}

func TestMembers(t *testing.T) {
	online, offline := []string{"Ana", "Kai"}, []string{"Bo"}
	chosen := -1
	tt := ui.NewTester(padded(func() {
		Members("Members", online, offline, &chosen, MembersOptions{})
	}), 400, 300)
	settles(t, tt, "members")
	if !tt.HasText("Online · 2") || !tt.HasText("Offline · 1") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Bo")
	if chosen != 2 {
		t.Fatalf("chosen %d", chosen)
	}
	cues(t, before, sound.Tap)
	panics(t, "no members", func() {
		render(func() { Members("x", nil, nil, &chosen, MembersOptions{}) })
	})
	panics(t, "empty name", func() {
		render(func() { Members("x", []string{""}, nil, &chosen, MembersOptions{}) })
	})
}

func TestOnlineBar(t *testing.T) {
	names := []string{"Ana Reyes"}
	tt := ui.NewTester(padded(func() { OnlineBar("Online", names) }), 400, 200)
	tt.Frame()
	settles(t, tt, "bar")
	if !tt.HasText("AR") {
		t.Errorf("texts %q", tt.Texts())
	}
	// 1.0 的视图只装配一次：多一个人就是再建一个。
	more := ui.NewTester(padded(func() { OnlineBar("Online", append(names, "Kai Mori")) }), 400, 200)
	settles(t, more, "bar")
	if !more.HasText("KM") || !more.HasText("AR") {
		t.Errorf("texts %q", more.Texts())
	}
	panics(t, "duplicate names", func() {
		render(func() { OnlineBar("x", []string{"a", "a"}) })
	})
	panics(t, "no names", func() { render(func() { OnlineBar("x", nil) }) })
}

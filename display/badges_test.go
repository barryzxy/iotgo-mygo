package display

import (
	"fmt"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestBadge(t *testing.T) {
	for _, variant := range []BadgeVariant{BadgeNeutral, BadgeAccent, BadgeSuccess, BadgeWarning, BadgeDanger} {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			tt := ui.NewTester(func() { Badge("Live", BadgeOptions{Variant: variant}) }, 300, 200)
			settles(t, tt, "Badge")
			find(t, tt, "Live")
		})
	}
	panics(t, "Badge variant", func() {
		ui.Render(func() { Badge("Live", BadgeOptions{Variant: BadgeVariant(9)}) }, 10, 10, 1)
	})
}

func TestDotBadge(t *testing.T) {
	tt := ui.NewTester(func() {
		DotBadge(DotBadgeOptions{}, func() { ui.Text("Inbox") })
	}, 300, 200)
	settles(t, tt, "DotBadge")
	find(t, tt, "Inbox")
}

func TestCountBadge(t *testing.T) {
	count := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		CountBadge(count.Get, func() { ui.Text("Inbox") })
	}, 300, 200)
	count.Set(120)
	tt.Frame()
	settles(t, tt, "CountBadge")
	find(t, tt, "99+")
	panics(t, "CountBadge count", func() { ui.Render(func() { CountBadge(func() int { return -1 }, func() {}) }, 10, 10, 1) })
}

func TestStatusBadge(t *testing.T) {
	live := ui.NewSignal(false)
	tt := ui.NewTester(func() { StatusBadge("Deploy", live.Get) }, 300, 200)
	find(t, tt, "Deploy")
	live.Set(true)
	tt.Frame()
	if !tt.FrameRequested() && !tt.Animating() {
		t.Error("live dot did not pulse")
	}
	live.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FrameRequested() {
		t.Error("offline dot kept pulsing")
	}
}

func TestTag(t *testing.T) {
	tt := ui.NewTester(func() { Tag("Design", TagOptions{Icon: "tag"}) }, 300, 200)
	settles(t, tt, "Tag")
	find(t, tt, "Design")
}

func TestRemovableTag(t *testing.T) {
	visible := ui.NewSignal(true)
	tt := ui.NewTester(func() {
		RemovableTag("Docs", visible.Get, func() { visible.Set(false) })
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Remove Docs"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "RemovableTag exit")
	if visible.Get() || !appended(before, sound.Delete) || tt.HasText("Docs") {
		t.Errorf("visible %v, texts %q", visible.Get(), tt.Texts())
	}
	panics(t, "RemovableTag state", func() { ui.Render(func() { RemovableTag("Docs", nil, nil) }, 10, 10, 1) })
}

func TestChip(t *testing.T) {
	tt := ui.NewTester(func() { Chip("Ada", testBitmap()) }, 300, 200)
	r := find(t, tt, "Ada")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	settles(t, tt, "Chip hover")
	panics(t, "Chip avatar", func() { ui.Render(func() { Chip("Ada", nil) }, 10, 10, 1) })
}

func TestAvatar(t *testing.T) {
	tt := ui.NewTester(func() { Avatar("Crychic UI", nil) }, 300, 200)
	settles(t, tt, "Avatar initials")
	find(t, tt, "CU")
	panics(t, "Avatar name", func() { ui.Render(func() { Avatar(" ", nil) }, 10, 10, 1) })
}

func TestAvatarImage(t *testing.T) {
	tt := ui.NewTester(func() { Avatar("Ada", testBitmap()) }, 300, 200)
	settles(t, tt, "Avatar image")
	if tt.HasText("AD") {
		t.Error("image avatar still shows initials")
	}
}

func TestAvatarLateImage(t *testing.T) {
	var image *ui.Bitmap
	tt := ui.NewTester(func() { Avatar("Ada", image) }, 300, 200)
	settles(t, tt, "Avatar initials")
	image = testBitmap()
	tt.Frame()
	settles(t, tt, "Avatar image fade")
	if tt.HasText("AD") {
		t.Error("initials remain after the image arrived")
	}
}

func TestAvatarGroup(t *testing.T) {
	tt := ui.NewTester(func() {
		AvatarGroup([]string{"Ada Lovelace", "Grace Hopper", "Alan Turing", "Katherine Johnson"}, AvatarGroupOptions{Max: 3})
	}, 400, 200)
	settles(t, tt, "AvatarGroup arrival")
	more := find(t, tt, "+1")
	second := find(t, tt, "GH")
	tt.MoveTo(ui.Point{X: second.X + second.W/2, Y: second.Y + second.H/2})
	settles(t, tt, "AvatarGroup spread")
	if got := find(t, tt, "+1").X; got <= more.X {
		t.Errorf("group did not spread: %v to %v", more.X, got)
	}
}

func TestAvatarStatus(t *testing.T) {
	status := PresenceOffline
	tt := ui.NewTester(func() { AvatarStatus("Ada", nil, status) }, 300, 200)
	settles(t, tt, "AvatarStatus arrival")
	status = PresenceBusy
	tt.Frame()
	settles(t, tt, "AvatarStatus color")
	panics(t, "AvatarStatus status", func() {
		ui.Render(func() { AvatarStatus("Ada", nil, PresenceStatus(9)) }, 10, 10, 1)
	})
}

func TestPersona(t *testing.T) {
	tt := ui.NewTester(func() { Persona("Ada Lovelace", "Engineer", nil) }, 400, 200)
	settles(t, tt, "Persona")
	find(t, tt, "Ada Lovelace")
	find(t, tt, "Engineer")
}

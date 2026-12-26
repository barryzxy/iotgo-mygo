package button

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestChipButton(t *testing.T) {
	on := false
	tt := uitest.Open(t, func() {
		ChipButton("Active", &on)
	}, 300, 200)
	before := baseline()
	if err := tt.Click("Active"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "ChipButton")
	if !on || !appended(before, sound.Toggle) {
		t.Errorf("on %v", on)
	}
	panics(t, "ChipButton state", func() { ui.Render(func() { ChipButton("Active", nil) }, 10, 10, 1) })
	quiet(t, tt)
}

// 宿主在别处把这一格拨成 true（比如一键全选把这一项也勾上了）：药丸得亮起来，
// 不能停在装配那一次读到的 false。
func TestChipButtonFollowsHost(t *testing.T) {
	on := false
	tt := uitest.Open(t, func() {
		ChipButton("Active", &on)
	}, 300, 200)
	hostTick(tt)
	if tt.Checked("Active") {
		t.Fatalf("起手就亮着: %v", on)
	}
	on = true
	hostTick(tt)
	if !tt.Checked("Active") {
		t.Errorf("宿主写 on=true 后 Checked %v", tt.Checked("Active"))
	}
	quiet(t, tt)
}

func TestCloseButton(t *testing.T) {
	tt := uitest.Open(t, func() { CloseButton("Close") }, 300, 200)
	r := find(t, tt, "Close")
	moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
	settles(t, tt, "CloseButton hover")
	before := baseline()
	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	if !appended(before, sound.Close) {
		t.Error("missing close cue")
	}
	panics(t, "CloseButton label", func() { ui.Render(func() { CloseButton("") }, 10, 10, 1) })
	quiet(t, tt)
}

func TestMoreButton(t *testing.T) {
	selected := -1
	tt := uitest.Open(t, func() {
		MoreButton("More", []string{"Rename", "Delete"}, &selected)
	}, 300, 200)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 2 {
		t.Errorf("menu %q", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Delete"); err != nil {
		t.Fatal(err)
	}
	if selected != 1 {
		t.Errorf("selected %d", selected)
	}
	quiet(t, tt)
}

func TestDropdownButton(t *testing.T) {
	open, selected := false, -1
	tt := uitest.Open(t, func() {
		DropdownButton("Assign", []string{"Email", "Call"}, &open, &selected)
	}, 400, 300)
	before := baseline()
	if err := tt.Click("Assign"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "DropdownButton open")
	if !open || !tt.HasText("Email") {
		t.Error("dropdown did not open")
	}
	if err := tt.Click("Email"); err != nil {
		t.Fatal(err)
	}
	if open || selected != 0 || !appended(before, sound.Open, sound.Tap) {
		t.Errorf("open %v, selected %d, cues %v", open, selected, sound.Recent())
	}
	again := baseline()
	if err := tt.Click("Assign"); err != nil {
		t.Fatal(err)
	}
	tt.ClickAt(ui.Point{X: 390, Y: 290})
	tt.Advance(2 * time.Second)
	if open || !appended(again, sound.Open, sound.Close) {
		t.Error("dismissal did not close with a cue")
	}
	quiet(t, tt)
}

func TestTextButton(t *testing.T) {
	tt := uitest.Open(t, func() { TextButton("Learn more") }, 300, 200)
	r := find(t, tt, "Learn more")
	moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
	settles(t, tt, "TextButton hover")
	before := baseline()
	if err := tt.Click("Learn more"); err != nil {
		t.Fatal(err)
	}
	if !appended(before, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}

func TestProviderButton(t *testing.T) {
	tt := uitest.Open(t, func() { ProviderButton("Continue with Provider", "globe") }, 400, 200)
	r := find(t, tt, "Continue with Provider")
	moveXY(tt, r.X+r.W/2, r.Y+r.H/2)
	settles(t, tt, "ProviderButton hover")
	before := baseline()
	if err := tt.Click("Continue with Provider"); err != nil {
		t.Fatal(err)
	}
	if !appended(before, sound.Tap) {
		t.Error("missing tap cue")
	}
	quiet(t, tt)
}

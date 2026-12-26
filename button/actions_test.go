package button

import (
	"strconv"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestLikeButton(t *testing.T) {
	liked, likes := false, 4
	tt := uitest.Open(t, func() {
		LikeButton(&liked, &likes, LikeButtonOptions{})
	}, 300, 200)
	pops := baseline()
	if err := tt.Click("Like"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "LikeButton burst")
	if !liked || likes != 5 || !appended(pops, sound.Pop) {
		t.Errorf("liked %v, likes %d", liked, likes)
	}
	if err := tt.Click("Like"); err != nil {
		t.Fatal(err)
	}
	if liked || likes != 4 {
		t.Errorf("unlike failed: liked %v, likes %d", liked, likes)
	}
	quiet(t, tt)
}

func TestStarButton(t *testing.T) {
	on := false
	tt := uitest.Open(t, func() {
		StarButton(&on, StarButtonOptions{})
	}, 300, 200)
	taps := baseline()
	if err := tt.Click("Star"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "StarButton spin")
	if !on || !appended(taps, sound.Toggle) {
		t.Errorf("on %v", on)
	}
	panics(t, "StarButton state", func() { ui.Render(func() { StarButton(nil, StarButtonOptions{}) }, 10, 10, 1) })
	quiet(t, tt)
}

func TestFollowButton(t *testing.T) {
	following := false
	tt := uitest.Open(t, func() {
		FollowButton(&following, FollowButtonOptions{})
	}, 300, 200)
	tt.Frame()
	idle := find(t, tt, "Follow").W
	taps := baseline()
	if err := tt.Click("Follow"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "FollowButton")
	tt.Frame()
	if find(t, tt, "Following").W == idle {
		t.Error("label change did not change width")
	}
	if !following || !appended(taps, sound.Toggle) || !tt.HasText("Following") {
		t.Errorf("following %v", following)
	}
	if err := tt.Click("Following"); err != nil {
		t.Fatal(err)
	}
	if following {
		t.Error("unfollow failed")
	}
	quiet(t, tt)
}

// 后台告知关注成了（宿主自己写 following=true）：脸上那个词得换，
// 而不是停在装配那一轮取到的 Follow。
func TestFollowButtonFollowsHost(t *testing.T) {
	following := false
	tt := uitest.Open(t, func() {
		FollowButton(&following, FollowButtonOptions{})
	}, 300, 200)
	hostTick(tt)
	if tt.HasText("Following") {
		t.Fatalf("起手就写着 Following: %v", following)
	}
	following = true
	hostTick(tt)
	if !tt.HasText("Following") {
		t.Errorf("宿主写 following=true 后 texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestCounterButton(t *testing.T) {
	n := 2
	tt := uitest.Open(t, func() {
		CounterButton("Notifications", &n)
	}, 300, 200)
	ticks := baseline()
	if err := tt.Click("Notifications"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "CounterButton")
	if n != 3 || !appended(ticks, sound.Tick) {
		t.Errorf("count %d", n)
	}
	quiet(t, tt)
}

// 计数原先只在装配时取一次：连点要更新数字，宿主外写也要跟随，且 OnChange 只报用户点击。
func TestCounterButtonFollowsCount(t *testing.T) {
	n, changed, seen := 2, 0, 0
	tt := uitest.Open(t, func() {
		CounterButton("Notifications", &n).OnChange(func() {
			changed++
			seen = n
		})
	}, 300, 200)
	for want := 3; want <= 4; want++ {
		if err := tt.Click("Notifications"); err != nil {
			t.Fatal(err)
		}
		hostTick(tt)
		if n != want || !tt.HasText(strconv.Itoa(want)) || changed != want-2 || seen != want {
			t.Fatalf("点击后 count=%d texts=%q changes=%d seen=%d，期望 %d", n, tt.Texts(), changed, seen, want)
		}
	}
	n = 9
	hostTick(tt)
	if !tt.HasText("9") || changed != 2 {
		t.Errorf("宿主外写后 texts=%q changes=%d", tt.Texts(), changed)
	}
	quiet(t, tt)
}

func TestUndoButton(t *testing.T) {
	t.Run("commit", func(t *testing.T) {
		tt := uitest.Open(t, func() {
			UndoButton("Undo", UndoButtonOptions{Duration: 100 * time.Millisecond})
		}, 300, 200)
		closes := baseline()
		tt.Advance(200 * time.Millisecond)
		tt.Frame()
		if appended(closes, sound.Close) || tt.FrameRequested() {
			t.Errorf("close cues %v, frames requested %v", sound.Recent(), tt.FrameRequested())
		}
		before := baseline()
		_ = tt.Click("Undo")
		if appended(before, sound.Close) {
			t.Error("committed undo still accepts clicks")
		}
	})
	t.Run("undo", func(t *testing.T) {
		clicks := 0
		tt := uitest.Open(t, func() {
			b := UndoButton("Undo", UndoButtonOptions{Duration: 3 * time.Second})
			kit.Click(b, sound.Close, func() {
				clicks++
			})
		}, 300, 200)
		closes := baseline()
		if err := tt.Click("Undo"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(3 * time.Second)
		if clicks != 1 || !appended(closes, sound.Close) {
			t.Errorf("clicks %d, close cues %v", clicks, sound.Recent())
		}
	})
}

func TestUndoButtonReducedMotion(t *testing.T) {
	tt := uitest.Open(t, func() {
		UndoButton("Undo", UndoButtonOptions{Duration: 100 * time.Millisecond})
	}, 300, 200)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := baseline()
	tt.Advance(50 * time.Millisecond)
	if appended(before, sound.Close) {
		t.Fatal("undo committed too early")
	}
	tt.Advance(60 * time.Millisecond)
	tt.Frame()
	if appended(before, sound.Close) {
		t.Error("undo played close on auto-commit")
	}
	after := baseline()
	_ = tt.Click("Undo")
	if appended(after, sound.Close) {
		t.Error("committed undo still undid")
	}
	quiet(t, tt)
}

func TestSpeedDial(t *testing.T) {
	open, selected := false, -1
	actions := []SpeedDialAction{{Label: "Edit", Icon: "pencil"}, {Label: "Share", Icon: "share-2"}}
	tt := uitest.Open(t, func() {
		SpeedDial(&open, actions, &selected, SpeedDialOptions{})
	}, 300, 300)
	opens, closes, taps := baseline(), baseline(), baseline()
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	settles(t, tt, "SpeedDial open")
	if !open || !appended(opens, sound.Open) {
		t.Error("dial did not open")
	}
	if err := tt.Click("Edit"); err != nil {
		t.Fatal(err)
	}
	if open || selected != 0 || !appended(taps, sound.Tap) {
		t.Errorf("open %v, selected %d", open, selected)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Actions"); err != nil {
		t.Fatal(err)
	}
	if open || !appended(closes, sound.Close) {
		t.Error("dial did not close")
	}
	quiet(t, tt)
}

// 宿主自己把拨盘打开（比如从快捷键里走了一手）：那一排动作要现出来。
func TestSpeedDialFollowsHost(t *testing.T) {
	open, selected := false, -1
	actions := []SpeedDialAction{{Label: "Edit", Icon: "pencil"}, {Label: "Share", Icon: "share-2"}}
	tt := uitest.Open(t, func() {
		SpeedDial(&open, actions, &selected, SpeedDialOptions{})
	}, 300, 300)
	hostTick(tt)
	if tt.HasText("Edit") {
		t.Fatalf("起手就开着: %v", open)
	}
	open = true
	hostTick(tt)
	if !tt.HasText("Edit") || !tt.HasText("Share") {
		t.Errorf("宿主写 open=true 后 texts %q", tt.Texts())
	}
	quiet(t, tt)
}

func TestSpeedDialKeepsFocus(t *testing.T) {
	open, selected := false, -1
	actions := []SpeedDialAction{{Label: "Edit", Icon: "pencil"}}
	tt := uitest.Open(t, func() {
		SpeedDial(&open, actions, &selected, SpeedDialOptions{})
	}, 300, 300)
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	if !open || !tt.Focused("Actions") {
		t.Errorf("open %v, focused %v", open, tt.Focused("Actions"))
	}
	tt.Key(0, ui.KeyEnter)
	if open {
		t.Error("second Enter did not close the dial")
	}
	quiet(t, tt)
}

func TestSplitButton(t *testing.T) {
	selected, mainClicks := -1, 0
	tt := uitest.Open(t, func() {
		_, main := SplitButton("Publish", []string{"Draft", "Schedule"}, &selected)
		kit.Click(main, sound.Tap, func() {
			mainClicks++
		})
	}, 300, 200)
	taps := baseline()
	if err := tt.Click("Publish"); err != nil {
		t.Fatal(err)
	}
	if mainClicks != 1 || !appended(taps, sound.Tap) || selected != -1 {
		t.Error("main action failed")
	}
	if err := tt.Click("Publish menu"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 2 {
		t.Errorf("menu %q", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Draft"); err != nil {
		t.Fatal(err)
	}
	if selected != 0 {
		t.Errorf("selected %d", selected)
	}
	quiet(t, tt)
}

package typography

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestClamp(t *testing.T) {
	open := ui.NewSignal(false)
	changed := 0
	height := float32(0)
	text := strings.Repeat("many wrapping words ", 20)
	tt := uitest.Open(t, func() {
		root := Clamp(text, 2, open, ClampOptions{})
		// 视图只装配一轮，LayoutBounds 在那里读一次就定格了；要逐帧看高度怎么弹，
		// 得把读数挂进绘制回调——它每帧都跑，拿到的是当前盒子。
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) { height = r.H })
		root.OnChange(func() { changed++ })
	}, 240, 500)
	tt.Frame()
	closed := height
	if closed <= 0 {
		t.Fatal("clamp has no closed height")
	}
	taps := fresh(sound.Toggle)
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if height <= closed {
		t.Errorf("opening height stayed %v", height)
	}
	settles(t, tt, "Clamp open")
	if !open.Peek() || changed != 1 || count(sound.Toggle) != taps+1 || !tt.HasText("Less") {
		t.Errorf("open %v, changed %d, cues %d", open.Peek(), changed, count(sound.Toggle)-taps)
	}
	tt.Frame()
	opened := height
	if opened <= closed {
		t.Errorf("opened height %v, closed %v", opened, closed)
	}
	if err := tt.Click("Less"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if height <= closed || height >= opened {
		t.Errorf("closing height %v, want %v to %v", height, closed, opened)
	}
	settles(t, tt, "Clamp close")
	if open.Peek() || changed != 2 || count(sound.Toggle) != taps+2 || !tt.HasText("More") {
		t.Errorf("closed %v, changed %d", open.Peek(), changed)
	}
	quiet(t, tt)
}

func TestClampValidation(t *testing.T) {
	panics(t, "Clamp lines", func() {
		ui.Render(func() { Clamp("Text", 0, ui.NewSignal(false), ClampOptions{}) }, 10, 10, 1)
	})
	panics(t, "Clamp open", func() { ui.Render(func() { Clamp("Text", 2, nil, ClampOptions{}) }, 10, 10, 1) })
}

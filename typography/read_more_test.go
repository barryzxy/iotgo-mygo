package typography

import (
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

func TestReadMore(t *testing.T) {
	open := ui.NewSignal(false)
	changed := 0
	height := float32(0)
	text := strings.Repeat("many wrapping words ", 20)
	tt := uitest.Open(t, func() {
		root := ReadMore(text, 2, open, ReadMoreOptions{})
		// 同 Clamp：装配一轮读不到展开途中的高度，改在绘制回调里逐帧取。
		root.DrawOver(func(_ *ui.Painter, r ui.Rect) { height = r.H })
		root.OnChange(func() { changed++ })
	}, 240, 500)
	tt.Frame()
	closed := height
	taps := fresh(sound.Tap)
	if err := tt.Click("Read more"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(50 * time.Millisecond)
	if height <= closed {
		t.Errorf("opening height stayed %v", height)
	}
	settles(t, tt, "ReadMore")
	if !open.Peek() || changed != 1 || count(sound.Tap) != taps+1 || tt.HasText("Read more") {
		t.Errorf("open %v, changed %d, cues %d, texts %q", open.Peek(), changed, count(sound.Tap)-taps, tt.Texts())
	}
	tt.Frame()
	if height <= closed {
		t.Errorf("opened height %v, closed %v", height, closed)
	}
	quiet(t, tt)
}

func TestReadMoreValidation(t *testing.T) {
	panics(t, "ReadMore lines", func() {
		ui.Render(func() { ReadMore("Text", 0, ui.NewSignal(false), ReadMoreOptions{}) }, 10, 10, 1)
	})
	panics(t, "ReadMore open", func() {
		ui.Render(func() { ReadMore("Text", 2, nil, ReadMoreOptions{}) }, 10, 10, 1)
	})
}

package typography

import (
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/uitest"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBlockquote(t *testing.T) {
	tt := uitest.Open(t, func() { Blockquote("Quoted words") }, 300, 200)
	settles(t, tt, "Blockquote bar")
	find(t, tt, "Quoted words")
	quiet(t, tt)
}

func TestPullQuote(t *testing.T) {
	// 引用块靠 kit.Arrive 上浮进场，而 1.0 只在「父容器已布局、件这一轮才出现」时播
	// 入场动画，所以要用 appears 让它真的出现一次。
	tt := appears(t, func() { PullQuote("A quote", "Its author") }, 300, 200)
	settles(t, tt, "PullQuote")
	find(t, tt, "A quote")
	find(t, tt, "Its author")
}

func TestHighlight(t *testing.T) {
	tt := uitest.Open(t, func() { Highlight("mm") }, 300, 200)
	find(t, tt, "mm")
	tt.Advance(250 * time.Millisecond)
	if tt.FrameRequested() {
		t.Error("highlight sweep did not finish")
	}
	quiet(t, tt)
}

func TestMark(t *testing.T) {
	var th ui.Theme
	tt := uitest.Open(t, func() {
		c := ui.Current()
		th = *ui.Untrack(c.Theme)
		Mark("match")
	}, 300, 200)
	// 同 Highlight：淡入首帧已有值，判的是「离背景更远」这一步，不是「有没有变」。
	from := drift(tt.Image(), 1, 1, th.Background)
	settles(t, tt, "Mark fade")
	if to := drift(tt.Image(), 1, 1, th.Background); to <= from {
		t.Error("mark never faded in")
	}
	quiet(t, tt)
}

func TestAbbr(t *testing.T) {
	tt := uitest.Open(t, func() { Abbr("API", "Application Programming Interface") }, 400, 200)
	settles(t, tt, "Abbr dots")
	r := find(t, tt, "API")
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if !tt.HasText("Application Programming Interface") {
		t.Error("full term tooltip missing")
	}
	quiet(t, tt)
}

func TestTruncate(t *testing.T) {
	const text = "A long title that cannot fit on one line"
	tt := uitest.Open(t, func() {
		ui.Column().Style(s.Width(80)).Children(func() { Truncate(text) })
	}, 300, 200)
	r := find(t, tt, text)
	if r.W > 80.5 {
		t.Errorf("truncated width %v", r.W)
	}
	before := textCount(tt, text)
	tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	tt.Advance(time.Second)
	if textCount(tt, text) <= before {
		t.Error("full text tooltip missing")
	}
	quiet(t, tt)
}

package datetime

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/i18n"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnalogClockOptions tune an AnalogClock.
type AnalogClockOptions struct {
	// Location is the zone shown; local time when nil.
	Location *time.Location
	// Size is the face's width; 40 spaces when zero.
	Size float32
}

// AnalogClock shows the time with sweeping hands.
func AnalogClock(o AnalogClockOptions) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	if o.Size == 0 {
		o.Size = t.Space(40)
	}
	if !(o.Size > 0) || math.IsInf(float64(o.Size), 0) {
		panic(fmt.Sprintf("datetime: AnalogClock size %v must be finite and positive", o.Size))
	}
	if o.Location == nil {
		o.Location = time.Local
	}
	// 秒针一秒一格地走：静止时指针靠信号跳，否则 Draw 每帧自绘；信号也管
	// 分钟标签，所以两种情形都只按整秒醒。
	at := ticking(c.Now().In(o.Location), time.Second)
	loc := locale()
	label := func() string { return i18n.FormatDate(loc, at.Get(), i18n.DateOptions{Skeleton: "jm"}) }
	face := ui.Box().Style(s.Width(o.Size), s.Height(o.Size)).Style(s.NoShrink(true)).Role(ui.RoleImage).Label(label).Draw(func(p *ui.Painter, r ui.Rect) {
		// 「减少动态」是窗口的值，读在绘制里才跟得上偏好中途变化；静止时
		// 秒针按整秒跳，不然每帧自绘。
		still := p.Preferences().ReduceMotion
		now := p.Now().In(o.Location)
		if still {
			now = at.Peek()
		}
		sec := float64(now.Second())
		if !still {
			sec += float64(now.Nanosecond()) / 1e9
			p.AnimationFrame()
		}
		cx, cy, rad := r.X+r.W/2, r.Y+r.H/2, r.W/2-1
		var face ui.Path
		face.Circle(cx, cy, rad)
		p.FillPath(&face, s.Palette.Surface)
		p.StrokePath(&face, 1, s.Palette.Border)
		hand := func(turn float64, length, width float32, col s.Color) {
			a := 2*math.Pi*turn - math.Pi/2
			segment(p, cx, cy, cx+length*float32(math.Cos(a)), cy+length*float32(math.Sin(a)), width, col)
		}
		for i := range 12 {
			a := 2*math.Pi*float64(i)/12 - math.Pi/2
			in := rad * 0.88
			if i%3 == 0 {
				in = rad * 0.8
			}
			cs, sn := float32(math.Cos(a)), float32(math.Sin(a))
			segment(p, cx+in*cs, cy+in*sn, cx+rad*0.95*cs, cy+rad*0.95*sn, t.Space(0.5), s.Palette.TextMuted)
		}
		minute := float64(now.Minute()) + sec/60
		hand((float64(now.Hour()%12)+minute/60)/12, rad*0.5, t.Space(1), s.Palette.Text)
		hand(minute/60, rad*0.75, t.Space(0.75), s.Palette.Text)
		hand(sec/60, rad*0.85, t.Space(0.25), s.Palette.Accent)
		var hub ui.Path
		p.FillPath(hub.Circle(cx, cy, t.Space(1)), s.Palette.Accent)
	})
	// 偏好变了要重画一次：Draw 不订阅窗口的值，靠这支 effect 盯着。整秒的
	// 跳同样得有人要一帧——静止时 Draw 不自绘，表盘就不会动。
	ui.Effect(func() {
		at.Get()
		_ = c.Preferences().ReduceMotion
		face.Repaint()
	})
	return face
}

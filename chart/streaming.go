package chart

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// StreamingOptions 用于配置 Streaming。
type StreamingOptions struct {
	// Window 为可见点数；零则 30。
	Window int
	// Height 为图表高度；零则用默认。
	Height float32
	// Format 打印数值；空则用 "%g"。
	Format string
}

// Streaming 随新值到达左滚折线。vs 作快照读取；
// 宿主往同一环形缓冲写值可被轮询每 tick 跟踪。
func Streaming(label string, vs []float64, o StreamingOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(vs) == 0 {
		panic("chart: Streaming needs a label and values")
	}
	finite("Streaming", label, vs...)
	if o.Window < 0 || o.Window == 1 {
		panic(fmt.Sprintf("chart: Streaming %q window must be 2 or more", label))
	}
	if o.Window == 0 {
		o.Window = 30
	}
	def(&o.Format, "%g")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
	// 新值让 k 左移并唤醒读数；shift 设为 k 再缓回零，
	// 驱动折线滑动；变动小时直接归零。
	k := ui.NewSignal(0)
	last := ui.NewSignal(vs[len(vs)-1])
	shift := ui.NewAnimated(0, ui.Animation{Duration: 300 * time.Millisecond, Ease: ui.EaseOut})
	kit.EveryTick(func() {
		if v := vs[len(vs)-1]; v != last.Peek() {
			last.Set(v)
			k.Set(min(k.Peek()+1, o.Window-1))
			shift.Set(float32(k.Peek()))
			kit.Log("Streaming", "arrived", "count", 1)
		}
	})
	// 窗口值随 k 变化；extent 弹簧跟随，下方轴随动画边界重刻。
	seen := func() []float64 {
		return vs[max(0, len(vs)-o.Window-k.Get()):]
	}
	lo := ui.AnimateTo(func() float32 {
		l, _ := mc.Extent(seen()...)
		return float32(l)
	}, ui.Snappy)
	hi := ui.AnimateTo(func() float32 {
		l, h := mc.Extent(seen()...)
		if h == l {
			h = l + 1
		}
		return float32(h)
	}, ui.Snappy)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
			kit.Muted(label).Style(s.FontSize(t.Rem(0.8)))
			kit.Numeric(func() string { return fmt.Sprintf(o.Format, last.Get()) }).Style(s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{Numeric: true})
		})
		plot(label, mc.Axes{Ticks: func(mc.Side) []mc.Tick {
			// 轴在范围间弹簧；刻度跟动画边界，
			// 值跳变时平移刻度而非原地重画。
			lin := mc.NewLinear(float64(lo.Get()), float64(hi.Get())).Nice(4)
			return lin.Ticks(4)
		}}, o.Height, func(area ui.Element) {
			// 轨迹是绘制出来的，生长跟 Painter 时钟。
			ramp := rampOf()
			area.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				grid(t, mc.NewLinear(float64(lo.Get()), float64(hi.Get())).Nice(4).Ticks(4))(p, r)
				vals := seen()
				xs, ys := make([]float32, len(vals)), make([]float32, len(vals))
				for j, v := range vals {
					xs[j] = (float32(j-len(vals)) + float32(o.Window-1) + shift.Get()) / float32(o.Window-1)
					ys[j] = (float32(v) - lo.Get()) / max(hi.Get()-lo.Get(), 1e-6)
				}
				p.StrokePath(mc.Line(r, xs, ys, mc.CurveMonotone).Trim(0, ramp(p)), 2, s.Palette.Accent)
				tail := len(xs) - 1
				p.FillPath(new(ui.Path).Circle(mc.X(r, xs[tail]), mc.Y(r, ys[tail]), t.Space(1.25)), s.Palette.Accent)
			}))
		})
	})
}

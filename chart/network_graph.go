package chart

import (
	"fmt"
	"math"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mc "github.com/egoist/mygo/ui/chart"
)

// Edge 用下标连接两节点。
type Edge struct{ From, To int }

// NetworkGraphOptions 用于配置 NetworkGraph。
type NetworkGraphOptions struct {
	// Height 为图表高度；零则用默认。
	Height float32
}

// NetworkGraph 环节点；节点可拖。
func NetworkGraph(label string, nodes []string, edges []Edge, at *int, o NetworkGraphOptions) ui.Element {
	c := ui.Current()
	named("NetworkGraph", label, nodes)
	n := len(nodes)
	for _, e := range edges {
		if e.From < 0 || e.From >= n || e.To < 0 || e.To >= n || e.From == e.To {
			panic(fmt.Sprintf("chart: NetworkGraph %q edges need two known nodes", label))
		}
	}
	chosen("NetworkGraph", label, at, n)
	picked := sel(at)
	t := ui.Untrack(c.Theme)
	ring := func() [][2]float32 {
		out := make([][2]float32, n)
		for i := range out {
			x, y := mc.Polar(0.5, 0.5, 0.38*unit(n > 1), 2*math.Pi*float64(i)/float64(n))
			out[i] = [2]float32{x, y}
		}
		return out
	}
	root := ui.Column().Style(s.Width(s.Fill))
	// 仅宿主换节点列表时重建布局，由下方轮询发现；
	// 拖拽与方向键微调走各节点 offset pose，不触发重建。
	version := ui.NewSignal(0)
	last := n
	kit.EveryTick(func() {
		if n != last {
			last = n
			version.Set(last)
		}
	})
	// landed 在节点落定时调用；墨色与边绘制自读 signal，无需重建。
	// 移节点即编辑图，root 报告变化即使选中未变。
	landed := func(i int) {
		sound.Play(sound.Drop)
		kit.Log("NetworkGraph", "moved", "index", i)
		root.SetChanged()
	}
	return root.Children(func() {
		plot(label, mc.Axes{}, o.Height, func(area ui.Element) {
			g, ramp := growth(), rampOf()
			kit.Settle(area, []float32{0, 0}, func() []float32 {
				r := area.LayoutBounds()
				return []float32{r.W, r.H}
			})
			ui.Dynamic(func() {
				version.Get()
				ps := ring()
				// offs 持久于节点位：Draggable 随拖写偏移，松手保留；
				// 设置 offs 亦移节点。拖节点的 press 不算点击，OnClick 可无条件选中。
				offs := make([]*ui.Signal[ui.Point], n)
				// 边画在节点下，连布局位加实际 pose 偏移。
				board := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
				// 边色随选中；绘制时读不唤醒 signal，由 effect 把选中/姿态带进重绘。
				ui.Effect(func() { picked.Get(); board.Repaint() })
				board.Draw(func(p *ui.Painter, r ui.Rect) {
					// 绘制用 Peek 非订阅；本帧由上方 effect 触发，故皆 Peek。
					at := picked.Peek()
					for _, e := range edges {
						ink := s.Palette.Border
						if at == e.From || at == e.To {
							ink = s.Palette.Accent
						}
						from, to := offs[e.From].Peek(), offs[e.To].Peek()
						var line ui.Path
						line.MoveTo(mc.X(r, ps[e.From][0])+from.X, mc.Y(r, ps[e.From][1])+from.Y).
							LineTo(mc.X(r, ps[e.To][0])+to.X, mc.Y(r, ps[e.To][1])+to.Y)
						p.StrokePath(line.Trim(0, ramp(p)), 1.5, ink)
					}
				})
				for i, name := range nodes {
					nodeAt := i
					offs[nodeAt] = ui.NewSignal(ui.Point{})
					// 绘制期读不唤醒 signal；effect 把节点 pose 带进边板重绘。
					ui.Effect(func() { offs[nodeAt].Get(); board.Repaint() })
					// 节点承载拖拽，标签用同 offset pose 跟随，不重建。
					// 整区 box 会抢所有 press，仅顶层可拖；须拖节点本体。
					// Draggable 读 signal 绑定，落点用同款弹簧。
					// 节点随 growth 胀大，样式时读尺寸；mc.Point 用常数 d。
					d := t.Space(4)
					size := func() float32 { return d * g.Get() }
					node := mc.Point(ps[nodeAt][0], ps[nodeAt][1], d, d).
						Style(s.Width(size), s.Height(size), s.Radius(999)).
						Draggable(offs[nodeAt], ui.DraggableOptions{Animation: ui.Snappy, OnSettle: func(ui.Point) { landed(nodeAt) }}).
						Focusable().Label(name).Tooltip(name).Key(name)
					for _, k := range []struct {
						key    ui.Key
						fx, fy float32
					}{{ui.KeyLeft, -0.03, 0}, {ui.KeyRight, 0.03, 0}, {ui.KeyUp, 0, 0.03}, {ui.KeyDown, 0, -0.03}} {
						key, fx, fy := k.key, k.fx, k.fy
						node.OnShortcut(0, key, func() {
							b := area.LayoutBounds()
							if b.W <= 0 || b.H <= 0 {
								return
							}
							// 经 pose 微调，与拖拽同路；不重建，焦点留节点。
							at := offs[nodeAt].Peek()
							x := max(0.04*b.W, min(0.96*b.W, at.X+fx*b.W))
							y := max(0.04*b.H, min(0.96*b.H, at.Y+fy*b.H))
							offs[nodeAt].Set(ui.Point{X: x, Y: y})
							landed(nodeAt)
						})
					}
					// 拖节点的 press 非点击，选中无需防拖结束误触。
					node.OnClick(func() { choose(root, picked, nodeAt, "NetworkGraph") })
					hover := ui.NewSignal(false)
					node.OnHover(func(in bool) { hover.Set(in) })
					// 选中时其他节点变淡；悬停或选中亮边。皆绑定读 signal，
					// 选中/悬停无需重建。
					ink := ui.AnimateColorTo(func() s.Color {
						ink := tone(t, nodeAt)
						if at := picked.Get(); at >= 0 && at != nodeAt {
							ink = ink.Alpha(0.4)
						}
						return ink
					}, ui.Snappy)
					node.Style(s.BorderWidth(2), s.BorderColor(func() s.Color {
						if hover.Get() || picked.Get() == nodeAt {
							return s.Palette.Text.Alpha(0.6)
						}
						return s.Color{}
					}), s.Background(ink.Get))
					mc.Anchor(ps[nodeAt][0], ps[nodeAt][1], s.Center, s.Start, func() {
						// 标签用独立 pose 跟拖，读 Draggable 写的同 offset。
						kit.Muted(name).Style(
							s.NoWrap(true),
							s.FontSize(t.Rem(0.75)),
							s.Margin(d/2+t.Space(1), 0, 0, 0),
							s.X(func() float32 { return offs[nodeAt].Get().X }),
							s.Y(func() float32 { return offs[nodeAt].Get().Y }),
						).Style(ui.LiveOpacity(g))
					})
				}
			})
		})
	})
}

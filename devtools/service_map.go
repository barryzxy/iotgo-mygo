package devtools

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Service is one map node; Icon is optional.
type Service struct {
	Name, Icon string
	State      HealthState
}

// Call is traffic from one service to another.
type Call struct {
	From, To, Rate string
	Failing        bool
}

// ServiceMapOptions word the panel; States names Up to Down.
type ServiceMapOptions struct {
	Title, Hint string
	States      [3]string
}

// ServiceMap draws services by call depth; picks one; cue Select.
func ServiceMap(services []Service, calls []Call, selected *string, o ServiceMapOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Service map")
	if len(services) == 0 || selected == nil {
		panic(fmt.Sprintf("devtools: ServiceMap %q needs services and a selection", o.Title))
	}
	def(&o.Hint, "Pick a service to see its calls")
	for i, name := range [...]string{"Healthy", "Degraded", "Down"} {
		def(&o.States[i], name)
	}
	names := make([]string, len(services))
	index := map[string]int{}
	for i, s := range services {
		validHealth("ServiceMap", s.Name, s.State)
		names[i] = s.Name
		index[s.Name] = i
	}
	unique("ServiceMap", names)
	pairs := make([]string, len(calls))
	for i, k := range calls {
		_, a := index[k.From]
		_, b := index[k.To]
		if !a || !b || k.From == k.To {
			panic(fmt.Sprintf("devtools: ServiceMap call %q to %q needs two known services", k.From, k.To))
		}
		pairs[i] = strconv.Quote(k.From) + ">" + strconv.Quote(k.To)
	}
	if len(calls) > 0 {
		unique("ServiceMap calls", pairs)
	}
	layer := layers(o.Title, len(services), calls, index)
	cols, pos, rows := 0, make([]int, len(services)), map[int]int{}
	for i := range services {
		cols = max(cols, layer[i]+1)
		pos[i] = rows[layer[i]]
		rows[layer[i]]++
	}
	most := 0
	for _, n := range rows {
		most = max(most, n)
	}
	t := ui.Untrack(c.Theme)
	// 选中项照宿主指针镜像成信号：点哪颗由信号改，高亮与调用清单跟着它重建。
	sel := ptrString(selected)
	nodeH, rowGap, colGap, pad := t.Space(10), t.Space(3), t.Space(6), t.Space(3)
	root := card().Role(ui.RoleGroup)
	root.Children(func() {
		kit.CardHead("radar", o.Title, func() { kit.Chip(fmt.Sprint(len(services)), style.Palette.Accent) })
		view := ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Width(style.Fill))
		seen := view.LayoutBounds().W
		kit.Settle(view, []float32{seen}, func() []float32 { return []float32{view.LayoutBounds().W} })
		view.Children(func() {
			w := max(seen, 2*pad+float32(cols)*t.Space(18)+float32(cols-1)*colGap)
			nodeW := min(t.Space(32), (w-2*pad-float32(cols-1)*colGap)/float32(cols))
			at := func(i int) (float32, float32) {
				x := (w - nodeW) / 2
				if cols > 1 {
					x = pad + float32(layer[i])*(w-2*pad-nodeW)/float32(cols-1)
				}
				return x, pad + float32(pos[i])*(nodeH+rowGap)
			}
			canvas := ui.Box().Style(style.Width(w), style.Height(2*pad+float32(most)*nodeH+float32(most-1)*rowGap))
			draw := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				// 描边进度与选中项都在绘制这一轮再读：进度用 Peek，靠 follow 重画。
				drawn := draw.Peek()
				picked := sel.Peek()
				for _, k := range calls {
					x0, y0 := at(index[k.From])
					x1, y1 := at(index[k.To])
					x0, y0, x1, y1 = r.X+x0+nodeW, r.Y+y0+nodeH/2, r.X+x1, r.Y+y1+nodeH/2
					ink, width := style.Palette.TextMuted.Alpha(0.35), t.Space(0.25)
					if k.From == picked || k.To == picked {
						ink, width = style.Palette.Accent, t.Space(0.5)
					}
					if k.Failing {
						ink = style.Palette.Danger
					}
					var edge ui.Path
					mid := (x0 + x1) / 2
					edge.MoveTo(x0, y0).CubeTo(mid, y0, mid, y1, x1, y1)
					p.StrokePath(edge.Trim(0, drawn), width, ink)
					if drawn >= 1 {
						p.FillPath(ring(x1, y1, t.Space(0.75)), ink)
					}
				}
			}))
			// 选中变化要重画边线：Draw 只读 Peek，得请它重画一次。
			follow(canvas, draw)
			ui.Watch(sel.Get, func(_, _ string) { canvas.Repaint() })
			canvas.Children(func() {
				for i, s := range services {
					x, y := at(i)
					serviceNode(root, s, x, y, nodeW, nodeH, i, sel)
				}
			})
		})
		// 调用清单跟着选中项重建：换一颗服务就整段换掉。
		ui.Dynamic(func() { serviceCalls(services, calls, sel.Get(), o) })
	})
	return root
}

// serviceNode is one pickable service box.
func serviceNode(root ui.Element, s Service, x, y, w, h float32, i int, sel *ui.Signal[string]) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ink := healthInk(t, s.State)
	// 勾选与高亮读选中信号：点了谁，谁就亮，别在装配时把布尔读死。
	b := kit.Press(ui.ButtonBase().Label(s.Name).Style(style.Position(style.Absolute), style.Left(x), style.Top(y), style.Padding(0, t.Space(2)), style.Radius(t.Radius), style.Align(style.Stretch)).Style(style.Width(w), style.Height(h)).
		Checked(func() bool { return sel.Get() == s.Name })).Key(s.Name)
	bHot := kit.
		Hover(b)

	b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
		return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(style.Palette.Accent.Alpha(0.1), unit(sel.Get() == s.Name))
	}, ui.Snappy).Get))
	b.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color {
		return t.Border.Mix(t.Accent, unit(sel.Get() == s.Name))
	}, ui.Snappy).Get))
	kit.Arrive(b, style.Transform{Scale: 0.9}, time.Duration(i)*50*time.Millisecond).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(t.Space(2)), style.Height(t.Space(2))).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
			if s.Icon != "" {
				glyph(s.Icon, 14).Style(style.TextColor(style.Palette.TextMuted))
			}
			ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
		})
	})
	b.OnClick(func() {
		if sel.Peek() != s.Name {
			sel.Set(s.Name)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ServiceMap", "selected", "index", i)
		}
	})
}

// serviceCalls lists calls into and out of the pick.
func serviceCalls(services []Service, calls []Call, name string, o ServiceMapOptions) {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)), style.Padding(t.Space(2.5), t.Space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).
		Children(func() {
			picked := -1
			for i, s := range services {
				if s.Name == name {
					picked = i
				}
			}
			if picked < 0 {
				kit.Muted(o.Hint).Style(style.FontSize(t.Rem(0.75)))
				return
			}
			s := services[picked]
			ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(0, 0, t.Space(1), 0)).Children(func() {
				ui.Text(s.Name).Style(style.Font("monospace"), style.FontSize(t.Rem(0.8)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
				kit.Chip(o.States[s.State], healthInk(t, s.State))
			}).Key(strconv.Quote(s.Name))
			for _, k := range calls {
				if k.From != name && k.To != name {
					continue
				}
				other, mark := k.To, "arrow-right"
				if k.To == name {
					other, mark = k.From, "arrow-left"
				}
				ink := style.Palette.TextMuted
				if k.Failing {
					ink = style.Palette.Danger
				}
				// 一条调用一个 key：按起止服务认行，重复渲染也不会串。
				ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Key(strconv.Quote(k.From) + ">" + strconv.Quote(k.To)).Children(func() {
					glyph(mark, 14).Style(style.TextColor(ink))
					ui.Text(other).Style(style.Font("monospace"), style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
					if k.Rate != "" {
						kit.Numeric(k.Rate).Style(style.Font("monospace"), style.FontSize(t.Rem(0.7)), style.TextColor(ink), style.NoShrink(true))
					}
				})
			}
		})
}

// layers is each service's depth along calls; loops panic.
func layers(title string, n int, calls []Call, index map[string]int) []int {
	out := make([][]int, n)
	in := make([]int, n)
	for _, k := range calls {
		a, b := index[k.From], index[k.To]
		out[a] = append(out[a], b)
		in[b]++
	}
	depth := make([]int, n)
	var queue []int
	for i := range n {
		if in[i] == 0 {
			queue = append(queue, i)
		}
	}
	done := 0
	for len(queue) > 0 {
		i := queue[0]
		queue = queue[1:]
		done++
		for _, j := range out[i] {
			depth[j] = max(depth[j], depth[i]+1)
			if in[j]--; in[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	if done < n {
		panic(fmt.Sprintf("devtools: ServiceMap %q calls form a loop", title))
	}
	return depth
}

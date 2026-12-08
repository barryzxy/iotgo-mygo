package color

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// GradientEditorOptions tune a GradientEditor.
type GradientEditorOptions struct {
	// Stop names each handle; it formats the stop's percent.
	Stop string
}

// GradientEditor drags stops along a bar; a click adds one.
func GradientEditor(label string, stops *[]ui.GradientStop, o GradientEditorOptions) ui.Element {
	c := ui.Current()
	if label == "" || stops == nil || len(*stops) < 2 {
		panic("color: GradientEditor needs a label and two stops")
	}
	for i, s := range *stops {
		if !(s.At >= 0 && s.At <= 1) {
			panic(fmt.Sprintf("color: GradientEditor stop %d is at %v, outside 0 to 1", i, s.At))
		}
	}
	def(&o.Stop, "Stop at %.0f%%")
	t := ui.Untrack(c.Theme)
	w, h, hs := t.Space(72), t.Space(8), t.Space(5)
	root := ui.Column().Style(style.AlignSelf(style.Start), style.Align(style.Center), style.Gap(t.Space(1))).Label(label)
	// 停止点住进信号：加点与拖动都改它，色条与把手读它画；count 只管把手的增删。
	all := ui.NewSignalFunc(slices.Clone(*stops), func(a, b []ui.GradientStop) bool { return slices.Equal(a, b) })
	count := ui.NewSignal(len(*stops))
	return root.Children(func() {
		bar := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(w), style.Height(h),
			style.Radius(t.Radius), style.BorderWidth(1), style.BorderColor(style.Palette.Border)))
		// 按在色条上就插一个停止点：颜色从当前渐变里取，接得上。
		bar.OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind != ui.PointerPress || ev.Button != 0 {
				return
			}
			at := max(0, min(ev.X/w, 1))
			next := slices.Clone(all.Peek())
			next = append(next, ui.GradientStop{Color: sample(next, at), At: at})
			all.Set(next)
			count.Set(len(next))
			*stops = slices.Clone(next)
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("GradientEditor", "added", "stops", len(next))
		})
		// Draw 不订阅绑定：渐变在 Effect 里读成快照，再让色条重画。
		shown := sorted(all.Peek())
		ui.Effect(func() {
			shown = sorted(all.Get())
			bar.Repaint()
		})
		bar.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			checker(p, r, t)
			p.FillGradient(r, ui.LinearGradient{Angle: 90, Stops: shown}, 0)
		}))
		ui.DynamicOn(count.Get, func(n int) {
			ui.Box().Style(style.Width(w+hs), style.Height(hs)).Children(func() {
				for i := range n {
					handle(root, stops, all, i, w, hs, o.Stop)
				}
			})
		})
	})
}

// handle is one draggable stop; it cues Drop.
func handle(root ui.Element, stops *[]ui.GradientStop, all *ui.Signal[[]ui.GradientStop], i int, w, hs float32, name string) {
	// 位置与颜色都从 all 里读；越界给个空值，免得外部缩短了停止点就崩。
	at := func() ui.GradientStop {
		if cur := all.Get(); i < len(cur) {
			return cur[i]
		}
		return ui.GradientStop{}
	}
	b := ui.Box().Style(style.Position(style.Absolute), style.Top(0),
		style.Left(func() float32 { return at().At * w }), style.Radius(999),
		style.BorderWidth(2), style.BorderColor(style.Palette.Text), style.Cursor(style.CursorGrab),
		style.Width(hs), style.Height(hs)).
		Focusable().Role(ui.RoleSlider).Label(func() string { return fmt.Sprintf(name, at().At*100) }).
		Range(0, 1, func() float64 { return float64(at().At) })
	set := func(v float32) {
		v = max(0, min(v, 1))
		next := slices.Clone(all.Peek())
		if i >= len(next) || next[i].At == v {
			return
		}
		next[i].At = v
		all.Set(next)
		*stops = slices.Clone(next)
		root.SetChanged()
	}
	// 按下与拖动都走 OnPointer：抓住把手拖到哪跟到哪，松手响一声。
	held := ui.NewSignal(false)
	// 起点在按下那一刻钉住，位移按窗口坐标算：ev.X 是相对把手自己的，
	// 而把手跟着指针走，用它会一边拖一边把参照系也拖走（位移只走一半）。
	grab, base := float32(0), float32(0)
	b.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerCancel || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			grab, base = ev.Window.X, at().At
			held.Set(true)
		case ui.PointerMove:
			set(base + (ev.Window.X-grab)/w)
		case ui.PointerRelease:
			held.Set(false)
			sound.Play(sound.Drop)
			kit.Log("GradientEditor", "dropped", "stop", i)
		}
	})
	nudge := func(step float32) {
		set(float32(math.Round(float64((at().At+step)*100))) / 100)
		sound.Play(sound.Drop)
		kit.Log("GradientEditor", "nudged", "stop", i)
	}
	b.OnShortcut(0, ui.KeyLeft, func() { nudge(-0.01) })
	b.OnShortcut(0, ui.KeyRight, func() { nudge(0.01) })
	// 握着时胀一点，松手弹回去；颜色跟着它的停止点走。
	grow := ui.AnimateTo(func() float32 { return 1 + 0.2*unit(held.Get()) }, ui.Snappy)
	ink := ui.AnimateColorTo(func() style.Color { return at().Color }, ui.Snappy)
	b.Style(style.Background(ink.Get), style.ScaleX(grow.Get), style.ScaleY(grow.Get))
}

// sorted copies stops in order along the bar.
func sorted(stops []ui.GradientStop) []ui.GradientStop {
	out := slices.Clone(stops)
	slices.SortStableFunc(out, func(a, b ui.GradientStop) int { return cmp.Compare(a.At, b.At) })
	return out
}

// sample is the gradient's color at at.
func sample(stops []ui.GradientStop, at float32) style.Color {
	s := sorted(stops)
	if at <= s[0].At {
		return s[0].Color
	}
	for i := 1; i < len(s); i++ {
		if at <= s[i].At {
			return s[i-1].Color.Mix(s[i].Color, (at-s[i-1].At)/max(s[i].At-s[i-1].At, 1e-6))
		}
	}
	return s[len(s)-1].Color
}

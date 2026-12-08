package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StickyNote is one whiteboard note at a fractional position.
type StickyNote struct {
	ID, Text string
	X, Y     float64
}

// Whiteboard drags sticky notes on a canvas; cue Drop.
func Whiteboard(notes *[]StickyNote) ui.Element {
	c := ui.Current()
	if notes == nil || len(*notes) == 0 {
		panic("project: Whiteboard needs notes")
	}
	ids := make([]string, len(*notes))
	for i, note := range *notes {
		ids[i] = note.ID
	}
	unique("Whiteboard", ids)
	t := ui.Untrack(c.Theme)
	root := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(80)), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.Surface), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
	kit.Arrive(root, style.Transform{Y: t.Space(2)}, 0)
	step := t.Space(5)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		dot := t.Space(0.25)
		for y := r.Y + step; y < r.Y+r.H; y += step {
			for x := r.X + step; x < r.X+r.W; x += step {
				p.Fill(ui.Rect{X: x - dot, Y: y - dot, W: 2 * dot, H: 2 * dot}, style.Palette.Border, dot)
			}
		}
	}))
	root.Children(func() {
		for i, note := range *notes {
			if note.ID == "" || note.Text == "" || note.X < 0 || note.X > 1 || note.Y < 0 || note.Y > 1 || !finite(note.X) || !finite(note.Y) {
				panic(fmt.Sprintf("project: Whiteboard has an invalid note %q", note.ID))
			}

			ink := labelInk(t, note.ID)
			card := ui.ButtonBase().Style(style.Position(style.Absolute), style.Width(t.Space(36)), style.Padding(t.Space(2.5)), style.Radius(t.Space(1)), style.Background(t.Background.Mix(ink, 0.16)), style.BorderWidth(1), style.BorderColor(ink.Alpha(0.35)), style.Cursor(style.CursorGrab)).Focusable().Label(note.Text).Key(note.ID)

			// 白板与便签的盒子要等布局之后才有：Size 是那之后的读数，位置每次
			// 重算都现读，窗口一缩、便签一长，能走到的界也跟着收。
			area, noteSize := root.Size(), card.Size()
			// 位置先在这里夹一次，之后由两条信号当家：拖动只改信号，宿主切片
			// 经 Watch 跟着走，Left/Top 绑在信号上才动得起来。
			px := ui.NewSignal(max(0, min(1, (*notes)[i].X)))
			py := ui.NewSignal(max(0, min(1, (*notes)[i].Y)))
			ui.Watch(px.Get, func(v, _ float64) { (*notes)[i].X = v })
			ui.Watch(py.Get, func(v, _ float64) { (*notes)[i].Y = v })
			// 摆放要等到布局期现算：装配那一轮 root 与卡片都是 0 号盒子，把当场的
			// 宽度钉进闭包，便签就全叠在左上角。界是「容器减去自己」的那一段。
			place := func(sig *ui.Signal[float64], vertical bool) func() float32 {
				return func() float32 {
					a, n := area.Get(), noteSize.Get()
					span, slack := a.Width, max(0, a.Width-n.Width)
					if vertical {
						span, slack = a.Height, max(0, a.Height-n.Height)
					}
					if span <= 0 {
						return 0
					}
					limit := float64(slack) / float64(span)
					return float32(max(0, min(limit, sig.Get()))) * span
				}
			}
			card.Style(style.Left(place(px, false)), style.Top(place(py, true)))
			// 拖动是事件而不是每帧的询问：按下记起点，移动按增量改位置，松开报一声。
			held, moved := ui.NewSignal(false), ui.NewSignal(false)
			var lastX, lastY float32
			card.OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					lastX, lastY = ev.X, ev.Y
					held.Set(true)
				case ui.PointerMove:
					if !held.Peek() {
						return
					}
					dx, dy := ev.X-lastX, ev.Y-lastY
					lastX, lastY = ev.X, ev.Y
					// 事件里量得到当下的盒子，撞墙的界按便签自己的大小现算。
					a, n := root.LayoutBounds(), card.LayoutBounds()
					if a.W <= 0 || a.H <= 0 || (dx == 0 && dy == 0) {
						return
					}
					xLimit := float64(max(0, a.W-n.W)) / float64(a.W)
					yLimit := float64(max(0, a.H-n.H)) / float64(a.H)
					x := max(0, min(xLimit, px.Peek()+float64(dx)/float64(a.W)))
					y := max(0, min(yLimit, py.Peek()+float64(dy)/float64(a.H)))
					if x == px.Peek() && y == py.Peek() {
						return
					}
					px.Set(x)
					py.Set(y)

					moved.Set(true)
				case ui.PointerRelease, ui.PointerCancel:
					if !held.Peek() {
						return
					}
					held.Set(false)
					if moved.Peek() {
						moved.Set(false)
						sound.Play(sound.Drop)
						kit.Log("Whiteboard", "moved", "id", note.ID)
					}
				}
			})
			// 拿起来就浮起：缩放与阴影都读「正被拖」这条信号，阴影高度再叠
			// 一条动画值，松手后自己落回去。
			lift := ui.AnimateTo(func() float32 { return unit(held.Get()) }, ui.Snappy)
			card.Style(style.Scale(func() float32 { return 1 + 0.03*unit(held.Get()) }))
			card.Style(style.Shadow(func() style.BoxShadow {
				return style.BoxShadow{X: 0, Y: 1 + 3*lift.Get(), Blur: 3 + 9*lift.Get(), Spread: 0, Color: kit.Shade(0.06 + 0.08*lift.Get())}
			}))
			card.Children(func() {
				ui.Text(note.Text).Style(style.FontSize(t.Rem(0.8)), style.Width(style.Fill))
			})
		}
	})
	return root
}

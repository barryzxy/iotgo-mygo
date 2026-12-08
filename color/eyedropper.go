package color

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Eyedropper picks a color from a strip under the pointer.
func Eyedropper(label string, colors []s.Color, value *s.Color) ui.Element {
	c := ui.Current()
	if label == "" || len(colors) == 0 || value == nil {
		panic("color: Eyedropper needs a label, colors and a color")
	}
	t := ui.Untrack(c.Theme)
	w, h := t.Space(64), t.Space(10)
	cell := w / float32(len(colors))
	back, forth := ui.KeyLeft, ui.KeyRight
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back, forth = forth, back
	}
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(3)), s.Align(s.Center))
	return root.Children(func() {
		strip := kit.Press(ui.ButtonBase().Label(label).Style(s.Width(w), s.Height(h),
			s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Cursor(s.CursorCrosshair)))
		hot := kit.Hover(strip)
		// 选中的格子住进信号：指针、方向键和点按都改它，色块与高亮跟着变。
		at := ui.NewSignal(0)
		picked := ui.NewSignal(*value)
		pick := func(i int) { at.Set(min(len(colors)-1, max(0, i))) }
		strip.OnShortcut(0, back, func() { pick(at.Peek() - 1) })
		strip.OnShortcut(0, forth, func() { pick(at.Peek() + 1) })
		strip.OnPointerMove(func(x, _ float32) { pick(int(x / cell)) })
		strip.OnClick(func() {
			i := at.Peek()
			picked.Set(colors[i])
			*value = colors[i]
			root.SetChanged()
			sound.Play(sound.Pop)
			kit.Log("Eyedropper", "picked", "index", i)
		})
		// Draw 不订阅绑定：把选中格与焦点在 Effect 里读成快照，再让 strip 重画。
		shown, ring := 0, false
		ui.Effect(func() {
			shown = at.Get()
			ring = strip.Focused() || hot.Get()
			strip.Repaint()
		})
		strip.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
			for k, col := range colors {
				p.Fill(ui.Rect{X: r.X + float32(k)*cell, Y: r.Y, W: cell + 0.5, H: r.H}, col, 0)
			}
			if ring {
				p.Border(ui.Rect{X: r.X + float32(shown)*cell + 1, Y: r.Y + 1, W: cell - 2, H: r.H - 2}, s.Palette.Background, 2, t.Radius/2)
			}
		}))
		loupe := swatchOf(func() s.Color { return colors[at.Get()] }, hexOf(colors[at.Peek()]), t.Space(12), t.Space(12)).Style(s.Radius(999))
		// 悬停或拿住焦点时放大镜鼓一点，动画值接到样式上。
		grow := ui.AnimateTo(func() float32 { return 1 + 0.1*unit(strip.Focused() || hot.Get()) }, ui.Bouncy)
		loupe.Style(s.ScaleX(grow.Get), s.ScaleY(grow.Get))
		swatchOf(picked.Get, hexOf(picked.Peek()), t.Space(6), t.Space(6))
	})
}

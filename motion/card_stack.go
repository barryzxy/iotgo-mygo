package motion

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CardStackOptions tune a CardStack.
type CardStackOptions struct {
	// Empty shows once every card is gone; "No more cards".
	Empty string
}

// CardStack stacks cards; drag the top away for the next.
func CardStack(n int, top *ui.Signal[int], card func(i int), o CardStackOptions) ui.Element {
	c := ui.Current()
	if n < 0 || top == nil || card == nil {
		panic("motion: CardStack needs n ≥ 0, a top signal and a card")
	}
	if v := top.Peek(); v < 0 || v > n {
		panic("motion: CardStack needs a top from 0 to n")
	}
	if o.Empty == "" {
		o.Empty = "No more cards"
	}
	t := ui.Untrack(c.Theme)
	away := t.Space(120)
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))))
	drag := ui.NewSignal(ui.Point{})
	fling := func(p ui.Point) ui.Point {
		switch {
		case p.X > away/4:
			return ui.Point{X: away}
		case p.X < -away/4:
			return ui.Point{X: -away}
		}
		return ui.Point{}
	}
	stack := func() {
		// kit.Slide 只按 top 换页：这一轮搭出来的牌由它决定，体内读一次就够。
		curTop := top.Peek()
		if curTop == n {
			ui.Text(o.Empty).Style(s.Padding(t.Space(4)), s.TextColor(s.Palette.TextMuted)).Label(o.Empty)
			return
		}
		for i := min(curTop+3, n) - 1; i >= curTop; i-- {
			idx := i
			face := ui.Box().Style(s.ColumnStart(1), s.RowStart(1)).Key(i).Label(fmt.Sprintf("Card %d", idx))
			depth := ui.AnimateTo(func() float32 { return float32(idx - top.Get()) }, ui.Snappy)
			d := depth.Get
			face.Style(s.ScaleX(func() float32 { return 1 - 0.05*d() }), s.ScaleY(func() float32 { return 1 - 0.05*d() }), s.Y(func() float32 { return d() * t.Space(2) }))
			if idx == curTop {
				face.Focusable().Draggable(drag, ui.DraggableOptions{
					Axis: s.Horizontal, Snap: fling, Animation: ui.Snappy,
					OnSettle: func(at ui.Point) {
						if at != (ui.Point{}) {
							top.Set(top.Get() + 1)
							drag.Set(ui.Point{})
							root.SetChanged()
							sound.Play(sound.Swipe)
							kit.Log("CardStack", "dismissed", "index", idx)
						}
					},
				})
				// 牌在手上：倾角与透明度都跟着 drag 走，读放进绑定，不在体内读。
				shift := func() float32 { return drag.Get().X }
				face.Style(s.Rotate(func() float32 { return 12 * shift() / away }), ui.LiveOpacity(func() float32 { return 1 - min(abs(shift())/away, 1) }))
			}
			face.Children(func() {
				kit.Card().Style(s.Padding(t.Space(4))).Children(func() { card(idx) })
			})
		}
	}
	return root.Children(func() {
		slidePages(top, t.Space(8), stack)
	})
}

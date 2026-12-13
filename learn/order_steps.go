package learn

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// OrderStepsOptions 文案化list；Count 取 placed and total.。
type OrderStepsOptions struct{ Title, Count, Done string }

// OrderSteps drags steps into order; cue Drop.
//
// 落子改的是宿主切片，视图只建一次：一次移动后把 rev 加一，行列表在
// ui.DynamicOn 里按新顺序重排；拖动悬停是否算数也按载荷里的列表身份判断。
func OrderSteps(steps *[]string, correct []string, o OrderStepsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Put the steps in order")
	if steps == nil || len(correct) < 2 || len(*steps) != len(correct) {
		panic(fmt.Sprintf("learn: OrderSteps %q needs at least 2 steps, as many as the answer", o.Title))
	}
	unique("OrderSteps", correct)
	if !slices.Equal(slices.Sorted(slices.Values(*steps)), slices.Sorted(slices.Values(correct))) {
		panic(fmt.Sprintf("learn: OrderSteps %q steps are not the answer's steps", o.Title))
	}
	def(&o.Count, "%d of %d in place")
	def(&o.Done, "In order")
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	id := ui.NewSignal(new(int))
	rev := ui.NewSignal(0)
	move := func(from, to int) {
		s := (*steps)[from]
		*steps = slices.Insert(slices.Delete(slices.Clone(*steps), from, from+1), to, s)
		rev.Update(func(v int) int { return v + 1 })
		sound.Play(sound.Drop)
		kit.Log("OrderSteps", "moved", "from", from, "to", to)
	}
	root.Children(func() {
		ui.DynamicOn(rev.Get, func(int) {
			placed := 0
			for i, s := range *steps {
				if s == correct[i] {
					placed++
				}
			}
			all := placed == len(correct)
			kit.CardHead("list-ordered", o.Title, func() {
				if all {
					kit.Arrive(kit.Chip(o.Done, style.Palette.Success), style.Transform{Scale: 0.7}, 0)
				} else {
					kit.Chip(fmt.Sprintf(o.Count, placed, len(correct)), style.Palette.Accent)
				}
			})
			list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5)), style.Padding(t.Space(3)))
			list.Children(func() {
				for i, s := range *steps {
					good := s == correct[i]
					row := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center), style.Padding(t.Space(2), t.Space(2.5)), style.Radius(t.Radius), style.Cursor(style.CursorGrab), ui.Animate(&ui.Transition{Animation: ui.Snappy, Position: true})).Label(s).Focusable().Drag(stepDrag{list: id.Peek(), from: i}).Key(strconv.Quote(s))
					rowHot := kit.Hover(row)
					over := ui.NewSignal(false)
					// 只有拖着自己这张列表的步才算落点：别处拖来的东西不算。
					row.OnDragOver(func(d stepDrag, isOver bool) {
						over.Set(isOver && d.list == id.Peek())
					})
					row.OnDrop(func(d stepDrag, at ui.Point) {
						over.Set(false)
						if d.list != id.Peek() || d.from == i {
							return
						}
						move(d.from, i)
					})
					// 从主题读而不是 style.Palette：下面要把这一色混向强调色，而
					// Color.Mix 把 palette 符号色当黑色参与混合。
					ink := t.Border
					if good {
						ink = t.Success
					}
					row.Style(style.Background(ui.AnimateColorTo(func() style.Color {
						return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())).Mix(t.Accent.Alpha(0.12), unit(over.Get()))
					}, ui.Snappy).Get))
					row.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return ink.Mix(t.Accent, unit(over.Get())) }, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						glyph("grip-vertical", 16).Style(style.TextColor(style.Palette.TextMuted))
						badge := ui.Box().Style(style.Width(t.Space(6)), style.Height(t.Space(6))).Style(style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center), style.Radius(999))
						badge.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.SurfaceHover.Mix(t.Success, unit(good)) }, ui.Snappy).Get))
						badge.Style(style.TextColor(ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.AccentText, unit(good)) }, ui.Snappy).Get))
						badge.Children(func() {
							ui.Text(fmt.Sprint(i+1)).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.NoShrink(true))
						})
						ui.Text(s).Style(style.FontSize(t.Rem(0.84)), style.Grow(1), style.MinWidth(0))
					})
				}
			})
		})
	})
	return root
}

type stepDrag struct {
	list *int
	from int
}

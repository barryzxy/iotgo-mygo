package learn

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Lesson is one stop on a path; done lessons lead.
type Lesson struct {
	Title, Icon string
	Minutes     int
	Done        bool
}

// LessonPathOptions word the path; Meta takes number and minutes.
type LessonPathOptions struct{ Meta, Locked string }

// LessonPath winds lessons down a path; cue Select.
func LessonPath(lessons []Lesson, picked *int, o LessonPathOptions) ui.Element {
	c := ui.Current()
	if picked == nil || len(lessons) == 0 || *picked < -1 || *picked >= len(lessons) {
		panic("learn: LessonPath needs lessons and a pick in range")
	}
	titles := make([]string, len(lessons))
	current := len(lessons)
	for i, l := range lessons {
		if l.Icon == "" || l.Minutes < 0 {
			panic(fmt.Sprintf("learn: LessonPath lesson %q needs an icon and minutes of at least 0", l.Title))
		}
		if l.Done && current < i {
			panic(fmt.Sprintf("learn: LessonPath lesson %q is done after an open one", l.Title))
		}
		if !l.Done && current == len(lessons) {
			current = i
		}
		titles[i] = l.Title
	}
	unique("LessonPath", titles)
	def(&o.Meta, "Lesson %d · %d min")
	def(&o.Locked, "%s, locked")
	t := ui.Untrack(c.Theme)
	node, rowH := t.Space(12), t.Space(17)
	// 宿主的 *picked 经信号镜像：视图只装配一次，选中态只能由绑定读出来。
	pick := ptrInt(picked)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		canvas := ui.Box().Style(s.Width(s.Fill), s.Height(float32(len(lessons))*rowH+t.Space(4)))
		// 装配那一轮画布还没被排过，量到的宽度是 0，而视图不会再跑一遍：
		// 摆位要等绘制期把宽度落进信号，再让下面的绑定跟着走。
		w := ui.NewSignal(canvas.LayoutBounds().W)
		kit.Settle(canvas, []float32{w.Peek()}, func() []float32 {
			w.Set(canvas.LayoutBounds().W)
			return []float32{w.Peek()}
		})
		amp := func() float32 { return min(w.Get()*0.22, t.Space(18)) }
		at := func(i int) (float32, float32) {
			return w.Get()/2 + amp()*float32(math.Sin(float64(i)*math.Pi/2)), t.Space(2) + float32(i)*rowH + rowH/2
		}
		// 连线与脉冲都画在一条 Draw 里，不建动画值：入场走 kit.Ramp，
		// 脉冲走 kit.Cycle，两者都借绘制期的时钟自己索要下一帧。
		// 脉冲只在还有下一课时转：全部走完就没人读它，也不再白索要帧。
		var pulse func(p *ui.Painter) float32
		if current < len(lessons) {
			pulse = kit.Cycle(1400 * time.Millisecond)
		}
		trim := kit.Ramp(900*time.Millisecond, ui.EaseOut)
		canvas.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
			for i := 1; i < len(lessons); i++ {
				x0, y0 := at(i - 1)
				x1, y1 := at(i)
				var seg ui.Path
				mid := (y0 + y1) / 2
				seg.MoveTo(r.X+x0, r.Y+y0).CubeTo(r.X+x0, r.Y+mid, r.X+x1, r.Y+mid, r.X+x1, r.Y+y1)
				ink := t.Border
				if lessons[i].Done || i == current {
					ink = t.Accent.Alpha(0.6)
				}
				span := trim(p)*float32(len(lessons)-1) - float32(i-1)
				if span > 0 {
					p.StrokePath(seg.Trim(0, min(1, span)), t.Space(1), ink)
				}
			}
			if pulse != nil {
				x, y := at(current)
				k := ui.EaseOut(pulse(p))
				h := node/2 + t.Space(3)*k
				p.FillPath(ring(r.X+x, r.Y+y, h), t.Accent.Alpha(0.25*(1-k)))
			}
		}))
		canvas.Children(func() {
			for i, l := range lessons {
				open := i <= current
				ink := t.TextMuted
				switch {
				case l.Done:
					ink = t.Success
				case i == current:
					ink = t.Accent
				}
				label := l.Title
				if !open {
					label = fmt.Sprintf(o.Locked, l.Title)
				}
				b := kit.Press(ui.ButtonBase().Label(label).Style(
					s.Position(s.Absolute), s.Align(s.Center), s.Justify(s.Center), s.Radius(999),
					s.Width(node), s.Height(node),
					s.Left(func() float32 { x, _ := at(i); return x - node/2 }),
					s.Top(func() float32 { _, y := at(i); return y - node/2 })).
					Checked(func() bool { return pick.Get() == i }).
					Disabled(func() bool { return !open })).Key(strconv.Quote(l.Title))
				fill := l.Done || i == current
				b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(ink, unit(fill)) }, ui.Snappy).Get))
				b.Style(s.BorderWidth(t.Space(0.75)), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Text, unit(pick.Get() == i)) }, ui.Snappy).Get))
				b.Style(s.TextColor(t.TextMuted.Mix(t.AccentText, unit(fill))))
				kit.Arrive(b, s.Transform{Scale: 0.5}, time.Duration(i)*90*time.Millisecond).Children(func() {
					mark := l.Icon
					switch {
					case l.Done:
						mark = "check"
					case !open:
						mark = "lock"
					}
					glyph(mark, 22)
				})
				right := func() bool { x, _ := at(i); return x <= w.Get()/2 }
				room := func() float32 { return max(t.Space(10), w.Get()/2-amp()/2-node/2-t.Space(6)) }
				col := ui.Column().Style(s.Position(s.Absolute), s.Width(room), s.Gap(t.Space(0.5)),
					s.Top(func() float32 { _, y := at(i); return y - t.Space(4.5) }),
					s.Left(func() float32 {
						x, _ := at(i)
						if right() {
							return x + node/2 + t.Space(3)
						}
						return x - node/2 - t.Space(3) - room()
					}),
					s.Dynamic(func() s.Attr {
						if right() {
							return s.Align(s.Start)
						}
						return s.Align(s.End)
					}))
				col.Children(func() {
					ui.Text(l.Title).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.TextMuted, unit(!open))), s.MaxWidth(room), s.SingleLine(true))
					kit.Muted(fmt.Sprintf(o.Meta, i+1, l.Minutes)).Style(s.FontSize(t.Rem(0.68)), s.MaxWidth(room), s.SingleLine(true))
				})
				b.OnClick(func() {
					if open && pick.Peek() != i {
						pick.Set(i)
						sound.Play(sound.Select)
						kit.Log("LessonPath", "picked", "lesson", i)
					}
				})
			}
		})
	})
	return root
}

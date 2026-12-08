package chat

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Reaction is an emoji count; Mine when I gave it.
type Reaction struct {
	Emoji string
	Count int
	Mine  bool
}

// Reactions shows emoji counts; a tap toggles mine.
func Reactions(label string, items *[]Reaction) ui.Element {
	c := ui.Current()
	if label == "" || items == nil || len(*items) == 0 {
		panic(fmt.Sprintf("chat: Reactions %q needs a label and items", label))
	}
	for _, r := range *items {
		if r.Emoji == "" || r.Count < 0 || r.Mine && r.Count == 0 {
			panic(fmt.Sprintf("chat: Reactions %q items need an emoji and a count covering Mine", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(1)), s.Wrap(true)).Role(ui.RoleGroup).Label(label)
	// 每一格的脸色、数字和弹跳都读自己的信号：点一下，只有那一格动。
	frames := []ui.Keyframe{{Value: 1}, {At: time.Millisecond, Value: 1.4}, {At: 220 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}
	return root.Children(func() {
		for i := range *items {
			r := &(*items)[i]
			mine := ui.NewSignal(r.Mine)
			count := ui.NewSignal(r.Count)
			pop := ui.Keyframes(frames)
			b := kit.Press(ui.ButtonBase().Label(r.Emoji).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999)).Checked(mine.Get)).Key(i)
			bHot := kit.Hover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if mine.Get() {
					return s.Palette.Accent.Alpha(0.12)
				}
				return t.Surface.Mix(t.SurfaceHover, unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
				if mine.Get() {
					return s.Palette.Accent
				}
				return s.Palette.Border
			}, ui.Snappy).Get))
			b.OnClick(func() {
				mine.Set(!mine.Peek())
				if mine.Peek() {
					count.Set(count.Peek() + 1)
				} else {
					count.Set(count.Peek() - 1)
				}
				r.Mine, r.Count = mine.Peek(), count.Peek()
				pop.Play(frames)
				sound.Play(sound.Pop)
				kit.Log("Reactions", "toggled", "index", i, "mine", r.Mine)
			})
			b.Children(func() {
				ui.Text(r.Emoji).Style(s.ScaleX(pop.Get), s.ScaleY(pop.Get))
				kit.Numeric(func() string { return strconv.Itoa(count.Get()) }).Style(s.FontSize(t.Rem(0.85)))
			})
		}
	})
}

package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Chapter is a titled start point in a clip.
type Chapter struct {
	Title string
	At    time.Duration
}

// ChaptersOptions tune a Chapters.
type ChaptersOptions struct{}

// Chapters lists chapters; picking one moves pos to its start.
func Chapters(label string, chapters []Chapter, pos *time.Duration, o ChaptersOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(chapters) == 0 || pos == nil || *pos < 0 {
		panic(fmt.Sprintf("media: Chapters %q needs a label, chapters and a pos not negative", label))
	}
	for i, ch := range chapters {
		if ch.Title == "" || ch.At < 0 || (i > 0 && ch.At <= chapters[i-1].At) {
			panic(fmt.Sprintf("media: Chapters %q chapters need titles and rising starts", label))
		}
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	at := host(pos)
	// 当前章节是 pos 的函数：点一行写回 pos，高亮与字色都跟着换，不必重挂。
	now := func() int {
		n := -1
		for i, ch := range chapters {
			if at.Get() >= ch.At {
				n = i
			}
		}
		return n
	}
	return root.Children(func() {
		for i, ch := range chapters {
			i, ch := i, ch
			on := func() bool { return i == now() }
			r := kit.Press(ui.ButtonBase().Label(ch.Title).Checked(on).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).Key(i)
			hot := kit.Hover(r)
			// 入场与换色一次说清：Enter 管从哪儿来，Colors 管高亮溜过去。
			r.Style(
				s.Enter(s.Translate(0, t.Space(1.5))),
				s.Background(ui.AnimateColorTo(func() s.Color {
					if on() {
						return s.Palette.Accent.Alpha(0.1)
					}
					return s.Palette.SurfaceHover.Alpha(unit(hot.Get()))
				}, ui.Snappy).Get),
				ui.Animate(&ui.Transition{Pose: true, Opacity: true, Colors: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut, Delay: time.Duration(i) * 30 * time.Millisecond}}),
			).Children(func() {
				kit.Numeric(clock(ch.At)).Style(s.TextColor(s.Palette.TextMuted), s.Width(t.Space(12)), s.NoShrink(true))
				ui.Text(ch.Title).Style(s.SingleLine(true), s.Grow(1), s.TextColor(ui.AnimateColorTo(func() s.Color {
					if on() {
						return s.Palette.Accent
					}
					return s.Palette.Text
				}, ui.Snappy).Get))
			})
			r.OnClick(func() {
				if at.Peek() == ch.At {
					return
				}
				at.Set(ch.At)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Chapters", "jumped", "index", i)
			})
		}
	})
}

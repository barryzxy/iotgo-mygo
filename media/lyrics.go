package media

import (
	"fmt"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Line is a lyric shown from At.
type Line struct {
	At   time.Duration
	Text string
}

// LyricsOptions tune a Lyrics.
type LyricsOptions struct {
	// Height of the view; zero gives the default.
	Height float32
}

// Lyrics lights the line at pos and scrolls to it.
func Lyrics(label string, lines []Line, pos *time.Duration, o LyricsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 || pos == nil {
		panic(fmt.Sprintf("media: Lyrics %q needs a label, lines and a pos", label))
	}
	for i, l := range lines {
		if l.Text == "" || l.At < 0 || i > 0 && l.At < lines[i-1].At {
			panic(fmt.Sprintf("media: Lyrics %q lines need text and rising times", label))
		}
	}
	t := ui.Untrack(c.Theme)
	size("Lyrics", label, &o.Height, t.Space(48))
	// pos 由播放器推进，行的高亮是它的函数：装配时定下亮哪一行会停在开头，
	// 所以每一行都绑到同一条信号上，播到哪亮到哪。
	at := host(pos)
	now := func() int {
		n := -1
		for i, l := range lines {
			if l.At <= at.Get() {
				n = i
			}
		}
		return n
	}
	root := ui.ScrollView().Style(s.Width(s.Fill), s.Height(o.Height)).Label(label)
	rows := make([]ui.Element, len(lines))
	root.Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(4), t.Space(2))).Children(func() {
			for i, l := range lines {
				i := i
				on := func() bool { return i == now() }
				row := ui.Text(l.Text).Style(s.FontSize(t.Rem(1.15)), s.FontWeight(s.Bold), s.Origin(0, 0.5),
					// 唱过的行压暗、当前行提亮，两者都走同一条颜色补间。
					s.TextColor(ui.AnimateColorTo(func() s.Color {
						switch {
						case on():
							return s.Palette.Text
						case i < now():
							return s.Palette.TextMuted.Alpha(0.55)
						}
						return s.Palette.TextMuted
					}, ui.Snappy).Get),
					s.Scale(func() float32 { return 1 + 0.04*unit(on()) }),
					ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Snappy}))
				rows[i] = row
			}
		})
	})
	// 换行就把那一行滚进视野：只对齐「能看见」就够，不用居中，免得画面一直跳。
	ui.Watch(at.Get, func(_, _ time.Duration) {
		if n := now(); n >= 0 {
			rows[n].ScrollIntoView(ui.ScrollIntoViewOptions{Animation: &ui.Snappy})
		}
	})
	return root
}

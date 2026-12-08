package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption is text shown from From until To.
type Caption struct {
	From, To time.Duration
	Text     string
}

// CaptionsOptions tune a Captions.
type CaptionsOptions struct{}

// Captions shows the caption at pos, fading between lines.
func Captions(label string, lines []Caption, pos *time.Duration, o CaptionsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 || pos == nil {
		panic(fmt.Sprintf("media: Captions %q needs a label, lines and a pos", label))
	}
	var end time.Duration
	for _, l := range lines {
		if l.Text == "" || l.From < end || l.To <= l.From {
			panic(fmt.Sprintf("media: Captions %q lines need text and must run in order without overlap", label))
		}
		end = l.To
	}
	t := ui.Untrack(c.Theme)
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	at := host(pos)
	// 当前是第几句由 pos 决定，而 pos 每帧都在走：这一行必须是信号的函数，
	// 不能在建件时算一次。整块字幕按句换 Key，旧句淡出、新句淡入。
	line := func() int {
		p := at.Get()
		for i, l := range lines {
			if p >= l.From && p < l.To {
				return i
			}
		}
		return -1
	}
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.MinHeight(t.Space(10))).Label(label)
	return root.Children(func() {
		ui.DynamicOn(line, func(i int) {
			if i < 0 {
				return
			}
			row := ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Justify(s.Center), s.AlignSelf(s.End),
				s.Enter(s.Translate(0, t.Space(1))), s.Exit(s.Translate(0, t.Space(1))),
				ui.Animate(&ui.Transition{Pose: true, Opacity: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}})).Key(i)
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				ui.Text(lines[i].Text).Style(s.TextAlign(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.Background(kit.Shade(0.72)), s.TextColor(ink))
			})
		})
	})
}

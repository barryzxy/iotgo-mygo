package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SeekBarOptions tune a SeekBar.
type SeekBarOptions struct {
	// Step is a key's seek; zero gives 5 s.
	Step time.Duration
}

// SeekBar seeks pos, showing buffered and played parts.
func SeekBar(label string, pos *time.Duration, buffered, total time.Duration, o SeekBarOptions) ui.Element {
	c := ui.Current()
	if label == "" || pos == nil || total <= 0 || *pos < 0 || *pos > total || buffered < 0 || buffered > total || o.Step < 0 {
		panic(fmt.Sprintf("media: SeekBar %q needs a total above 0 with pos and buffered within it", label))
	}
	if o.Step == 0 {
		o.Step = 5 * time.Second
	}
	t := ui.Untrack(c.Theme)
	// 位置这份状态和播放器共用：拨动写回指针，播放推进再由 host 的轮询带回来，
	// 所以拇指不用重挂载也会跟着走。
	at := host(pos)
	v := ui.NewSignal(at.Peek().Seconds())
	ui.Watch(at.Get, func(d, _ time.Duration) {
		if sec := d.Seconds(); math.Abs(sec-v.Peek()) > 1e-6 {
			v.Set(sec)
		}
	})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)))
	return root.Children(func() {
		kw, h, side := t.Space(3.5), t.Space(1), t.Space(5)
		played := func() float32 { return float32(v.Get() / total.Seconds()) }
		sl := ui.SliderBase(v, 0, total.Seconds(), ui.SliderOptions{Step: o.Step.Seconds()}).Label(label).
			Style(s.Width(s.Fill), s.Height(side), s.Padding(0, kw/2, 0, kw/2))
		sHot := kit.Hover(sl)
		held := kit.Pressed(sl)
		sl.OnChange(func() {
			at.Set(time.Duration(v.Get() * float64(time.Second)))
			root.SetChanged()
		})
		sl.Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
				y := (side - h) / 2
				ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.InsetEnd(0), s.Top(y), s.Height(h), s.Radius(999), s.Background(s.Palette.Border))
				ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(y), s.Height(h), s.Radius(999), s.Background(s.Palette.TextMuted.Alpha(0.35)),
					s.Width(s.Percent(100*float32(buffered.Seconds()/total.Seconds()))))
				ui.Box().Style(s.Position(s.Absolute), s.InsetStart(0), s.Top(y), s.Height(h), s.Radius(999), s.Background(s.Palette.Accent),
					s.Width(func() s.Length { return s.Percent(100 * played()) }))
				dx := -kw / 2
				if ui.Untrack(c.Direction) == ui.RightToLeft {
					dx = kw / 2
				}
				// 拇指只在按住、悬停或聚焦时放大：三个状态各是一条读数，姿态跟着它们算。
				ui.Box().Style(s.Position(s.Absolute), s.Radius(999), s.Background(s.Palette.Accent),
					s.InsetStart(func() s.Length { return s.Percent(100 * played()) }), s.Top((side-kw)/2)).
					Style(s.Width(kw), s.Height(kw)).Style(s.Translate(dx, 0),
					s.Scale(func() float32 {
						if held.Get() || sHot.Get() || sl.FocusWithin() {
							return 1.3
						}
						return 1
					}),
					ui.Animate(&ui.Transition{Pose: true, Animation: ui.Snappy}))
			})
		})
		released(sl, "SeekBar", func() float64 { return v.Get() })
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			kit.Numeric(func() string { return clock(at.Get()) }).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
			kit.Numeric(clock(total)).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
	})
}

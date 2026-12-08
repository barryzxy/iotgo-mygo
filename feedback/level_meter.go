package feedback

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var fall = ui.Animation{Duration: 700 * time.Millisecond, Ease: ui.EaseIn}

// LevelMeter is audio-style level bars whose peak falls back.
func LevelMeter(label string, level func() float64) ui.Element {
	c := ui.Current()
	if label == "" {
		panic("feedback: LevelMeter needs a label")
	}
	t := ui.Untrack(c.Theme)
	const n = 12
	// 校验留给下面那几条 compute：level 读的是信号，视图体里调一次就成了没有 watcher
	// 的读。Range 收 FloatValue，把 getter 交出去才跟着变。
	root := ui.Row().Style(s.Gap(t.Space(0.5)), s.Height(t.Space(5)), s.Align(s.End), s.AlignSelf(s.Start)).
		Role(ui.RoleMeter).Label(label).Range(0, 1, level)
	shown := ui.AnimateTo(func() float32 { return fraction("LevelMeter", level()) }, ui.Animation{Duration: 60 * time.Millisecond})
	peak := ui.AnimateTo(func() float32 { return fraction("LevelMeter", level()) }, fall)
	// 峰值涨时立刻跟上、落时缓缓退回：Jump 是一次写，写在 Watch 的 apply 里才合规，
	// effect 体内写会被报成越权写。读旧值用 Peek，apply 不在绑定里。
	ui.Watch(func() float32 { return fraction("LevelMeter", level()) }, func(v, _ float32) {
		if v >= peak.Peek() {
			peak.Jump(v)
		}
	})
	return root.Children(func() {
		for i := range n {
			at := float32(i+1) / n
			tint := s.Palette.Success
			switch {
			case at > 0.9:
				tint = s.Palette.Danger
			case at > 0.7:
				tint = s.Palette.Warning
			}
			bar := ui.Box().Key(i).Style(s.Width(t.Space(1.5)), s.Radius(t.Space(0.25)),
				s.Height(t.Space(1)+t.Space(4)*at))
			bar.Style(s.Background(func() s.Color {
				v, p := shown.Get(), peak.Get()
				lit := v >= at || p >= at && p < at+1.0/n
				if lit {
					return tint
				}
				return tint.Alpha(0.15)
			}))
		}
	})
}

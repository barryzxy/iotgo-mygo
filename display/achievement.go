package display

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Achievement shows an icon, name and unlock shine.
func Achievement(name, iconName string, unlocked func() bool) ui.Element {
	c := ui.Current()
	if name == "" {
		panic("display: Achievement needs a name")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Padding(theme.InsetChip.Pad()), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	run := ui.NewSignal(uint64(0))
	shineFrames := []ui.Keyframe{
		{Value: 0},
		{At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
	}
	shine := ui.Keyframes(shineFrames, ui.KeyframeOptions{NonMotion: true})
	// 解锁的那一下走 Watch 的 apply：apply 写信号像 handler 一样合法，Effect 里写会
	// 当场报出来。0.11.1 靠视图每帧重建去发现 u 变了，1.0 的视图只跑一次，所以把
	// 「读宿主的状态」交给 compute 去跟——宿主给的是读信号的函数时它才追得上。
	ui.Watch(unlocked, func(up, before bool) {
		if !up || before {
			return
		}
		run.Set(run.Get() + 1)
		shine.Play(shineFrames)
	})
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		if unlocked() {
			return s.Palette.Accent.Alpha(0.14)
		}
		return s.Palette.Surface
	}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
		if unlocked() {
			return s.Palette.Accent
		}
		return s.Palette.TextMuted
	}, ui.Snappy).Get))
	ui.Show(func() bool { return run.Get() > 0 }, func() {
		root.DrawOver(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
			if v := shine.Get(); v < 1 {
				w := r.W / 3
				x := r.X - w + (r.W+2*w)*v
				g := ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
					{Color: s.Palette.AccentText.Alpha(0), At: 0},
					{Color: s.Palette.AccentText.Alpha(0.35), At: 0.5},
					{Color: s.Palette.AccentText.Alpha(0), At: 1},
				}}
				p.FillGradient(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, g, 0)
			}
		}))
	})
	return root.Children(func() {
		ui.Icon(icon.Must(iconName)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
		ui.Text(name).Style(s.FontSize(t.Rem(0.85)))
	})
}

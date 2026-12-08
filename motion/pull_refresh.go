package motion

import (
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PullRefreshOptions tune a PullRefresh.
type PullRefreshOptions struct {
	Pull, Release, Busy string
}

// PullRefresh sets refreshing when content is pulled past a threshold.
func PullRefresh(refreshing *bool, o PullRefreshOptions, content func()) ui.Element {
	if refreshing == nil || content == nil {
		panic("motion: PullRefresh needs a refreshing pointer and content")
	}
	if o.Pull == "" {
		o.Pull = "Pull to refresh"
	}
	if o.Release == "" {
		o.Release = "Release to refresh"
	}
	if o.Busy == "" {
		o.Busy = "Refreshing…"
	}
	t := ui.Untrack(ui.Current().Theme)
	reach, hold, give := t.Space(12), t.Space(10), t.Space(60)
	root := ui.Column().Style(s.Overflow(s.ClipY))
	drag := ui.NewSignal(ui.Point{})
	// refreshing 是宿主的普通指针：双向镜像成信号，谁改都跟得到。
	busy := ptrBool(refreshing)
	pull := func() float32 { return max(drag.Get().Y, 0) }
	y := ui.AnimateTo(func() float32 {
		if busy.Get() {
			return hold
		}
		return ui.Rubberband(pull(), 0, 0, give)
	}, ui.Snappy)
	spin := ui.Loop(900*time.Millisecond, ui.Linear)
	turn := ui.AnimateTo(func() float32 {
		if max(pull(), y.Get()) >= reach {
			return 180
		}
		return 0
	}, ui.Snappy)
	shift := func() float32 {
		if busy.Get() {
			return hold
		}
		return max(pull(), y.Get())
	}
	// 宿主收工那一趟把手感清零：写在 apply 里，读留给 compute。
	ui.Watch(busy.Get, func(v, was bool) {
		if was && !v {
			drag.Set(ui.Point{})
			y.Jump(0)
		}
	})
	return root.Children(func() {
		ui.Show(func() bool { return shift() > 0 }, func() {
			ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.InsetEnd(0), s.Height(shift), s.Overflow(s.ClipY), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				// 图形与转角都跟 busy 走：写成绑定，切到转圈那一格才看得见。
				ic := ui.Icon(func() *ui.SVG {
					if busy.Get() {
						return icon.Must("loader-circle")
					}
					return icon.Must("arrow-down")
				}).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ic.Style(s.Rotate(func() float32 {
					if busy.Get() {
						return spin.Get() * 360
					}
					return turn.Get()
				}))
				ui.Text(func() string {
					if busy.Get() {
						return o.Busy
					}
					if max(pull(), y.Get()) >= reach {
						return o.Release
					}
					return o.Pull
				}).Style(s.FontSize(t.Rem(0.85)))
			})
		})
		feed := ui.Column().Style(s.Background(s.Palette.Background), s.Y(y.Get)).Label("feed")
		feed.Focusable().Draggable(drag, ui.DraggableOptions{
			Axis:   s.Vertical,
			Bounds: &ui.Rect{H: give},
			OnSettle: func(at ui.Point) {
				p := max(at.Y, 0)
				if p >= reach && !busy.Get() {
					busy.Set(true)
					sound.Play(sound.Pop)
					kit.Log("PullRefresh", "refresh")
				}
				drag.Set(ui.Point{})
			},
		})
		feed.Children(content)
	})
}

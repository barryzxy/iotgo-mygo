package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HoldToRecordOptions name the hints.
type HoldToRecordOptions struct {
	Hint, CancelHint string
}

// HoldToRecord records while held; sliding away cancels.
func HoldToRecord(label string, recording *bool, onCancel func(), o HoldToRecordOptions) ui.Element {
	c := ui.Current()
	if label == "" || recording == nil || onCancel == nil {
		panic(fmt.Sprintf("chat: HoldToRecord %q needs a label, recording and a cancel func", label))
	}
	def(&o.Hint, "Hold to record")
	def(&o.CancelHint, "Release to cancel")
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	// 按住开始、抬手结束：状态写回宿主，界面读镜像信号。
	rec := host(recording)
	set := func(v bool) {
		*recording = v
		rec.Set(v)
	}
	held, startY, cancelled := false, float32(0), false
	var btn ui.Element
	root.Children(func() {
		btn = kit.Press(ui.ButtonBase().Label(label).Tooltip(o.Hint).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).
			Checked(rec.Get))
		bHot := wireHover(btn)
		btn.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			if rec.Get() {
				return s.Palette.Danger
			}
			return s.Palette.SurfaceHover.Alpha(unit(bHot.Get()))
		}, ui.Snappy).Get)).Style(s.TextColor(func() s.Color {
			if rec.Get() {
				return s.Palette.AccentText
			}
			return s.Palette.Text
		})).Children(func() { ui.Icon(icon.Must("mic")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		ui.Show(rec.Get, func() {
			hint := kit.Muted(o.CancelHint).Style(s.FontSize(t.Rem(0.8)))
			kit.Arrive(hint, s.Transform{}, 0)
		})
	})
	// 往上滑过一屏的一点就作废：按下时记下起点，移动里比 y。
	btn.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			held, startY, cancelled = true, ev.Window.Y, false
			set(true)
			sound.Play(sound.Toggle)
			kit.Log("HoldToRecord", "recording", true)
		case ui.PointerMove:
			if !held || cancelled || !rec.Peek() {
				return
			}
			if ev.Window.Y-startY < -t.Space(14) {
				cancelled = true
				set(false)
				onCancel()
				sound.Play(sound.Close)
				kit.Log("HoldToRecord", "cancelled")
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !held {
				return
			}
			held, startY = false, 0
			if rec.Peek() {
				set(false)
				sound.Play(sound.Toggle)
				kit.Log("HoldToRecord", "recording", false)
			}
			cancelled = false
		}
	})
	return root
}

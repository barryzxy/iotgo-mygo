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
	t := c.Theme()
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2)), s.Align(s.Center)).Role(ui.RoleGroup).Label(label)
	held := ui.NewSignal[bool](false)
	slid := ui.Local(root, "slid", func() float32 { return 0 })
	cancelled := ui.NewSignal[bool](false)
	var btn ui.Element
	root.Children(func() {
		btn = kit.Press(ui.ButtonBase().Label(label).Tooltip(o.Hint).Style(s.Width(t.Space(11)), s.Height(t.Space(11))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).
			Checked(*recording))
		fg, bg := s.Palette.Text, s.Palette.SurfaceHover.Alpha(unit(btn.Hovered()))
		if *recording {
			fg, bg = s.Palette.AccentText, s.Palette.Danger
		}
		btn.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return fg }, ui.Snappy).Get)).Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).
			Children(func() { ui.Icon(icon.Must("mic")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
		if *recording {
			hint := kit.Muted(o.CancelHint).Style(s.FontSize(t.Rem(0.8)))
			kit.Arrive(hint, s.Transform{}, 0)
		}
	})
	btn.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			held.Set(true)
		}
		return false
	})
	_, dy, down := btn.Dragged()
	if down {
		*slid += dy
	}
	switch {
	case held.Peek() && !*recording && !cancelled.Peek():
		*recording = true
		*slid = 0
		root.SetChanged()
		sound.Play(sound.Toggle)
		kit.Log("HoldToRecord", "recording", true)
	case held.Peek() && *recording && !cancelled.Peek() && *slid < -t.Space(14):
		cancelled.Set(true)
		*recording = false
		onCancel()
		root.SetChanged()
		sound.Play(sound.Close)
		kit.Log("HoldToRecord", "cancelled")
	case held.Peek() && !down:
		held.Set(false)
		*slid = 0
		if *recording {
			*recording = false
			root.SetChanged()
			sound.Play(sound.Toggle)
			kit.Log("HoldToRecord", "recording", false)
		}
		cancelled.Set(false)
	}
	return root
}

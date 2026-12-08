package feedback

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ToasterOptions tune a Toaster.
type ToasterOptions struct {
	// Close names each close button; "Close" when empty.
	Close string
	// Placement is the window edge the stack hugs; nil is bottom right.
	Placement func() ToastPlacement
	// Inset clears a floating header the stack would sit under.
	Inset float32
}

// ToastPlacement is an edge the toast stack hugs.
type ToastPlacement uint8

// Placements pick one edge per axis; zero is bottom right.
const (
	ToastBottom ToastPlacement = 1 << iota
	ToastTop
	ToastLeft
	ToastRight
)

// toastTone reads a toast's Type as a tone.
func toastTone(kind string) Tone {
	switch kind {
	case "", "info":
		return ToneInfo
	case "success":
		return ToneSuccess
	case "warning":
		return ToneWarning
	case "error":
		return ToneDanger
	}
	panic("feedback: unknown toast type " + kind)
}

// Toaster styles window toasts; Type picks info, success, warning, error.
func Toaster(o ToasterOptions) ui.Element {
	c := ui.Current()
	if o.Close == "" {
		o.Close = "Close"
	}
	place := o.Placement
	if place == nil {
		place = func() ToastPlacement { return ToastBottom | ToastRight }
	}
	t := ui.Untrack(c.Theme)
	edge := t.Space(4)
	seen := make(map[uint64]bool)
	ui.ToastViewportBase(func(viewport ui.Element) {
		ui.DynamicOn(place, func(pl ToastPlacement) {
			// 视口绝对定位到选定的角落，尺寸只由卡片撑出来。平铺在图层里时，
			// 空栈也占着一条与内衬等高的横带，把下面那一排按钮的点击吃掉。
			at := []s.Attr{s.Position(s.Absolute), s.Gap(t.Space(2))}
			side := s.End
			if pl&ToastTop != 0 {
				at = append(at, s.Top(edge+o.Inset))
			} else {
				at = append(at, s.Bottom(edge+o.Inset))
			}
			if pl&ToastLeft != 0 {
				side = s.Start
				at = append(at, s.Left(edge))
			} else {
				at = append(at, s.Right(edge))
			}
			viewport.Style(append(at, s.Align(side))...)
		})
	}, func(parts ui.ToastParts) {
		tone := toastTone(parts.Type)
		if id := parts.Root.ID(); !seen[id] {
			seen[id] = true
			sound.Play(sound.Notify)
			kit.Log("Toaster", "shown")
		}
		parts.Root.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEscape && k.Mods == 0 {
				c.CloseToast(parts.ID)
				sound.Play(sound.Close)
				kit.Log("Toaster", "escaped")
				return true
			}
			return false
		})
		kit.Arrive(toastFace(parts.Root), s.Transform{Y: t.Space(4)}, 0).Style(toastMotion).Children(func() {
			toastBody(tone, parts.Title, parts.Description)
			ui.Column().Style(s.Gap(t.Space(2)), s.Align(s.End)).Children(func() {
				close := parts.CloseButton().Label(o.Close)
				kit.Click(close, sound.Close, func() {
					parts.Dismiss()
					kit.Log("Toaster", "closed")
				})
				if parts.Action != "" {
					a := ui.ButtonBase().Label(parts.Action).Style(
						s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Background(s.Palette.Surface),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					)
					kit.Press(a).Children(func() { ui.Text(parts.Action).Style(s.SingleLine(true)) })
					kit.Click(a, sound.Tap, func() {
						parts.Dismiss()
						if parts.OnAction != nil {
							parts.OnAction()
						}
						kit.Log("Toaster", "action")
					})
				}
			})
		})
	})
	return ui.Box()
}

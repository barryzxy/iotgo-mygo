package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SlideConfirmOptions tune a SlideConfirm.
type SlideConfirmOptions struct {
	// Width is the track width in DIPs.
	Width float32
}

// SlideConfirm confirms only when its thumb reaches the end.
func SlideConfirm(label string, o SlideConfirmOptions) ui.Element {
	c := ui.Current()
	if o.Width == 0 {
		o.Width = 256
	}
	t := c.Theme()
	thumbSize, inset := t.Space(8), t.Space(1)
	limit := o.Width - 2*inset - thumbSize
	if limit <= 0 {
		panic("button: SlideConfirm width is too small")
	}
	// TODO(mygo 1.0): .Width(o.Width) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Height(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(inset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Width(o.Width), s.Height(t.Space(10)), s.Padding(inset), s.Gap(t.Space(1)), s.Align(s.Center), s.Radius(999), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border), s.Overflow(s.Clip))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	offset := ui.Local(root, "offset", func() float32 { return 0 })
	target := ui.Local(root, "target", func() float32 { return 0 })
	dragging := ui.Local(root, "dragging", func() bool { return false })
	confirmed := ui.Local(root, "confirmed", func() bool { return false })
	root.Children(func() {
		thumb := ui.Column().Style(s.Width(thumbSize), s.Height(thumbSize)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.AccentText))
		thumb.Disabled(*confirmed)
		if !*confirmed {
			// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
			if dx, _, ok := thumb.Dragged(); ok {
				if !*dragging {
					*target = *offset
				}
				*dragging = true
				*target = max(0, min(limit, *target+dx))
				// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
				*offset = thumb.Jump("slide", *target)
			} else {
				animation := ui.Snappy
				// TODO(mygo 1.0): DragEnded() is gone: use .OnDragging(func(bool) { … })
				if vx, _, ok := thumb.DragEnded(); ok {
					*dragging = false
					*target = 0
					if *offset >= limit*0.8 {
						*target = limit
					}
					animation.Spring.Velocity = vx
				}
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				*offset = thumb.AnimateTo("slide", *target, animation)
			}
		} else {
			*offset = limit
		}
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		thumb.Style(s.Translate(*offset, 0))
		bg := s.Palette.Accent
		if *confirmed {
			bg = s.Palette.Success
		}
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		thumb.Style(s.Background(ui.AnimateColorTo(func() s.Color { return bg }, ui.Snappy).Get)).Children(func() {
			name := "chevron-right"
			if *confirmed {
				name = "check"
			}
			ui.Icon(icon.Must(name)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
		})
		ui.Text(label).Style(s.Grow(1), s.TextAlign(s.Center))
	})
	if !*confirmed && !*dragging && *target == limit && *offset >= limit-0.5 {
		*confirmed = true
		root.SetChanged()
		sound.Play(sound.Success)
		kit.Log("SlideConfirm", "confirmed")
	}
	return root
}

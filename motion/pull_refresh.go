package motion

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PullRefreshOptions tune a PullRefresh.
type PullRefreshOptions struct {
	// Pull, Release and Busy name each stage; English when empty.
	Pull, Release, Busy string
}

// PullRefresh sets refreshing when content is pulled past a threshold.
func PullRefresh(refreshing *bool, o PullRefreshOptions, content func()) ui.Element {
	c := ui.Current()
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
	t := c.Theme()
	reach, hold, give := t.Space(12), t.Space(10), t.Space(60)
	root := ui.Column().Style(s.Overflow(s.ClipY))
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pull := ui.Local(root, "pull", func() float32 { return 0 })
	return root.Children(func() {
		body := ui.Column().Style(s.Background(s.Palette.Background))
		var y float32
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if _, dy, held := body.Dragged(); held && !*refreshing {
			*pull = max(*pull+dy, 0)
			// TODO(mygo 1.0): animations keyed on an element are gone: Jump, Velocity and Settled are methods of the *ui.Animated made once (see docs/ui/migration.md#animation)
			y = body.Jump("y", ui.Rubberband(*pull, 0, 0, give))
		} else {
			if *pull > 0 && !*refreshing && ui.Rubberband(*pull, 0, 0, give) >= reach {
				*refreshing = true
				root.SetChanged()
				sound.Play(sound.Pop)
				kit.Log("PullRefresh", "refresh")
			}
			*pull = 0
			target := float32(0)
			if *refreshing {
				target = hold
			}
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			y = body.AnimateTo("y", target, ui.Snappy)
		}
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		body.Style(s.Translate(0, y)).Children(content)
		text, glyph, turn := o.Pull, "arrow-down", float32(0)
		switch {
		case *refreshing:
			text, glyph = o.Busy, "loader-circle"
		case y >= reach:
			text, turn = o.Release, 180
		}
		// TODO(mygo 1.0): .Height(max(y, 0)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.InsetStart(0), s.InsetEnd(0), s.Height(max(y, 0)), s.Overflow(s.ClipY), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(s.Palette.
			TextMuted)).Children(func() {
			i := ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if *refreshing {
				// TODO(mygo 1.0): an element's transform is attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate, s.Skew…, or s.Pose(s.Transform{…}), or ui.Transforms([]s.Transform{…}) in the order given); painting takes a ui.Matrix (p.Transform)
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				i.Transform(ui.Rotation(i.Loop("spin", 900*time.Millisecond, ui.Linear) * 360))
			} else {
				i.Transform(ui.Rotation(i.AnimateTo("turn", turn, ui.Snappy)))
			}
			// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(t.Rem(0.85)))
		})
	})
}

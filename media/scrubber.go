package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ScrubberOptions tune a Scrubber.
type ScrubberOptions struct {
	// Step is a key's move; zero gives 1 s.
	Step time.Duration
}

// Scrubber scrubs pos; a preview frame rides over the track.
func Scrubber(label string, frames []*ui.Bitmap, pos *time.Duration, total time.Duration, o ScrubberOptions) ui.Element {
	c := ui.Current()
	pictures("Scrubber", label, frames)
	if pos == nil || total <= 0 || *pos < 0 || *pos > total || o.Step < 0 {
		panic(fmt.Sprintf("media: Scrubber %q needs a total above 0, a pos within it and a step not negative", label))
	}
	if o.Step == 0 {
		o.Step = time.Second
	}
	t := c.Theme()
	v := pos.Seconds()
	pw, ph := t.Space(28), t.Space(16)
	kw, h, side := t.Space(3.5), t.Space(1), t.Space(5)
	rtl := c.Direction() == ui.RightToLeft
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(ph + t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		lane := ui.Box().Style(style.Width(style.Fill), style.Height(ph+t.Space(6)))
		// TODO(mygo 1.0): ui.SliderBase takes a signal in 1.0, not a pointer: keep v in a *ui.Signal and pass it
		// TODO(mygo 1.0): .Height(side) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(kw / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		s := ui.SliderBase(&v, 0, total.Seconds(), ui.SliderOptions{Step: o.Step.Seconds()}).Label(label).Style(style.Width(style.Fill), style.Height(side), style.Padding(0, kw/2, 0, kw/2))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		s.OnChange(func() {
			*pos = time.Duration(v * float64(time.Second))
			root.SetChanged()
		})
		b := s.LayoutBounds()
		kit.Settle(s, []float32{b.W}, func() []float32 { return []float32{s.LayoutBounds().W} })
		played := float32(v / total.Seconds())
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		_, _, held := s.Dragged()
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		x, _, over := s.PointerPosition()
		f, shown := played, held || s.Focused()
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if over && s.Hovered() && !held && b.W > kw {
			f, shown = max(0, min(1, (x-kw/2)/(b.W-kw))), true
			if rtl {
				f = 1 - f
			}
		}
		s.Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				y := (side - h) / 2
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.InsetEnd(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Border))
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .WidthPercent(100 * played) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Accent), style.Width(style.Percent(100*played)))
				dx := -kw / 2
				if rtl {
					dx = kw / 2
				}
				pose := style.Transform{}
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if held || s.Hovered() || s.Focused() {
					pose.Scale = 1.3
				}
				// TODO(mygo 1.0): .StartPercent(100 * played) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.StartPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Top((side - kw) / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
				ui.Box().Style(style.Position(style.Absolute), style.Radius(999), style.Background(style.Palette.Accent), style.InsetStart(style.Percent(100*played)), style.Top((side-kw)/2)).Style(style.Width(kw), style.Height(kw)).Style(style.Translate(dx, 0)).AnimatePose(pose, ui.Snappy)
			})
		})
		released(s, "Scrubber", v)
		mid := kw/2 + f*(b.W-kw)
		if rtl {
			mid = b.W - mid
		}
		left := max(0, min(b.W-pw, mid-pw/2))
		frame := frames[min(len(frames)-1, int(f*float32(len(frames))))]
		lane.Children(func() {
			// TODO(mygo 1.0): .Left(left) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Width(pw) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Opacity(lane.AnimateTo("seen", unit(shown), ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): a transform's origin is an attribute in 1.0 (s.Origin(x, y), fractions of the box, its center when not set)
			// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
			card := ui.Column().Style(style.Position(style.Absolute), style.Left(left), style.Top(0), style.Width(pw), style.Gap(t.Space(1)), style.Align(style.Center), style.Opacity(ui.AnimateTo(func() float32 { return unit(shown) }, ui.Snappy).Get)).Style(style.Origin(0.5, 1))
			card.AnimatePose(style.Transform{Scale: 1 - 0.06*(1-unit(shown))}, ui.Snappy).Children(func() {
				ui.Box().Style(style.Width(pw), style.Height(ph)).Style(style.Radius(t.Radius), style.Overflow(style.Clip), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Background(style.Palette.Surface)).Children(func() {
					ui.Image(frame).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill))
				})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Numeric(clock(time.Duration(float64(f)*float64(total)))).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(*pos)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(total)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
		})
	})
}

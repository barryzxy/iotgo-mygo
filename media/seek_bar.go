package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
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
	t := c.Theme()
	v := pos.Seconds()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(0.5)))
	return root.Children(func() {
		kw, h, side := t.Space(3.5), t.Space(1), t.Space(5)
		// TODO(mygo 1.0): ui.SliderBase takes a signal in 1.0, not a pointer: keep v in a *ui.Signal and pass it
		// TODO(mygo 1.0): .Height(side) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .PaddingX(kw / 2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingX(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		s := ui.SliderBase(&v, 0, total.Seconds(), ui.SliderOptions{Step: o.Step.Seconds()}).Label(label).Style(style.Width(style.Fill), style.Height(side), style.Padding(0, kw/2, 0, kw/2))
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		s.OnChange(func() {
			*pos = time.Duration(v * float64(time.Second))
			root.SetChanged()
		})
		// TODO(mygo 1.0): Dragged is gone: .OnPointer gets the moves of a press on the element (Kind ui.PointerMove, X and Y in its box) wherever the pointer goes; .Draggable(offset, ui.DraggableOptions{…}) moves it with a *ui.Signal[ui.Point]
		_, _, held := s.Dragged()
		played := float32(v / total.Seconds())
		s.Children(func() {
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
				y := (side - h) / 2
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.InsetEnd(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Border))
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(style.Palette.TextMuted.Alpha(0.35)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.TextMuted.Alpha(0.35)))
				// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				b.Style(style.Width(style.Percent(100 * b.AnimateTo("buffered", float32(buffered.Seconds()/total.Seconds()), ui.Snappy))))
				// TODO(mygo 1.0): .Top(y) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Height(h) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .WidthPercent(100 * played) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.WidthPercent(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(style.Position(style.Absolute), style.InsetStart(0), style.Top(y), style.Height(h), style.Radius(999), style.Background(style.Palette.Accent), style.Width(style.Percent(100*played)))
				dx := -kw / 2
				if c.Direction() == ui.RightToLeft {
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
		released(s, "SeekBar", v)
		ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(*pos)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(clock(total)).Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted))
		})
	})
}

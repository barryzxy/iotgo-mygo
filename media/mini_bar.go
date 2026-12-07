package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// MiniBarOptions tune a MiniBar.
type MiniBarOptions struct {
	Play string
}

// MiniBar is a compact player row with progress.
func MiniBar(track Track, playing *bool, pos time.Duration, o MiniBarOptions) ui.Element {
	c := ui.Current()
	tracked("MiniBar", track)
	if playing == nil || pos < 0 || pos > track.Length {
		panic(fmt.Sprintf("media: MiniBar %q needs state and a position within the track", track.Title))
	}
	def(&o.Play, "Play")
	t := c.Theme()
	root := ui.Column().Style(s.Width(s.Fill), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Label(track.Title)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: t.Space(3)}, 0).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2))).Children(func() {
			cover(track.Cover, t.Space(10))
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(track.Title).Style(s.SingleLine(true), s.FontWeight(s.Bold)).ContentTransition(ui.ContentTransition{})
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(track.Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
			})
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() {
				root.SetChanged()
			})
		})
		// TODO(mygo 1.0): .Height(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Box().Style(s.Height(t.Space(0.5)), s.Background(s.Palette.Accent))
		// TODO(mygo 1.0): .WidthPercent is an attribute now: put s.WidthPercent(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
		line.Style(s.Width(s.Percent(100 * line.AnimateTo("done", float32(pos.Seconds()/track.Length.Seconds()), ui.Snappy))))
	})
}

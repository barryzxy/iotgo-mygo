package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PodcastCardOptions tune a PodcastCard.
type PodcastCardOptions struct {
	// Minutes writes the length; "%d min" by default.
	Minutes, Play string
}

// PodcastCard shows an episode with its show, length and play.
func PodcastCard(episode Track, playing *bool, o PodcastCardOptions) ui.Element {
	c := ui.Current()
	tracked("PodcastCard", episode)
	if playing == nil {
		panic(fmt.Sprintf("media: PodcastCard %q needs state", episode.Title))
	}
	def(&o.Minutes, "%d min")
	def(&o.Play, "Play")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := kit.Lift(kit.Card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3))).Label(episode.Title))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		cover(episode.Cover, t.Space(18))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(episode.Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
			ui.Text(episode.Title).Style(s.FontWeight(s.Bold), s.MaxLines(2))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Minutes, int(episode.Length.Minutes()+0.5))).Style(s.FontSize(t.Rem(0.8)))
		})
		// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() {
			root.SetChanged()
		})
	})
}

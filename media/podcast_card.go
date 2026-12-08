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
	t := ui.Untrack(c.Theme)
	root := kit.Lift(kit.Card().Style(s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(3))).Label(episode.Title))
	return kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		cover(episode.Cover, t.Space(18))
		ui.Column().Style(s.Grow(1), s.Gap(t.Space(1))).Children(func() {
			kit.Muted(episode.Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold))
			ui.Text(episode.Title).Style(s.FontWeight(s.Bold), s.MaxLines(2))
			kit.Muted(fmt.Sprintf(o.Minutes, int(episode.Length.Minutes()+0.5))).Style(s.FontSize(t.Rem(0.8)))
		})
		button.PlayButton(playing, button.PlayButtonOptions{Label: o.Play}).Style(s.AlignSelf(s.Center)).OnChange(func() {
			root.SetChanged()
		})
	})
}

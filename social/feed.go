package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FeedOptions are the feed labels.
type FeedOptions struct{ New string }

// Feed lists posts and reveals new posts; cue Notify.
func Feed(posts []PostData, fresh *bool, o FeedOptions) ui.Element {
	c := ui.Current()
	if len(posts) == 0 || fresh == nil {
		panic("social: Feed needs posts and state")
	}
	ids := make([]string, len(posts))
	for i, post := range posts {
		validPost("Feed", post)
		ids[i] = post.ID
	}
	unique("Feed", ids)
	def(&o.New, "New posts")
	t := ui.Untrack(c.Theme)
	freshness := ptrBool(fresh)
	pillHovered := ui.NewSignal(false)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Role(ui.RoleGroup)
	root.Children(func() {
		// Show mounts the pill while new posts wait and takes it away when they are
		// revealed, so the row above the list grows and shrinks on the signal.
		ui.Column().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Show(freshness, func() {
				pill := kit.Press(ui.ButtonBase().Label(o.New).Style(s.Padding(t.Space(1.5), t.Space(3.5)), s.Radius(999), s.Shadow(s.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: s.Palette.
					Text.Alpha(0.16)}), s.TextColor(s.Palette.
					AccentText)))
				pill.OnHover(pillHovered.Set)
				pill.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(pillHovered.Get())) }, ui.Snappy).Get))
				// Arrive brings the pill down and times the trip; s.Exit only adds where
				// it goes as Show unmounts it, which is what the old Exit motion said.
				kit.Arrive(pill, s.Transform{Y: -t.Space(3)}, 0).Style(s.Exit(s.Translate(0, -t.Space(3)), s.Opacity(0))).Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
						glyph("arrow-up", 14)
						ui.Text(o.New).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				})
				pill.OnClick(func() {
					freshness.Set(false)
					sound.Play(sound.Notify)
					kit.Log("Feed", "revealed", "count", len(posts))
				})
			})
		}).Key("new")
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5))).Key("posts")
		list.Children(func() {
			for i, post := range posts {
				row := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Background)).Key(post.ID)
				kit.Stagger(list, row, i).Children(func() { postBody(post) })
			}
		})
	})
	return root
}

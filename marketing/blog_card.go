package marketing

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlogCardOptions word the card.
type BlogCardOptions struct{ PostWords }

// BlogCard is a post card with a cover; cue Tap.
func BlogCard(p Post, o BlogCardOptions) ui.Element {
	c := ui.Current()
	validPost("BlogCard", p)
	o.fill()
	t := c.Theme()
	root := kit.Press(ui.ButtonBase().Label(p.Title).Style(s.Direction(s.Vertical), s.Align(s.Stretch), s.Width(s.Fill), s.Radius(t.Radius*1.5), s.Overflow(s.Clip)))
	rootHot := kit.
		Hover(root)

	// The hover is read inside each binding: a value taken once here would
	// paint the frame the view was made on and never move again.
	hover := ui.AnimateTo(func() float32 { return unit(rootHot.Get()) }, ui.Snappy)
	root.Style(s.Background(s.Palette.Background)).Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, hover.Get()) }, ui.Snappy).Get)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.Palette.Text.Alpha(0.06)}))
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0).Children(func() {
		if p.Cover != nil {
			ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover)).Children(func() {
				ui.Image(p.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)).Style(s.ScaleX(func() float32 { return 1 + 0.05*hover.Get() }), s.ScaleY(func() float32 { return 1 + 0.05*hover.Get() }))
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(4))).Children(func() {
			if p.Tag != "" {
				ui.Text(p.Tag).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
			}
			ui.Text(p.Title).Style(s.FontSize(t.Rem(1)), s.FontWeight(s.Bold), s.Width(s.Fill))
			if p.Excerpt != "" {
				kit.Muted(p.Excerpt).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Wrap(true))
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(1), 0, 0, 0)).Children(func() {
				avatar(p.Author, p.Photo, 8)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.25))).Children(func() {
					ui.Text(p.Author).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
					meta(p, o.PostWords)
				})
			})
		})
	})
	root.OnClick(func() {
		sound.Play(sound.Tap)
		kit.Log("BlogCard", "opened")
	})
	return root
}

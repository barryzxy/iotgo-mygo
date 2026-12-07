package marketing

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BlogListOptions word the list; Empty shows with no posts.
type BlogListOptions struct {
	Title, Empty string
	PostWords
}

// BlogList lists posts by title; cue Tap.
func BlogList(posts []Post, opened *string, o BlogListOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Latest posts")
	def(&o.Empty, "No posts yet")
	o.fill()
	titles := make([]string, len(posts))
	for i, p := range posts {
		validPost("BlogList", p)
		titles[i] = p.Title
	}
	unique("BlogList", titles)
	if opened == nil || *opened != "" && !slices.Contains(titles, *opened) {
		panic(fmt.Sprintf("marketing: BlogList %q needs an opened post among its posts", o.Title))
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(1)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1), t.Space(2), t.Space(1))).Children(func() {
			glyph("newspaper", 16).Style(s.TextColor(s.Palette.TextMuted))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.95)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(len(posts)), s.Palette.TextMuted)
		})
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
		list.Children(func() {
			if len(posts) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6), 0)).Children(func() {
					// TODO(mygo 1.0): .TextColor(s.Palette.TextMuted.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					glyph("newspaper", 28).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.84)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.NoShrink(true))
				})
				return
			}
			for i, p := range posts {
				on := p.Title == *opened
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(strconv.Quote(p.Title))
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(p.Title).Checked(on).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				b.Background(b.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(b.Hovered())).Mix(t.Accent, 0.08*unit(on)), ui.Snappy))
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				nudge := b.AnimateTo("nudge", unit(b.Hovered()), ui.Snappy)
				kit.Stagger(list, b, i).Children(func() {
					thumb := ui.Box().Size(t.Space(16), t.Space(12)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
					thumb.Children(func() {
						if p.Cover != nil {
							ui.Image(p.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						} else {
							glyph("newspaper", 18).Style(s.TextColor(s.Palette.TextMuted))
						}
					})
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							if p.Tag != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								// TODO(mygo 1.0): .MaxWidth(t.Space(24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text(p.Tag).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
								dot()
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(p.Author).Style(s.FontSize(t.Rem(0.68)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.86)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .TextColor(t.Text.Mix(t.Accent, unit(on))) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.TextColor(t.Text.Mix(t.Accent, unit(on))), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						meta(p, o.PostWords)
					})
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					glyph("chevron-right", 16).Style(s.TextColor(s.Palette.TextMuted)).Translate(t.Space(0.75)*nudge, 0)
				})
				// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					sound.Play(sound.Tap)
					kit.Log("BlogList", "opened", "index", i)
					if !on {
						*opened = p.Title
						root.SetChanged()
					}
				})
			}
		})
	})
	return root
}

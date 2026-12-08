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
	root := card().Style(s.Gap(t.Space(1)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	// The opened title lives on the host's field: a signal mirrors it so the
	// click moves what was already drawn.
	sel := ptrString(opened)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1), t.Space(2), t.Space(1))).Children(func() {
			glyph("newspaper", 16).Style(s.TextColor(s.Palette.TextMuted))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(len(posts)), s.Palette.TextMuted)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)))
		list.Children(func() {
			if len(posts) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(6), 0)).Children(func() {
					glyph("newspaper", 28).Style(s.TextColor(s.Palette.TextMuted.Alpha(0.6)))
					kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.84)), s.NoShrink(true))
				})
				return
			}
			for i, p := range posts {
				on := func() bool { return sel.Get() == p.Title }
				b := kit.Press(ui.ButtonBase().Label(p.Title).Checked(on).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))).Key(strconv.Quote(p.Title))
				bHot := kit.
					Hover(b)

				b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent, 0.08*unit(on()))
				}, ui.Snappy).Get))
				nudge := ui.AnimateTo(func() float32 { return unit(bHot.Get()) }, ui.Snappy)
				kit.Stagger(list, b, i).Children(func() {
					thumb := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
					thumb.Children(func() {
						if p.Cover != nil {
							ui.Image(p.Cover).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
						} else {
							glyph("newspaper", 18).Style(s.TextColor(s.Palette.TextMuted))
						}
					})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							if p.Tag != "" {
								ui.Text(p.Tag).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent), s.NoShrink(true), s.MaxWidth(t.Space(24)), s.SingleLine(true))
								dot()
							}
							kit.Muted(p.Author).Style(s.FontSize(t.Rem(0.68)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						})
						ui.Text(p.Title).Style(s.FontSize(t.Rem(0.86)), s.FontWeight(s.Bold), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						meta(p, o.PostWords)
					})
					glyph("chevron-right", 16).Style(s.TextColor(s.Palette.TextMuted)).Style(ui.LivePose(func() s.Transform { return s.Transform{X: t.Space(0.75) * nudge.Get()} }))
				})
				b.OnClick(func() {
					sound.Play(sound.Tap)
					kit.Log("BlogList", "opened", "index", i)
					if !on() {
						sel.Set(p.Title)
					}
				})
			}
		})
	})
	return root
}

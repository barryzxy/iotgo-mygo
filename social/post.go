package social

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PostOptions word the actions; Likes, Comments, Shares format grouped counts.
type PostOptions struct {
	Like, Comment, Share, Save string
	Likes, Comments, Shares    string
}

// Post shows author, text, media, and actions.
func Post(post PostData, state *PostState, o PostOptions) ui.Element {
	c := ui.Current()
	validPost("Post", post)
	if state == nil {
		panic(fmt.Sprintf("social: Post %q needs state", post.ID))
	}
	def(&o.Likes, "%s")
	def(&o.Comments, "%s")
	def(&o.Shares, "%s")
	t := c.Theme()
	// The counts and the heart follow the same signals the action row writes, and
	// the locale is read now because a binding runs where ui.Current panics.
	liked, saved := ptrBool(&state.Liked), ptrBool(&state.Saved)
	picked := ptrString(&state.Action)
	locale := localeNow()
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3), t.Space(3), t.Space(1.5), t.Space(3))).Children(func() {
			postBody(post)
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				counts := []struct {
					mark, format string
					n            func() uint64
				}{
					{"heart", o.Likes, func() uint64 { return uint64(post.Likes) + uint64(unit(liked.Get())) }},
					{"message-circle", o.Comments, func() uint64 { return uint64(post.Comments) }},
					{"repeat-2", o.Shares, func() uint64 { return uint64(post.Shares) }},
				}
				for i, count := range counts {
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						mark := glyph(count.mark, 14)
						if i == 0 {
							// TextColor is an attribute now, and the like's ink is animated, so
							// the row is styled with the value the heart's signal carries.
							mark.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Danger, unit(liked.Get())) }, ui.Snappy).Get))
						}
						kit.Numeric(func() string { return fmt.Sprintf(count.format, grouped(locale, count.n())) }).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
					}).Key(i)
				}
			}).Key("counts")
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		actions := PostActionsOptions{Like: o.Like, Comment: o.Comment, Share: o.Share, Save: o.Save}
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(1.5))).Children(func() {
			// The row gets the mirrors this card made, so liking here moves the count
			// above; no rebuild is asked for because the signals drive both.
			postActions(liked, saved, picked, actions)
		}).Key("actions")
	})
	return root
}

// postBody is a post's byline, text and media.
func postBody(post PostData) {
	c := ui.Current()
	t := c.Theme()
	byline(post.Author, post.Time, t.Space(10))
	// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(post.Text).Style(s.FontSize(t.Rem(0.9)), s.Width(s.Fill))
	if post.Media != nil {
		media := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover)).Key("media")
		kit.Arrive(media, s.Transform{Scale: 0.98}, 80*time.Millisecond).Children(func() {
			ui.Image(func() ui.ImageSource { return post.Media }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}
}

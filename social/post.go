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
	root := card()
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(3), t.Space(3), t.Space(1.5), t.Space(3))).Children(func() {
			postBody(post)
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("counts")
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(3)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
				counts := []struct {
					mark, format string
					n            uint64
				}{{"heart", o.Likes, uint64(post.Likes) + uint64(unit(state.Liked))}, {"message-circle", o.Comments, uint64(post.Comments)}, {"repeat-2", o.Shares, uint64(post.Shares)}}
				// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				for i, count := range counts {
					c.Key(i)
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
						mark := glyph(count.mark, 14)
						if i == 0 {
							// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
							// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
							mark.TextColor(mark.AnimateColor("liked", t.TextMuted.Mix(t.Danger, unit(state.Liked)), ui.Snappy))
						}
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf(count.format, number(count.n))).Style(s.FontSize(t.Rem(0.78)), s.NoShrink(true))
					})
				}
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
		actions := PostActionsOptions{Like: o.Like, Comment: o.Comment, Share: o.Share, Save: o.Save}
		c.Key("actions")
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), t.Space(1.5))).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			if PostActions(state, actions).Changed() {
				root.SetChanged()
			}
		})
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
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("media")
		media := ui.Box().Style(s.Width(s.Fill), s.AspectRatio(16.0/9), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.SurfaceHover))
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(media, s.Transform{Scale: 0.98}, 80*time.Millisecond).Children(func() {
			ui.Image(post.Media).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}
}

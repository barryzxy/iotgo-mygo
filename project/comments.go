package project

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Comment is one issue comment; When is optional.
type Comment struct {
	Author, Text, When string
}

// CommentsOptions are the comment labels; Author signs new comments.
type CommentsOptions struct{ Title, Placeholder, Send, Author, Empty string }

// Comments shows a thread with composer; cue Send.
func Comments(comments *[]Comment, draft *string, o CommentsOptions) (root, send ui.Element) {
	c := ui.Current()
	if comments == nil || draft == nil {
		panic("project: Comments needs comments and draft")
	}
	for i, comment := range *comments {
		if comment.Author == "" || comment.Text == "" {
			panic(fmt.Sprintf("project: Comments has an invalid comment %d", i))
		}
	}
	def(&o.Title, "Comments")
	def(&o.Placeholder, "Write a comment")
	def(&o.Send, "Send")
	def(&o.Author, "You")
	def(&o.Empty, "No comments yet")
	t := c.Theme()
	root = card()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	pending := ui.Local(root, "pending", func() string { return "" })
	root.Children(func() {
		kit.CardHead("messages-square", o.Title, func() { kit.Chip(fmt.Sprint(len(*comments)), s.Palette.TextMuted) })
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		thread := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		thread.Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(*comments) == 0 {
				// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("message-square-dashed", 16)
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)))
				})
			}
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i, comment := range *comments {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start))
				kit.Stagger(thread, row, i).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.65)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					display.Avatar(comment.Author, nil).Size(t.Space(8), t.Space(8)).Style(s.FontSize(t.Rem(0.65)))
					// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(comment.Author).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							if comment.When != "" {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(comment.When).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							}
						})
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Background(s.Palette.SurfaceHover.Alpha(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(comment.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
							SurfaceHover.Alpha(0.6)))
					})
				})
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			display.Avatar(o.Author, nil).Size(t.Space(7), t.Space(7)).Style(s.FontSize(t.Rem(0.6)))
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			field := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			field.Children(func() {
				in := ui.TextInputBase(draft).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					*pending = strings.TrimSpace(k.Text())
					k.SetText("")
					return true
				})
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				field.BorderColor(field.AnimateColor("line", t.Border.Mix(t.Accent, unit(in.Focused())), ui.Snappy))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					root.SetChanged()
				}
			})
			empty := strings.TrimSpace(*draft) == ""
			send = kit.Press(ui.ButtonBase().Label(o.Send).Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
				AccentText)).Disabled(empty))
			send.Background(send.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(send.Hovered())), ui.Snappy))
			send.Children(func() { glyph("send", 14) })
		})
	})
	if *pending != "" || send.Clicked() {
		text := *pending
		if text == "" {
			text = strings.TrimSpace(*draft)
		}
		if text != "" {
			*comments = append(*comments, Comment{Author: o.Author, Text: text})
			*draft = ""
			send.SetChanged()
			root.SetChanged()
			sound.Play(sound.Send)
			kit.Log("Comments", "sent", "runes", utf8.RuneCountInString(text))
		}
		*pending = ""
	}
	return root, send
}

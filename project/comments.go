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
	pending := ui.NewSignal[string]("")
	root.Children(func() {
		kit.CardHead("messages-square", o.Title, func() { kit.Chip(fmt.Sprint(len(*comments)), s.Palette.TextMuted) })
		thread := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		thread.Children(func() {
			if len(*comments) == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("message-square-dashed", 16)
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)))
				})
			}
			for i, comment := range *comments {
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Key(i)
				kit.Stagger(thread, row, i).Children(func() {
					display.Avatar(comment.Author, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.65)))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(comment.Author).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							if comment.When != "" {
								kit.Muted(comment.When).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							}
						})
						ui.Text(comment.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
							SurfaceHover.Alpha(0.6)))
					})
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			display.Avatar(o.Author, nil).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.FontSize(t.Rem(0.6)))
			field := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			field.Children(func() {
				in := ui.TextInputBase(draft).Placeholder(o.Placeholder).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					pending.Set(strings.TrimSpace(k.Text()))
					k.SetText("")
					return true
				})
				field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
				in.OnChange(func() {
					root.SetChanged()
				})
			})
			empty := strings.TrimSpace(*draft) == ""
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
				AccentText)).Disabled(empty))
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(send.Hovered())) }, ui.Snappy).Get))
			send.Children(func() { glyph("send", 14) })
		})
	})
	if pending.Peek() != "" || send.Clicked() {
		text := pending.Peek()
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
		pending.Set("")
	}
	return root, send
}

package social

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Comment is one nested discussion comment.
type Comment struct {
	ID, Text, Time string
	Author         User
	Replies        []Comment
}

// CommentThreadOptions are the reply labels.
type CommentThreadOptions struct{ Placeholder, Reply string }

// CommentThread shows nested comments and sends replies; cue Send.
func CommentThread(comments []Comment, draft *string, o CommentThreadOptions) (root, send ui.Element) {
	c := ui.Current()
	if len(comments) == 0 || draft == nil {
		panic("social: CommentThread needs comments and draft")
	}
	unique("CommentThread", commentIDs(comments, nil))
	def(&o.Placeholder, "Write a reply")
	def(&o.Reply, "Reply")
	t := ui.Untrack(c.Theme)
	// Signals belong to the component, not to the pass that lays the field out, so
	// both are made here: the draft mirrored into the caller's string, and the hover.
	text := ptrString(draft)
	sendHovered := ui.NewSignal(false)
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		list.Children(func() {
			for i, comment := range comments {
				commentView(list, comment, i)
			}
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Background))
			field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(field.FocusWithin())) }, ui.Snappy).Get))
			field.Children(func() {
				// The area binds a signal; ptrString mirrors it into the caller's draft,
				// so typing moves the send button without a rebuild.
				ui.TextAreaBase(text).Placeholder(o.Placeholder).Lines(1, 5).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.85)))
				send = kit.Press(ui.ButtonBase().Label(o.Reply).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Radius(999), s.TextColor(s.Palette.AccentText)).
					Disabled(func() bool { return strings.TrimSpace(text.Get()) == "" }))
				send.OnHover(sendHovered.Set)
				send.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Accent.Mix(t.AccentHover, unit(sendHovered.Get())) }, ui.Snappy).Get))
				send.Children(func() { glyph("send", 16) })
			})
		})
	})
	send.OnClick(func() {
		sound.Play(sound.Send)
		kit.Log("CommentThread", "replied", "runes", utf8.RuneCountInString(*draft))
	})
	return root, send
}

func commentView(list ui.Element, comment Comment, i int) {
	c := ui.Current()
	validUser("CommentThread", comment.Author)
	if comment.ID == "" || comment.Text == "" {
		panic(fmt.Sprintf("social: CommentThread comment %q needs id and text", comment.ID))
	}
	t := ui.Untrack(c.Theme)
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Key(comment.ID)
	kit.Stagger(list, row, i).Children(func() {
		avatar(comment.Author, t.Space(8)).Style(s.AlignSelf(s.Start))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			ui.Column().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Surface)).Children(func() {
				ui.Text(comment.Author.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				ui.Text(comment.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
			})
			if comment.Time != "" {
				kit.Muted(comment.Time).Style(s.FontSize(t.Rem(0.7)), s.Padding(0, t.Space(3)))
			}
			if len(comment.Replies) == 0 {
				return
			}
			replies := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Padding(t.Space(1), 0, 0, t.Space(3)), s.BorderColor(s.Palette.
				Border), s.BorderWidth(0, 0, 0, 1))
			replies.Children(func() {
				for j, reply := range comment.Replies {
					commentView(replies, reply, j)
				}
			})
		})
	})
}

// commentIDs collects every comment and reply id.
func commentIDs(comments []Comment, ids []string) []string {
	for _, comment := range comments {
		ids = commentIDs(comment.Replies, append(ids, comment.ID))
	}
	return ids
}

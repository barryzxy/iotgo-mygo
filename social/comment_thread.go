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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleGroup)
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)))
		list.Children(func() {
			for i, comment := range comments {
				commentView(list, comment, i)
			}
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			field := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(2), t.Space(2), t.Space(2), t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.
				Background))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			field.Border(1, field.AnimateColor("ring", t.Border.Mix(t.Accent, unit(field.FocusWithin())), ui.Snappy))
			field.Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				in := ui.TextAreaBase(draft).Placeholder(o.Placeholder).Lines(1, 5).Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0), s.FontSize(t.Rem(0.85)))
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if in.Changed() {
					root.SetChanged()
				}
				send = kit.Press(ui.ButtonBase().Label(o.Reply).Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Radius(999), s.TextColor(s.Palette.AccentText)).
					Disabled(strings.TrimSpace(*draft) == ""))
				send.Background(send.AnimateColor("bg", t.Accent.Mix(t.AccentHover, unit(send.Hovered())), ui.Snappy))
				send.Children(func() { glyph("send", 16) })
			})
		})
	})
	if send.Clicked() {
		send.SetChanged()
		root.SetChanged()
		sound.Play(sound.Send)
		kit.Log("CommentThread", "replied", "runes", utf8.RuneCountInString(*draft))
	}
	return root, send
}

func commentView(list ui.Element, comment Comment, i int) {
	c := ui.Current()
	validUser("CommentThread", comment.Author)
	if comment.ID == "" || comment.Text == "" {
		panic(fmt.Sprintf("social: CommentThread comment %q needs id and text", comment.ID))
	}
	t := c.Theme()
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(comment.ID)
	// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start))
	kit.Stagger(list, row, i).Children(func() {
		avatar(comment.Author, t.Space(8)).Style(s.AlignSelf(s.Start))
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Gap(t.Space(0.5)), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius*1.5), s.Background(s.Palette.Surface)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(comment.Author.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(comment.Text).Style(s.FontSize(t.Rem(0.85)), s.Width(s.Fill))
			})
			if comment.Time != "" {
				// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(comment.Time).Style(s.FontSize(t.Rem(0.7)), s.Padding(0, t.Space(3)))
			}
			if len(comment.Replies) == 0 {
				return
			}
			// TODO(mygo 1.0): .Gap(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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

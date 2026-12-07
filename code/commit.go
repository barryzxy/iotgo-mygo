package code

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CommitOptions are the copy knobs of Commit.
type CommitOptions struct {
	Copy string
	// Committed words the meta line, "%s" taking author then age.
	Committed string
	FormatAge func(age time.Duration) string
}

// Commit is an author, message, age and hash; cue Pop.
func Commit(hash, message, author string, at time.Time, o CommitOptions) (root, copy ui.Element) {
	c := ui.Current()
	if hash == "" || message == "" || author == "" || at.IsZero() {
		panic(fmt.Sprintf("code: Commit %q needs a hash, message, author and time", hash))
	}
	def(&o.Copy, "Copy hash")
	def(&o.Committed, "%s committed %s")
	if o.FormatAge == nil {
		o.FormatAge = age
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = kit.Card().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2.5), t.Space(2), t.Space(2.5), t.Space(3))).Role(ui.RoleGroup).Label(message)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(1)}, 0)
	root.Style(s.Direction(s.Horizontal)).Style(s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		display.Avatar(author, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.75)), s.NoShrink(true))
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.9)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(message).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.9)), s.Width(s.Fill), s.SingleLine(true))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted(fmt.Sprintf(o.Committed, author, o.FormatAge(c.Now().Sub(at)))).Style(s.FontSize(t.Rem(0.75)), s.SingleLine(true))
		})
		// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(t.Radius), s.Background(s.Palette.
			Accent.Alpha(0.1)), s.TextColor(s.Palette.
			Accent), s.NoShrink(true)).Children(func() {
			ui.Icon(iconCommit).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx))
			// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(short(hash)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.NoShrink(true))
		})
		copy = copyButton(o.Copy, hash)
	})
	return root, copy
}

// short is the seven-rune hash prefix.
func short(hash string) string {
	r := []rune(hash)
	if len(r) > 7 {
		return string(r[:7])
	}
	return hash
}

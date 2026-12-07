package code

import (
	"crypto/sha256"
	"fmt"

	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// HashToolOptions name the field and the copy button.
type HashToolOptions struct {
	Text, Copy string
}

// HashTool shows the SHA-256 of text in blocks; digests cross-fade.
func HashTool(label string, text *string, o HashToolOptions) (root, copy ui.Element) {
	c := ui.Current()
	if label == "" || text == nil {
		panic(fmt.Sprintf("code: HashTool %q needs a label and a bound text", label))
	}
	def(&o.Text, "Text to hash")
	def(&o.Copy, "Copy")
	t := c.Theme()
	var digest string
	root = kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("fingerprint", label, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			typography.Bytes(int64(len(*text))).Style(s.FontSize(t.Rem(0.75)), s.TextColor(s.Palette.TextMuted))
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if ui.TextArea(text).Placeholder(o.Text).Lines(2, 5).Label(o.Text).Style(s.Font("monospace"), s.Width(s.Fill)).Changed() {
				edited(root, "HashTool")
			}
			digest = fmt.Sprintf("%x", sha256.Sum256([]byte(*text)))
			// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(1), t.Space(2), t.Space(3)), s.Background(s.Palette.
				Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border), s.Radius(t.Radius)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					// Keyed by digest: old fades out, new fades in.
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(digest)
					// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
					// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
					ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).Label(digest).
						Transition(ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}).Children(func() {
						for i := 0; i < len(digest); i += 8 {
							c.Key(i)
							ink := s.Palette.Text
							if i/8%2 == 1 {
								ink = s.Palette.TextMuted
							}
							// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(digest[i:i+8]).Style(s.Font("monospace"), s.FontSize(t.Rem(0.8)), s.TextColor(ink), s.NoShrink(true))
						}
					})
				})
				copy = button.CopyButton(o.Copy, digest)
			})
		})
	})
	if copy.Clicked() {
		kit.Log("HashTool", "copied")
	}
	return root, copy
}

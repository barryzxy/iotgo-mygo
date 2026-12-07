package typography

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Overline is an uppercase spaced label with cross-fading changes.
func Overline(text string) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .LetterSpacing(t.Rem(0.08)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.LetterSpacing(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Text(strings.ToUpper(text)).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.75)), s.LetterSpacing(t.Rem(0.08))).ContentTransition(ui.ContentTransition{})
}

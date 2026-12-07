package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Caption is text shown from From until To.
type Caption struct {
	From, To time.Duration
	Text     string
}

// CaptionsOptions tune a Captions.
type CaptionsOptions struct{}

// Captions shows the caption at pos, fading between lines.
func Captions(label string, lines []Caption, pos time.Duration, o CaptionsOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(lines) == 0 || pos < 0 {
		panic(fmt.Sprintf("media: Captions %q needs a label, lines and a pos not negative", label))
	}
	var end time.Duration
	for _, l := range lines {
		if l.Text == "" || l.From < end || l.To <= l.From {
			panic(fmt.Sprintf("media: Captions %q lines need text and must run in order without overlap", label))
		}
		end = l.To
	}
	t := c.Theme()
	at := -1
	for i, l := range lines {
		if pos >= l.From && pos < l.To {
			at = i
		}
	}
	ink := s.Palette.Background
	if t.Dark {
		ink = s.Palette.Text
	}
	// TODO(mygo 1.0): .MinHeight(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MinHeight(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill), s.MinHeight(t.Space(10))).Label(label)
	return root.Children(func() {
		if at < 0 {
			return
		}
		row := ui.Row().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Justify(s.Center), s.AlignSelf(s.End)).
			Transition(ui.ElementTransition{Duration: 200 * time.Millisecond, Exit: &ui.Motion{}}).Key(at)
		// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
		kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0).Children(func() {
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(lines[at].Text).Style(s.TextAlign(s.Center), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(t.Radius), s.Background(kit.Shade(0.72)), s.TextColor(ink))
		})
	})
}

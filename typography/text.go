package typography

import (
	"cmp"

	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TextOptions configures Text: one type role plus a few overrides.
type TextOptions struct {
	// Role picks the type scale; the zero value is body text.
	Role theme.Role
	// Size overrides the role's size in DIP.
	Size float32
	// Weight overrides the role's weight.
	Weight int
	// Color overrides the inherited text color; alpha zero means inherit.
	Color s.Color
	// Lines caps the text: one line truncates, more lines clamp.
	Lines int
	// Align justifies the text on its main axis.
	Align s.Alignment
	// Mono switches to the monospace stack.
	Mono bool
	// Tooltip names cut-off text; empty falls back to the text itself.
	Tooltip string
	// Transition fades the words as they turn over. Off by default, because a
	// change costs the paint frames the fade runs on: a table of readings that
	// refresh on their own would never sit still. Ask for it where a word
	// turning over is itself the news (a counter, a status, a clock).
	Transition bool
}

// Text draws text in a type role, scaled by the theme.
func Text(text string, o TextOptions) ui.Element {
	st := theme.Style(o.Role)
	st.Size = cmp.Or(o.Size, st.Size)
	if o.Weight != 0 {
		st.Weight = o.Weight
	}
	if o.Mono {
		st.Font = theme.MonoFont()
	}
	el := st.Apply(ui.Text(text))
	if o.Color.A != 0 {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		el = el.Style(s.TextColor(o.Color))
	}
	switch {
	case o.Lines == 1:
		// TODO(mygo 1.0): .SingleLine is an attribute now: put s.SingleLine(…) in the element's Style, given a signal or a function of the state
		el = el.Style(s.SingleLine(true))
	case o.Lines > 1:
		// TODO(mygo 1.0): .MaxLines is an attribute now: put s.MaxLines(…) in the element's Style, given a signal or a function of the state
		el = el.Style(s.MaxLines(o.Lines))
	}
	if o.Lines > 0 && o.Tooltip != "" {
		el = el.Tooltip(o.Tooltip)
	}
	if o.Align != s.Start {
		// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
		el = el.Style(s.TextAlign(o.Align))
	}
	if o.Transition {
		el = el.ContentTransition(ui.ContentTransition{})
	}
	return el
}

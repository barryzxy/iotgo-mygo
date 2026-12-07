package motion

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NumberTickerOptions tune a NumberTicker.
type NumberTickerOptions struct {
	// From is where the first count starts.
	From float64
	// Format writes the number; "%.0f" when empty.
	Format string
	// Group inserts a comma every three integer digits, after Format.
	Group bool
}

var count = []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}}

// NumberTicker counts to value with easing, from where it shows.
func NumberTicker(value float64, o NumberTickerOptions) ui.Element {
	finite("NumberTicker", value)
	finite("NumberTicker", o.From)
	if o.Format == "" {
		o.Format = "%.0f"
	}
	root := ui.Box()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	from := ui.Local(root, "from", func() float64 { return o.From })
	to := ui.Local(root, "to", func() float64 { return value })
	shown := ui.Local(root, "shown", func() float64 { return o.From })
	if value != *to {
		*from, *to = *shown, value
	}
	return root.Children(func() {
		w := ui.Box().Key(*to)
		*shown = *to
		if *from != *to {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			if k := w.Keyframes("crychic.count", count); k < 1 {
				*shown = *from + (*to-*from)*float64(k)
			}
		}
		w.Children(func() {
			ui.Text(renderNumber(o.Format, *shown, o.Group)).Style(style.FontFeatures("tnum")).
				Label(renderNumber(o.Format, *to, o.Group))
		})
	})
}

// renderNumber formats a value and, when grouped, threads thousands separators
// into the integer part without disturbing any fraction Format already applied.
func renderNumber(format string, v float64, group bool) string {
	s := fmt.Sprintf(format, v)
	if !group {
		return s
	}
	sign := ""
	if strings.HasPrefix(s, "-") {
		sign, s = "-", s[1:]
	}
	whole, frac := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		whole, frac = s[:i], s[i:]
	}
	var b strings.Builder
	for i, ch := range []byte(whole) {
		if i > 0 && (len(whole)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteByte(ch)
	}
	return sign + b.String() + frac
}

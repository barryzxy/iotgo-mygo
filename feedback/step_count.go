package feedback

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StepCountOptions tune a StepCount.
type StepCountOptions struct {
	// Format writes step and total; "Step %d of %d".
	Format string
}

// StepCount is "Step 2 of 5" over a filling bar.
func StepCount(step, total int, o StepCountOptions) ui.Element {
	c := ui.Current()
	if total < 1 || step < 0 || step > total {
		panic("feedback: StepCount needs 0 <= step <= total, total >= 1")
	}
	if o.Format == "" {
		o.Format = "Step %d of %d"
	}
	text := fmt.Sprintf(o.Format, step, total)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(text).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
		Progress(text, float64(step)/float64(total))
	})
}

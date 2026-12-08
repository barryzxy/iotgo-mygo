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
func StepCount(step func() int, total int, o StepCountOptions) ui.Element {
	c := ui.Current()
	s0 := step()
	if total < 1 || s0 < 0 || s0 > total {
		panic("feedback: StepCount needs 0 <= step <= total, total >= 1")
	}
	if o.Format == "" {
		o.Format = "Step %d of %d"
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)))
	return root.Children(func() {
		kit.Numeric(func() string { return fmt.Sprintf(o.Format, step(), total) }).Style(s.TextColor(s.Palette.TextMuted), s.FontSize(t.Rem(0.85)))
		Progress("Step", func() float64 { return float64(step()) / float64(total) })
	})
}

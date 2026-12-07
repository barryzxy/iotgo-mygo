package agent

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/fx"
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThinkingOptions tune a Thinking label.
type ThinkingOptions struct {
	Label  string
	Format string
}

// Thinking is a shimmering label with the elapsed time.
func Thinking(since time.Time, o ThinkingOptions) ui.Element {
	c := ui.Current()
	if since.IsZero() {
		panic("agent: Thinking needs a start time")
	}
	def(&o.Label, "Thinking")
	def(&o.Format, "%ds")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(style.AlignSelf(style.Start), style.Gap(t.Space(2)), style.Align(style.Center), style.Padding(t.Space(1.5), t.Space(3)), style.Radius(999), style.Background(style.Palette.
		Surface)).Role(ui.RoleStatus).Label(o.Label)
	took := max(0, c.Now().Sub(since))
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(time.Second - took%time.Second)
	return root.Children(func() {
		brain := ui.Icon(icon.Must("brain")).Style(style.Width(theme.IconSizePx), style.Height(theme.IconSizePx)).Style(style.TextColor(style.Palette.Accent))
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
		ph := float64(brain.Loop("pulse", 1400*time.Millisecond, ui.Linear))
		s := float32(1 + 0.08*math.Sin(2*math.Pi*ph))
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		brain.Style(style.ScaleX(s), style.ScaleY(s))
		fx.ShinyText(o.Label)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Numeric(fmt.Sprintf(o.Format, int64(took/time.Second))).Style(style.FontSize(t.Rem(0.8)), style.TextColor(style.Palette.TextMuted))
	})
}

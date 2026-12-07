package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LabelOptions tune a Label.
type LabelOptions struct {
	// Required shows a danger mark.
	Required bool
}

// Label is medium text with an optional required mark.
func Label(text string, o LabelOptions) ui.Element {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	return ui.Row().Style(s.Gap(t.Space(1)), s.FontWeight(500)).Children(func() {
		ui.Text(text).ContentTransition(ui.ContentTransition{})
		if o.Required {
			mark := ui.Text("*").Style(s.TextColor(s.Palette.Danger))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(mark, s.Transform{Scale: 0.5}, 0)
		}
	})
}

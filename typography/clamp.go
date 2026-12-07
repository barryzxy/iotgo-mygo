package typography

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClampOptions tune a Clamp.
type ClampOptions struct {
	// More and Less label the toggle.
	More, Less string
}

// Clamp limits text lines and springs when toggled.
func Clamp(text string, lines int, open *bool, o ClampOptions) ui.Element {
	c := ui.Current()
	if lines <= 0 || open == nil {
		panic("typography: Clamp needs lines and open")
	}
	if o.More == "" {
		o.More = "More"
	}
	if o.Less == "" {
		o.Less = "Less"
	}
	t := c.Theme()
	spring := ui.Snappy
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), ui.Animate(&ui.Transition{Animation: spring, Size: true}))
	return root.Children(func() {
		body := ui.Text(text).Style(s.Width(s.Fill))
		if !*open {
			// TODO(mygo 1.0): .MaxLines is an attribute now: put s.MaxLines(…) in the element's Style, given a signal or a function of the state
			body.Style(s.MaxLines(lines))
		}
		label := o.More
		if *open {
			label = o.Less
		}
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		button := ui.ButtonBase().Style(s.AlignSelf(s.Start), s.Padding(t.Space(1), 0), s.TextColor(s.Palette.Accent))
		kit.Press(button).Children(func() { ui.Text(label).ContentTransition(ui.ContentTransition{}) })
		kit.Click(button, sound.Toggle, func() {
			*open = !*open
			root.SetChanged()
			kit.Log("Clamp", "toggled", "open", *open)
		})
	})
}

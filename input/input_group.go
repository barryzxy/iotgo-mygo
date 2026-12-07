package input

import (
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// InputGroup joins inputs and one action with shared borders.
func InputGroup(labels []string, values []*string, actionLabel string) (root, action ui.Element) {
	c := ui.Current()
	if len(labels) == 0 || len(labels) != len(values) || actionLabel == "" {
		panic("input: InputGroup needs one value per label and an action")
	}
	for _, value := range values {
		if value == nil {
			panic("input: InputGroup needs every value")
		}
	}
	t := c.Theme()
	root = ui.Row().Style(s.Width(s.Fill))
	root.Children(func() {
		for i := range labels {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			field := ui.TextInputBase(values[i]).Placeholder(labels[i]).Style(s.Grow(1), s.Basis(0), s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Background))
			if i == 0 {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				field.BorderWidth(1, 0, 1, 1).BorderColor(s.Palette.Border).Radius(t.Radius, 0, 0, t.Radius)
			} else {
				// TODO(mygo 1.0): .Radius is an attribute now: put s.Radius(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
				field.BorderWidth(1, 0, 1, 0).BorderColor(s.Palette.Border).Radius(0)
			}
			changed(root, field)
		}
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		action = ui.ButtonBase().Label(actionLabel).Style(s.Padding(t.Space(2), t.Space(3)), s.Background(s.Palette.Accent), s.TextColor(s.Palette.AccentText), s.BorderColor(s.Palette.
			Accent), s.BorderWidth(1, 1, 1, 0), s.Radius(0, t.Radius, t.Radius, 0))
		action.Children(func() { ui.Text(actionLabel).Style(s.SingleLine(true)) })
		if action.Clicked() {
			sound.Play(sound.Tap)
		}
	})
	return root, action
}

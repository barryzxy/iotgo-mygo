package choice

import (
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CheckboxGroupOptions tune a CheckboxGroup.
type CheckboxGroupOptions struct {
	// AllLabel names the parent check; "Select all" when empty.
	AllLabel string
}

// CheckboxGroup is checks under a parent that goes mixed.
func CheckboxGroup(labels []string, selected *[]string, o CheckboxGroupOptions) ui.Element {
	c := ui.Current()
	distinct("CheckboxGroup", labels)
	subset("CheckboxGroup", labels, selected)
	if o.AllLabel == "" {
		o.AllLabel = "Select all"
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		n := len(*selected)
		all := n == len(labels)
		// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
		c.Key("all")
		// TODO(mygo 1.0): ui.CheckboxBase takes a signal in 1.0, not a pointer: keep all in a *ui.Signal and pass it
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		parent := ui.CheckboxBase(&all).Label(o.AllLabel).Style(s.Gap(t.Space(2)))
		if n > 0 && !all {
			// TODO(mygo 1.0): Mixed is .AccessMixed(v); a check box of three states is ui.CheckboxState(sig, label) with ui.CheckMixed
			parent.Mixed()
		}
		parent.Children(func() {
			box(parent, n == len(labels), n > 0 && n < len(labels))
			ui.Text(o.AllLabel).Style(s.FontWeight(s.Bold))
		})
		if kit.Changed(parent, sound.Toggle) {
			*selected = nil
			if all {
				*selected = slices.Clone(labels)
			}
			root.SetChanged()
			kit.Log("CheckboxGroup", "all", "count", len(*selected))
		}
		// TODO(mygo 1.0): .PaddingStart(t.Space(6)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.PaddingStart(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.PaddingStart(t.Space(6)), s.Gap(t.Space(2))).Children(func() {
			for _, label := range labels {
				on := slices.Contains(*selected, label)
				c.Key(label)
				// TODO(mygo 1.0): Changed() is gone: .OnChange(fn) runs after the user changes the widget's value; ui.Watch or ui.Effect on its signal follow the app's writes too
				if Check(label, &on).Changed() {
					*selected = flip(*selected, label)
					root.SetChanged()
					kit.Log("CheckboxGroup", "toggled", "count", len(*selected))
				}
			}
		})
	})
}

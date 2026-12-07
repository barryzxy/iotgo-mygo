package data

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Audit is who did what, and when.
type Audit struct{ Who, What, When string }

// AuditTrail lists changes by person; rows stagger in.
func AuditTrail(label string, audits []Audit) ui.Element {
	c := ui.Current()
	if label == "" || len(audits) == 0 {
		panic(fmt.Sprintf("data: AuditTrail %q needs audits", label))
	}
	for _, a := range audits {
		if a.Who == "" || a.What == "" {
			panic(fmt.Sprintf("data: AuditTrail %q audits need who and what", label))
		}
	}
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, a := range audits {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(row, s.Transform{Y: t.Space(2)}, time.Duration(i)*40*time.Millisecond).Children(func() {
				display.Avatar(a.Who, nil)
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Gap(t.Space(0.5))).Children(func() {
					ui.Text(a.Who).Style(s.FontWeight(s.Bold))
					ui.Text(a.What)
				})
				kit.Muted(a.When).Style(s.NoShrink(true))
			})
		}
	})
}

package datetime

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CronFieldOptions tune a CronField.
type CronFieldOptions struct {
	// Names label the five fields, minute first.
	Names [5]string
	// Every summarizes all stars; Invalid formats a bad field.
	Every, Invalid string
}

// cronRange bounds each cron field.
var cronRange = [5][2]int{{0, 59}, {0, 23}, {1, 31}, {1, 12}, {0, 6}}

// CronField edits five cron fields and summarizes them.
func CronField(label string, fields *[5]string, o CronFieldOptions) ui.Element {
	c := ui.Current()
	if label == "" || fields == nil {
		panic("datetime: CronField needs a label and fields")
	}
	if o.Names == ([5]string{}) {
		o.Names = [5]string{"Minute", "Hour", "Day", "Month", "Weekday"}
	}
	def(&o.Every, "Every minute")
	def(&o.Invalid, "Check the %s field")
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for i := range fields {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(o.Names[i]).Style(s.FontSize(t.Rem(0.75)))
					// TODO(mygo 1.0): ui.TextInput takes a signal in 1.0, not a pointer: keep fields[i] in a *ui.Signal and pass it
					// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					if kit.Changed(ui.TextInput(&fields[i]).Label(o.Names[i]).Style(s.Width(t.Space(16))), sound.Tick) {
						root.SetChanged()
						kit.Log("CronField", "edited", "field", i)
					}
				})
			}
		})
		var parts []string
		bad := -1
		for i, f := range fields {
			if !cronValid(f, cronRange[i][0], cronRange[i][1]) {
				bad = i
				break
			}
			if f != "*" {
				parts = append(parts, o.Names[i]+" "+f)
			}
		}
		text, ink := o.Every, s.Palette.TextMuted
		switch {
		case bad >= 0:
			text, ink = fmt.Sprintf(o.Invalid, o.Names[bad]), s.Palette.Danger
		case len(parts) > 0:
			text = strings.Join(parts, ", ")
		}
		// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		line := ui.Text(text).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
		line.TextColor(line.AnimateColor("ink", ink, ui.Snappy))
	})
}

// cronValid reports whether f is a cron field in range.
func cronValid(f string, lo, hi int) bool {
	for _, part := range strings.Split(f, ",") {
		base, step, stepped := strings.Cut(part, "/")
		if n, err := strconv.Atoi(step); stepped && (err != nil || n < 1) {
			return false
		}
		if base == "*" {
			continue
		}
		a, b, ranged := strings.Cut(base, "-")
		x, err := strconv.Atoi(a)
		y := x
		if err == nil && ranged {
			y, err = strconv.Atoi(b)
		}
		if err != nil || x < lo || y > hi || x > y {
			return false
		}
	}
	return true
}

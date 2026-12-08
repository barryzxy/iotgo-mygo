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
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Gap(t.Space(2))).Label(label)
	return kit.Arrive(root, s.Transform{Y: 4}, 0).Children(func() {
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			for i := range fields {
				ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
					kit.Muted(o.Names[i]).Style(s.FontSize(t.Rem(0.75)))
					kit.Change(ui.TextInput(&fields[i]).Label(o.Names[i]).Style(s.Width(t.Space(16))), sound.Tick, func() {
						root.SetChanged()
						kit.Log("CronField", "edited", "field", i)
					})
				}).Key(i)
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
		line := ui.Text(text).Style(s.FontSize(t.Rem(0.85))).ContentTransition(ui.ContentTransition{})
		line.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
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

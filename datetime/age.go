package datetime

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/motion"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AgeOptions tune an Age.
type AgeOptions struct {
	// Unit follows the number; "years" when empty.
	Unit string
}

// Age counts whole years since birth; digits roll.
func Age(birth time.Time, o AgeOptions) ui.Element {
	c := ui.Current()
	now := c.Now()
	if birth.IsZero() || birth.After(now) {
		panic(fmt.Sprintf("datetime: Age needs a birth date before now, not %v", birth))
	}
	def(&o.Unit, "years")
	years := now.Year() - birth.Year()
	if now.Month() < birth.Month() || now.Month() == birth.Month() && now.Day() < birth.Day() {
		years--
	}
	next := time.Date(birth.Year()+years+1, birth.Month(), birth.Day(), 0, 0, 0, 0, now.Location())
	// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
	c.After(next.Sub(now))
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(2))).Role(ui.RoleText).
		Label(fmt.Sprintf("%d %s", years, o.Unit))
	return root.Children(func() {
		motion.RollingDigits(int64(years))
		kit.Muted(o.Unit)
	})
}

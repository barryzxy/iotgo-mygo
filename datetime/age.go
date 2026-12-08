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
	// whole 是这一刻的满年数，只在生日那一刻会变。
	whole := func(at time.Time) int64 {
		years := at.Year() - birth.Year()
		if at.Month() < birth.Month() || at.Month() == birth.Month() && at.Day() < birth.Day() {
			years--
		}
		return int64(years)
	}
	years := ui.NewSignal(whole(now))
	// 下一个生日再算一次：满年数一年只变一次，不值得每秒醒来。
	var arm func()
	arm = func() {
		at := c.Now()
		next := time.Date(birth.Year()+int(whole(at))+1, birth.Month(), birth.Day(), 0, 0, 0, 0, at.Location())
		c.After(next.Sub(at), func() {
			years.Set(whole(c.Now()))
			arm()
		})
	}
	arm()
	t := ui.Untrack(c.Theme)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center), s.Gap(t.Space(2))).Role(ui.RoleText).
		Label(func() string { return fmt.Sprintf("%d %s", years.Get(), o.Unit) })
	return root.Children(func() {
		motion.RollingDigits(years.Get)
		kit.Muted(o.Unit)
	})
}

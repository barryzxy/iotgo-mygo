package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// NavDropdown is a link that opens a panel of sublinks.
func NavDropdown(label string, links []string, picked *int, open *bool) ui.Element {
	c := ui.Current()
	if label == "" || len(links) == 0 || picked == nil || open == nil || *picked < -1 || *picked >= len(links) {
		panic(fmt.Sprintf("navigation: NavDropdown %q needs links, a pick or -1, and open", label))
	}
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(s.AlignSelf(s.Start))
	sig := ptrBool(open)
	b.Children(func() {
		trigger := opener(label, sig, true)
		popup(trigger, sig, func() {
			ui.Column().Style(s.Width(t.Space(44)), s.Gap(t.Space(0.5))).Children(func() {
				for i, l := range links {
					kit.Click(row(l).Key(i), sound.Tap, func() {
						*picked = i
						sig.Set(false)
						kit.Log("NavDropdown", "picked", "index", i)
					})
				}
			})
		})
	})
	return b
}

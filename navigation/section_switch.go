package navigation

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SectionSwitch is segments over sections; the section slides.
//
// The chosen index lives in a signal (ptrInt) so the slide body re-renders when
// a segment is picked: kit.Slide reads its key reactively, so a bare *int passed
// as a value would freeze the first section in place.
func SectionSwitch(label string, names []string, active *int, section func(i int)) ui.Element {
	c := ui.Current()
	if section == nil {
		panic(fmt.Sprintf("navigation: SectionSwitch %q needs sections", label))
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(active)
	root := ui.Column().Style(s.Gap(t.Space(3)), s.Align(s.Stretch))
	return root.Children(func() {
		seg := ui.Segmented(sel, names...).Label(label)
		kit.Change(seg, sound.Select, func() { kit.Log("SectionSwitch", "switched", "index", sel.Peek()) })
		// 内容由 Slide 按 sel 重建，取当下值用 Peek。
		kit.Slide(sel, func() { section(sel.Peek()) })
	})
}

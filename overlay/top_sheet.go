package overlay

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TopSheetOptions 调整 TopSheet。
type TopSheetOptions struct {
	// Close 是 close button 的文案。
	Close string
}

// TopSheet 是panel dropping from the top。
func TopSheet(title string, open *bool, o TopSheetOptions, content func()) ui.Element {
	c := ui.Current()
	if title == "" || open == nil || content == nil {
		panic(fmt.Sprintf("overlay: TopSheet %q needs open and content", title))
	}
	def(&o.Close, "Close")
	t := ui.Untrack(c.Theme)
	root := ui.Box()
	place := func(back ui.Element) ui.Element {
		back.Style(s.Align(s.Start))
		return ui.Column().Style(s.Grow(1), s.Padding(theme.InsetSection.Pad()), s.Gap(t.Space(3)))
	}
	var down *leaving
	down = side(root, open, title, place, s.Transform{Y: -t.Space(24)}, func() {
		heading(title, o.Close).OnClick(func() {
			down.Choose()
			root.SetChanged()
		})
		content()
	}, func() { root.SetChanged() })
	moved(down.Signal, "TopSheet", func() { sound.Play(sound.Open) }, nil)
	return root
}

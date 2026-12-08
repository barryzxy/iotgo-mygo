package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageItem is a labeled picture tile.
type ImageItem struct {
	Label string
	Image ui.ImageSource
}

// ImageChoice is picture tiles; the chosen one rings.
func ImageChoice(label string, items []ImageItem, selected *int) ui.Element {
	c := ui.Current()
	labels := make([]string, len(items))
	for i, it := range items {
		if it.Image == nil {
			panic("choice: ImageChoice items need images")
		}
		labels[i] = it.Label
	}
	distinct("ImageChoice", labels)
	if label == "" || selected == nil || *selected < 0 || *selected >= len(items) {
		panic("choice: ImageChoice needs a label and a valid selection")
	}
	t := ui.Untrack(c.Theme)
	sel := ptrInt(selected)
	var group ui.Element
	group = ui.RadioGroup(func() {
		for i, it := range items {
			idx, img := i, it.Image
			b := ui.RadioBase(sel, idx).Label(it.Label).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Align(s.Center)).Key(it.Label)
			kit.Press(b).Children(func() {
				frame := ui.Box().Style(s.Padding(t.Space(0.5)), s.Radius(t.Radius+t.Space(1)))
				frame.Style(s.Dynamic(func() s.Attr {
					ring := s.Palette.Accent.Alpha(0)
					if sel.Get() == idx {
						ring = s.Palette.Accent
					}
					return s.Of(s.BorderWidth(2), s.BorderColor(ring))
				}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
				frame.Children(func() {
					ui.Box().Style(s.Width(t.Space(24)), s.Height(t.Space(16)), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface)).Children(func() {
						ui.Image(func() ui.ImageSource { return img }).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				})
				ui.Text(it.Label).Style(s.FontSize(t.Rem(0.85)))
			})
			kit.Change(b, sound.Select, func() {
				group.SetChanged()
				kit.Log("ImageChoice", "selected", "index", sel.Get())
			})
		}
	})
	return group.Label(label).Style(s.Direction(s.Horizontal), s.Wrap(true), s.Gap(t.Space(3)))
}

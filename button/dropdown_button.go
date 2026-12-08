package button

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropdownButton flips its chevron and opens a menu panel.
func DropdownButton(label string, items []string, open *bool, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(items) == 0 || open == nil || selected == nil || *selected < -1 || *selected >= len(items) {
		panic("button: DropdownButton needs a label, items and state")
	}
	t := ui.Untrack(c.Theme)
	openSig := ui.NewSignal(*open)

	root := textBase(label).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Background(s.Palette.Surface)).Expanded(openSig)
	root.OnClick(func() {
		openSig.Set(!openSig.Peek())
		*open = openSig.Peek()
		if *open {
			sound.Play(sound.Open)
		} else {
			sound.Play(sound.Close)
		}
		kit.Log("DropdownButton", "toggled", "open", *open)
	})
	root.Children(func() {
		ui.Text(label).Style(s.SingleLine(true))
		ui.Icon(icon.Must("chevron-down")).Style(
			s.Width(theme.IconSizePx), s.Height(theme.IconSizePx),
			s.Rotate(func() float32 { return 180 * unit(openSig.Get()) }),
		)
	})
	ui.Popover(root, openSig, func(panel ui.Element) {
		ui.Column().Style(s.Gap(t.Space(1))).Children(func() {
			for i, item := range items {
				row := ui.Button(item).Style(s.Width(s.Fill), s.Justify(s.Start)).Key(i)
				kit.Click(row, sound.Tap, func() {
					*selected = i
					openSig.Set(false)
					*open = false
					kit.Log("DropdownButton", "selected", "index", i)
				})
			}
		})
	})
	ui.Watch(openSig.Get, func(v, was bool) {
		*open = v
		if was && !v {
			sound.Play(sound.Close)
			kit.Log("DropdownButton", "dismissed")
		}
	})
	return root
}

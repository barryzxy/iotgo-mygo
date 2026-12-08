package mail

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Folder is a folder and unread count; Icon optional.
type Folder struct {
	ID, Name, Icon string
	Count          int
}

// Folders selects mail folders with counts; cue Select.
func Folders(folders []Folder, selected *string) ui.Element {
	c := ui.Current()
	if len(folders) == 0 || selected == nil {
		panic("mail: Folders needs folders and selection")
	}
	ids := make([]string, len(folders))
	for i, folder := range folders {
		if folder.Name == "" || folder.Count < 0 {
			panic(fmt.Sprintf("mail: Folders has an invalid folder %q", folder.ID))
		}
		ids[i] = folder.ID
	}
	unique("Folders", ids)
	t := ui.Untrack(c.Theme)
	// sel mirrors *selected: each row asks it which folder is on, so a
	// selection moved by the host repaints the rows without assembling them.
	sel := ptrString(selected)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, folder := range folders {
			on := func() bool { return sel.Get() == folder.ID }
			mark := folder.Icon
			if mark == "" {
				mark = "folder"
			}
			r := row(folder.Name, on)
			r.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
			kit.Stagger(root, r, i).Key(folder.ID).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center)).Children(func() {
					glyph(mark, 16)
					name := ui.Text(folder.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					name.Style(s.FontWeight(func() s.Weight {
						if on() {
							return s.Bold
						}
						return s.Regular
					}))
					if folder.Count > 0 {
						// The chip's ink is a plain colour, so it is drawn again
						// as the selection moves rather than binding.
						ui.Dynamic(func() {
							ink := s.Palette.TextMuted
							if on() {
								ink = s.Palette.Accent
							}
							kit.Chip(fmt.Sprint(folder.Count), ink)
						})
					}
				})
			})
			kit.Click(r, sound.Select, func() {
				if on() {
					return
				}
				sel.Set(folder.ID)
				root.SetChanged()
				kit.Log("Folders", "selected", "index", i)
			})
		}
	})
	return root
}

package social

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SocialLink is one external profile link.
type SocialLink struct {
	ID, Name, Icon, URL string
}

// SocialLinks opens icon links; cue Tap.
func SocialLinks(links []SocialLink, opened *string) ui.Element {
	c := ui.Current()
	if len(links) == 0 || opened == nil {
		panic("social: SocialLinks needs links and state")
	}
	ids := make([]string, len(links))
	for i, link := range links {
		if link.Name == "" || link.Icon == "" || link.URL == "" {
			panic(fmt.Sprintf("social: SocialLinks link %q needs a name, icon and URL", link.ID))
		}
		ids[i] = link.ID
	}
	unique("SocialLinks", ids)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, link := range links {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(link.ID)
			b := kit.Press(ui.ButtonBase().Label(link.Name).Role(ui.RoleLink).Size(t.Space(10), t.Space(10)).Style(s.NoShrink(true), s.Radius(999)).
				Tooltip(link.Name).Checked(*opened == link.URL))
			hover := unit(b.Hovered() || *opened == link.URL)
			b.Background(b.AnimateColor("bg", t.Background.Mix(s.Palette.Accent.Alpha(0.12), hover), ui.Snappy))
			b.Border(1, b.AnimateColor("line", t.Border.Mix(s.Palette.Accent.Alpha(0.6), hover), ui.Snappy))
			b.TextColor(b.AnimateColor("ink", t.TextMuted.Mix(t.Accent, hover), ui.Snappy))
			kit.Stagger(root, b, i).Children(func() { glyph(link.Icon, 18) })
			if b.Clicked() {
				c.OpenURL(link.URL)
				*opened = link.URL
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("SocialLinks", "opened", "index", i)
			}
		}
	})
	return root
}

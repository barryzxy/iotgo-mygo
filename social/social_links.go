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
			b := kit.Press(ui.ButtonBase().Label(link.Name).Role(ui.RoleLink).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Radius(999)).
				Tooltip(link.Name).Checked(*opened == link.URL)).Key(link.ID)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			hover := unit(b.Hovered() || *opened == link.URL)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.12), hover) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(s.Palette.Accent.Alpha(0.6), hover) }, ui.Snappy).Get))
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, hover) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() { glyph(link.Icon, 18) })
			// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				c.OpenURL(link.URL)
				*opened = link.URL
				root.SetChanged()
				sound.Play(sound.Tap)
				kit.Log("SocialLinks", "opened", "index", i)
			})
		}
	})
	return root
}

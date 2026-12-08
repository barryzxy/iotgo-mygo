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
	t := ui.Untrack(c.Theme)
	// One signal mirrors the host's opened URL for the whole row; each button is lit
	//// while it holds that link's URL, so the row needs no rebuild to
	//// move the glow.
	on := ptrString(opened)
	root := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2))).Role(ui.RoleGroup)
	root.Children(func() {
		for i, link := range links {
			hovered := ui.NewSignal(false)
			lit := func() bool { return on.Get() == link.URL }
			b := kit.Press(ui.ButtonBase().Label(link.Name).Role(ui.RoleLink).Style(s.Width(t.Space(10)), s.Height(t.Space(10))).Style(s.NoShrink(true), s.Radius(999)).
				Tooltip(link.Name).Checked(lit)).Key(link.ID)
			b.OnHover(hovered.Set)
			// Hover and the opened link both light the ring, so one animated color
			// reads the two instead of mixing values frozen at build time.
			hover := func() float32 { return max(unit(hovered.Get()), unit(lit())) }
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.12), hover()) }, ui.Snappy).Get))
			b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(s.Palette.Accent.Alpha(0.6), hover()) }, ui.Snappy).Get))
			b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, hover()) }, ui.Snappy).Get))
			kit.Stagger(root, b, i).Children(func() { glyph(link.Icon, 18) })
			b.OnClick(func() {
				c.OpenURL(link.URL)
				on.Set(link.URL)
				sound.Play(sound.Tap)
				kit.Log("SocialLinks", "opened", "index", i)
			})
		}
	})
	return root
}

package display

import (
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AvatarGroupOptions tune an AvatarGroup.
type AvatarGroupOptions struct {
	// Max is how many avatars show before "+N".
	Max int
}

// AvatarGroup overlaps avatars and spreads them on hover.
func AvatarGroup(names []string, o AvatarGroupOptions) ui.Element {
	c := ui.Current()
	if len(names) == 0 {
		panic("display: AvatarGroup needs names")
	}
	if o.Max == 0 {
		o.Max = 3
	}
	if o.Max < 1 {
		panic("display: AvatarGroup Max must be positive")
	}
	t := c.Theme()
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center))
	target := -t.Space(2)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if root.Hovered() {
		target = t.Space(1)
	}
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	overlap := root.AnimateTo("spread", target, ui.Snappy)
	return root.Children(func() {
		shown := min(o.Max, len(names))
		for i, name := range names[:shown] {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			a := avatarCircle(name, nil, t.Space(8)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Background))
			if i > 0 {
				// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
				a.Margin(0, 0, 0, overlap)
			}
		}
		if len(names) > shown {
			kit.Muted("+"+strconv.Itoa(len(names)-shown)).Padding(theme.InsetBadge.Pad()).Radius(999).
				Background(s.Palette.Surface).Border(1, s.Palette.Border).Margin(0, 0, 0, overlap)
		}
	})
}

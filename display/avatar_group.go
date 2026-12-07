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
			// TODO(mygo 1.0): .Padding(theme.InsetBadge.Pad()) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Margin(overlap) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Muted("+"+strconv.Itoa(len(names)-shown)).Style(s.Padding(theme.InsetBadge.Pad()), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Margin(0, 0, 0, overlap))
		}
	})
}

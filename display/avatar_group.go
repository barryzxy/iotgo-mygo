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
	t := ui.Untrack(c.Theme)
	hovered := ui.NewSignal(false)
	root := ui.Row().Style(s.AlignSelf(s.Start), s.Align(s.Center)).OnHover(hovered.Set)
	overlap := ui.AnimateTo(func() float32 {
		if hovered.Get() {
			return t.Space(1)
		}
		return -t.Space(2)
	}, ui.Snappy)
	return root.Children(func() {
		shown := min(o.Max, len(names))
		for i, name := range names[:shown] {
			a := avatarCircle(name, nil, t.Space(8)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Background)).Key(i)
			if i > 0 {
				a.Style(s.Margin(func() float32 { return overlap.Get() }))
			}
		}
		if len(names) > shown {
			kit.Muted("+"+strconv.Itoa(len(names)-shown)).Style(s.Padding(theme.InsetBadge.Pad()), s.Radius(999), s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Margin(func() float32 { return overlap.Get() }))
		}
	})
}

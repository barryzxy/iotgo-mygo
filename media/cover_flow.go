package media

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CoverFlowOptions tune a CoverFlow.
type CoverFlowOptions struct {
	// Size of a cover; zero gives the default.
	Size float32
	// Item names a cover by number; "Cover %d" by default.
	Item string
}

// CoverFlow turns covers in 3D around the chosen one.
func CoverFlow(label string, covers []*ui.Bitmap, at *int, o CoverFlowOptions) ui.Element {
	c := ui.Current()
	pictures("CoverFlow", label, covers)
	chosen("CoverFlow", label, at, 0, len(covers))
	def(&o.Item, "Cover %d")
	t := c.Theme()
	size("CoverFlow", label, &o.Size, t.Space(36))
	sz, n := o.Size, len(covers)
	// TODO(mygo 1.0): .Height(sz * 1.3) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(style.Width(style.Fill), style.Height(sz*1.3), style.Overflow(style.Clip)).Focusable().Label(label)
	b := root.LayoutBounds()
	kit.Settle(root, []float32{b.W}, func() []float32 { return []float32{root.LayoutBounds().W} })
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	pos := root.AnimateTo("pos", float32(*at), ui.Snappy)
	rtl := c.Direction() == ui.RightToLeft
	place := func(d float32) (x, turn, scale float32) {
		a, sign := min(abs(d), 1), float32(1)
		if d < 0 {
			sign = -1
		}
		x = sign * (a*sz*0.62 + max(abs(d)-1, 0)*sz*0.3)
		turn, scale = -sign*a*55, 1-0.18*a
		if rtl {
			x, turn = -x, -turn
		}
		return x, turn, scale
	}
	fade := func(d float32) float32 { return max(0, min(1, 3-abs(d))) }
	set := func(to int) {
		to = max(0, min(n-1, to))
		if to == *at {
			return
		}
		*at = to
		root.SetChanged()
		sound.Play(sound.Swipe)
		kit.Log("CoverFlow", "shown", "index", to)
	}
	order := make([]int, n)
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(i, j int) int { return cmp.Compare(abs(float32(j)-pos), abs(float32(i)-pos)) })
	_, _, prev, next := ends()
	// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	switch {
	case root.Shortcut(0, ui.KeyEnter), root.Shortcut(0, ui.KeySpace):
		// Keys never pick under the pointer.
	case root.Shortcut(0, prev):
		set(*at - 1)
	case root.Shortcut(0, next):
		set(*at + 1)
	case root.Shortcut(0, ui.KeyHome):
		set(0)
	case root.Shortcut(0, ui.KeyEnd):
		set(n - 1)
	case root.Clicked():
		// TODO(mygo 1.0): PointerPosition is gone: .OnPointerMove(func(x, y float32) { … }), or X and Y of .OnPointer's ui.PointerEvent
		px, _, _ := root.PointerPosition()
		for k := len(order) - 1; k >= 0; k-- {
			d := float32(order[k]) - pos
			x, turn, s := place(d)
			if fade(d) > 0 && abs(px-(b.W/2+x)) <= sz*s*float32(math.Cos(float64(turn)*math.Pi/180))/2 {
				set(order[k])
				break
			}
		}
	}
	return root.Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, i := range order {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			d := float32(i) - pos
			x, turn, s := place(d)
			// TODO(mygo 1.0): .Left(b.W/2 + x - sz/2) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Left(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Top(sz * 0.15) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Top(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Opacity(fade(d)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Opacity(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.RotateY), with s.Perspective
			// TODO(mygo 1.0): 3D transforms are attributes in 1.0 (s.Perspective)
			card := ui.Box().Style(style.Position(style.Absolute), style.Left(b.W/2+x-sz/2), style.Top(sz*0.15), style.Radius(t.Radius), style.Overflow(style.Clip), style.Background(style.Palette.Surface), style.Opacity(fade(d))).Style(style.Width(sz), style.Height(sz)).
				Perspective(sz*3).RotateY(turn).Style(style.ScaleX(s), style.ScaleY(s)).
				Role(ui.RoleImage).Label(fmt.Sprintf(o.Item, i+1))
			card.Children(func() { ui.Image(covers[i]).Fit(ui.Cover).Style(style.Width(style.Fill), style.Height(style.Fill)) })
		}
	})
}

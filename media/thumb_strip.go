package media

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ThumbStripOptions tune a ThumbStrip.
type ThumbStripOptions struct {
	// Height of the main image; zero gives the default.
	Height float32
	// Item names a thumbnail by number; "Photo %d" by default.
	Item string
}

// ThumbStrip shows the image at picked by its thumbnail.
func ThumbStrip(label string, images []*ui.Bitmap, at *int, o ThumbStripOptions) ui.Element {
	c := ui.Current()
	pictures("ThumbStrip", label, images)
	chosen("ThumbStrip", label, at, 0, len(images))
	t := c.Theme()
	size("ThumbStrip", label, &o.Height, t.Space(56))
	def(&o.Item, "Photo %d")
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Label(label)
	shown := *at
	pick := func(i int) {
		if i < 0 || i >= len(images) || i == shown {
			return
		}
		*at, shown = i, i
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ThumbStrip", "picked", "index", i)
	}
	_, _, prev, next := ends()
	// TODO(mygo 1.0): an element's transition is the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…) in 1.0: as the old one, name Position, Size, Colors and Shadow where it named nothing, and give it Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut} where it had no Duration (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): ui.Motion is gone: an element enters and exits with the attributes s.Enter(…) and s.Exit(…), animated by ui.Animate(…) (see docs/ui/migration.md#animation)
	fade := ui.ElementTransition{Enter: &ui.Motion{}, Exit: &ui.Motion{}}
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		main := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal)
		thumbs := make([]ui.Element, len(images))
		strip.Children(func() {
			for i, img := range images {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				name := fmt.Sprintf(o.Item, i+1)
				thumbs[i] = kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(t.Space(16)), s.Height(t.Space(12))).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip))).Children(func() { ui.Image(img).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill)) })
			}
		})
		for i, b := range thumbs {
			b.OnClick(func() {
				pick(i)
			})
		}
		// TODO(mygo 1.0): an element's shortcuts are .OnShortcut(mods, key, fn) in 1.0, or .OnKey(func(ev ui.KeyEvent) bool { … }) returning whether it took the key; window-wide, ui.Shortcut(mods, key, fn)
		switch {
		case strip.Shortcut(0, prev):
			pick(shown - 1)
		case strip.Shortcut(0, next):
			pick(shown + 1)
		}
		for i, b := range thumbs {
			edge := s.Color{}
			if i == shown {
				edge = s.Palette.Accent
			}
			b.Checked(i == shown).Border(2, b.AnimateColor("edge", edge, ui.Snappy)).
				Style(ui.LiveOpacity(b.AnimateTo("lit", min(1, 0.55+0.3*unit(b.Hovered())+0.45*unit(i == shown)), ui.Snappy)))
		}
		main.Children(func() {
			// TODO(mygo 1.0): transitions are the attribute ui.Animate(&ui.Transition{…}), with s.Enter(…) and s.Exit(…), in 1.0
			ui.Image(images[shown]).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill)).Label(fmt.Sprintf(o.Item, shown+1)).
				Transition(fade).Key(shown)
		})
	})
}

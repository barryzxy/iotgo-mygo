package social

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// BookmarkOptions are the bookmark labels.
type BookmarkOptions struct{ Save, Saved string }

// Bookmark toggles saved state; cue Toggle.
func Bookmark(saved *bool, o BookmarkOptions) ui.Element {
	c := ui.Current()
	if saved == nil {
		panic("social: Bookmark needs state")
	}
	def(&o.Save, "Save")
	def(&o.Saved, "Saved")
	t := ui.Untrack(c.Theme)
	// The view is assembled once, so the pill's word, glyph and ink follow this
	// mirror of the host bool rather than a value read while building.
	on := ptrBool(saved)
	hovered := ui.NewSignal(false)
	label := func() string {
		if on.Get() {
			return o.Saved
		}
		return o.Save
	}
	root := kit.Press(ui.ButtonBase().Label(label).Style(s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.AlignSelf(s.Start), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(999)).Checked(on))
	root.OnHover(hovered.Set)
	// Hover warms both the saved and unsaved look, so one animated color reads
	// the hover and the state each frame.
	root.Style(s.Background(ui.AnimateColorTo(func() s.Color {
		return t.Background.Mix(t.SurfaceHover, unit(hovered.Get())).Mix(s.Palette.Accent.Alpha(0.12), unit(on.Get()))
	}, ui.Snappy).Get))
	root.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(s.Palette.Accent.Alpha(0.5), unit(on.Get())) }, ui.Snappy).Get))
	root.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(on.Get())) }, ui.Snappy).Get))
	root.Children(func() {
		// Show remounts the glyph as the state turns: the check arrives, the
		// plain bookmark comes back plain.
		ui.Show(on, func() {
			kit.Arrive(glyph("bookmark-check", 16), s.Transform{Y: -t.Space(2), Scale: 1.4}, 0)
		}, func() {
			glyph("bookmark", 16)
		})
		ui.Text(label).Style(s.FontSize(t.Rem(0.82)), s.FontWeight(s.Bold), s.NoShrink(true)).ContentTransition(ui.ContentTransition{})
	})
	root.OnClick(func() {
		on.Set(!on.Get())
		sound.Play(sound.Toggle)
		kit.Log("Bookmark", "saved", on.Get())
	})
	return root
}

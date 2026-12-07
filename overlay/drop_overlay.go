package overlay

import (
	"github.com/barryzxy/iotgo-mygo/theme"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropOverlayOptions tune a DropOverlay.
type DropOverlayOptions struct {
	// Text shows on the veil.
	Text string
}

// DropOverlay veils content while files drag over it.
func DropOverlay(files *[]string, o DropOverlayOptions, content func()) ui.Element {
	root := ui.Box()
	// TODO(mygo 1.0): FileDragOver() is gone: use .OnFileDragOver(func(over bool) { … })
	// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
	return dropOverlay(root, files, o, content, root.FileDragOver(), root.DroppedFiles())
}

// dropOverlay builds DropOverlay from what the window reports.
func dropOverlay(root ui.Element, files *[]string, o DropOverlayOptions, content func(), over bool, got []string) ui.Element {
	c := ui.Current()
	if files == nil || content == nil {
		panic("overlay: DropOverlay needs files and content")
	}
	def(&o.Text, "Drop files here")
	t := c.Theme()
	if len(got) > 0 {
		*files = slices.Clone(got)
		root.SetChanged()
		sound.Play(sound.Drop)
		kit.Log("DropOverlay", "dropped", "count", len(got))
	}
	cover(root, over, 0, content, func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(t.Background.Mix(t.Accent, 0.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(2)), s.Padding(t.Space(4)), s.Radius(t.Radius), s.Background(t.Background.Mix(t.Accent, 0.1)), s.BorderWidth(1), s.BorderColor(s.Palette.
			Accent)).Children(func() {
			up := ui.Icon(icon.Must("upload")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
			// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			up.Style(s.Translate(0, -t.Space(1)*up.Loop("bob", 1200*time.Millisecond, ui.Bounce(ui.EaseInOut))))
			ui.Text(o.Text).Style(s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
		})
	})
	moved(root, over, "DropOverlay")
	return root
}

package files

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// DropzoneOptions word the drop area.
type DropzoneOptions struct {
	Prompt, Detail string
	// One and Many word the dropped count, "%d" taking it.
	One, Many string
	Height    float32
}

// Dropzone takes dropped file paths; its border wakes; cue Drop.
func Dropzone(label string, paths *[]string, o DropzoneOptions) ui.Element {
	c := ui.Current()
	if label == "" || paths == nil {
		panic(fmt.Sprintf("files: Dropzone %q needs a label and paths", label))
	}
	def(&o.Prompt, "Drop files here")
	def(&o.Detail, "Files keep their full paths")
	def(&o.One, "%d file added")
	def(&o.Many, "%d files added")
	t := c.Theme()
	dimension("Dropzone", &o.Height, t.Space(36))
	// TODO(mygo 1.0): .Height(o.Height) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Height(o.Height), s.Gap(t.Space(2)), s.Align(s.Center), s.Justify(s.Center), s.Radius(t.Radius)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
	// TODO(mygo 1.0): FileDragOver() is gone: use .OnFileDragOver(func(over bool) { … })
	over := root.AnimateTo("over", unit(root.FileDragOver()), ui.Snappy)
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	root.Background(t.Surface.Mix(s.Palette.Accent.Alpha(0.08), over))
	line := t.Border.Mix(t.Accent, over)
	root.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
		p.StrokeDashed(ui.Rect{X: r.X + 0.5, Y: r.Y + 0.5, W: r.W - 1, H: r.H - 1}, line, t.Radius, 1+over)
	}))
	root.Children(func() {
		// TODO(mygo 1.0): .Background(s.Palette.Accent.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		tile := ui.Box().Size(t.Space(11), t.Space(11)).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent.Alpha(0.12)), s.TextColor(s.Palette.Accent))
		lift := float32(0)
		if over > 0 {
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
			lift = over * (1 - 2*abs(tile.Loop("bob", 900*time.Millisecond, ui.EaseInOut)-0.5))
		}
		// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
		tile.Translate(0, -t.Space(1)*lift).Scale(1+0.08*over, 1+0.08*over)
		tile.Children(func() { ui.Icon(icon.Must("cloud-upload")).Size(20, 20) })
		ui.Text(o.Prompt).Style(s.FontWeight(s.Bold))
		// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		kit.Muted(o.Detail).Style(s.FontSize(t.Rem(0.8)))
		if n := len(*paths); n > 0 {
			format := o.Many
			if n == 1 {
				format = o.One
			}
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key("count")
			kit.Chip(fmt.Sprintf(format, n), s.Palette.Success)
		}
	})
	// TODO(mygo 1.0): DroppedFiles() is gone: use .OnFileDrop(func(files []string) { … })
	appendDrop(root, paths, root.DroppedFiles())
	return root
}

func abs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func appendDrop(root ui.Element, paths *[]string, dropped []string) {
	if len(dropped) == 0 {
		return
	}
	*paths = append(*paths, dropped...)
	root.SetChanged()
	sound.Play(sound.Drop)
	kit.Log("Dropzone", "dropped", "count", len(dropped))
}

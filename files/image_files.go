package files

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ImageFile pairs a file with its thumbnail.
type ImageFile struct {
	Item  FileItem
	Image *ui.Bitmap
}

// ImageFiles shows selectable thumbnails with names; cue Select.
func ImageFiles(label string, images []ImageFile, selected *int) ui.Element {
	c := ui.Current()
	if label == "" || len(images) == 0 || selected == nil || *selected < -1 || *selected >= len(images) {
		panic(fmt.Sprintf("files: ImageFiles %q needs images and a selection or -1", label))
	}
	list := make([]FileItem, len(images))
	for i, img := range images {
		validFile("ImageFiles", img.Item)
		if img.Image == nil {
			panic(fmt.Sprintf("files: ImageFiles %q needs bitmap data for %q", label, img.Item.Name))
		}
		list[i] = img.Item
	}
	unique("ImageFiles", label, list)
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Box().Style(s.Columns(s.Repeat(3, s.Fr(1))), s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal).Role(ui.RoleList).Label(label)
	root.Children(func() {
		for i, img := range images {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(fileKey(img.Item))
			on := i == *selected
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			tile := kit.Press(ui.ButtonBase().Label(img.Item.Name).Style(s.Direction(s.Vertical), s.Gap(t.Space(1.5)), s.Padding(t.Space(1)), s.Radius(t.Radius)).Checked(on))
			kit.Lift(tile)
			kit.Stagger(root, tile, i)
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			tile.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Background.Mix(t.SurfaceHover, unit(tile.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on))
			}, ui.Snappy).Get))
			// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
			tile.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on)) }, ui.Snappy).Get))
			tile.Children(func() {
				ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Width(s.Fill)).Children(func() {
					ui.Image(img.Image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.AspectRatio(4.0/3), s.Radius(t.Radius))
					// TODO(mygo 1.0): .Margin(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Margin(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					badge := ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.AlignSelf(s.Start), s.JustifySelf(s.End), s.Margin(t.Space(1.5)), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.
						Accent), s.TextColor(s.Palette.
						AccentText)).Style(s.Width(t.Space(5)), s.Height(t.Space(5)))
					// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
					k := badge.AnimateTo("on", unit(on), ui.Bouncy)
					// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
					badge.Style(s.ScaleX(k), s.ScaleY(k)).Style(ui.LiveOpacity(min(1, k))).Children(func() { ui.Icon(icon.Must("check")).Style(s.Width(12), s.Height(12)) })
				})
				// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, t.Space(1), t.Space(1), t.Space(1))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(img.Item.Name).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.Width(s.Fill), s.SingleLine(true))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					sizeText(img.Item.Size).Style(s.FontSize(t.Rem(0.7)))
				})
			})
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			tile.OnClick(func() {
				if !on {
					*selected = i
					root.SetChanged()
					sound.Play(sound.Select)
					kit.Log("ImageFiles", "selected", "index", i)
				}
			})
		}
	})
	return root
}

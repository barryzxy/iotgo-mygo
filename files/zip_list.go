package files

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ZipEntry is one archived file and its compressed size.
type ZipEntry struct {
	Name             string
	Size, Compressed int64
}

// ZipListOptions word an entry's details.
type ZipListOptions struct {
	Compressed, Original string
}

// ZipList lists archive entries; one opens its sizes; cue Toggle.
func ZipList(label string, entries []ZipEntry, opened *int, o ZipListOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(entries) == 0 || opened == nil || *opened < -1 || *opened >= len(entries) {
		panic(fmt.Sprintf("files: ZipList %q needs entries and an open index or -1", label))
	}
	var total, packed int64
	seen := map[string]bool{}
	for _, e := range entries {
		if e.Name == "" || seen[e.Name] || e.Size < 0 || e.Compressed < 0 {
			panic(fmt.Sprintf("files: ZipList %q needs unique named entries with sizes", label))
		}
		if e.Size > math.MaxInt64-total || e.Compressed > math.MaxInt64-packed {
			panic(fmt.Sprintf("files: ZipList %q totals exceed int64", label))
		}
		seen[e.Name] = true
		total, packed = total+e.Size, packed+e.Compressed
	}
	def(&o.Compressed, "Compressed")
	def(&o.Original, "Original")
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleList).Label(label)
	root.Children(func() {
		kit.CardHead("archive", label, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			sizeText(packed).Style(s.FontSize(t.Rem(0.75)))
			kit.Chip(ratio(total, packed), s.Palette.Success)
		})
		// TODO(mygo 1.0): .Padding(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1))).Children(func() {
			for i, e := range entries {
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(e.Name)
				on := i == *opened
				col := ui.Column().Style(s.Width(s.Fill))
				kit.Stagger(root, col, i).Children(func() {
					// TODO(mygo 1.0): .Padding(t.Space(1.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := kit.Press(ui.ButtonBase().Label(e.Name).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.25), t.Space(2)), s.Radius(t.Radius)).Expanded(on))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(row.Hovered())).Mix(s.Palette.Accent.Alpha(0.1), unit(on))
					}, ui.Snappy).Get))
					row.Children(func() {
						// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ch := ui.Icon(icon.Must("chevron-right")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
							// TODO(mygo 1.0): transforms are attributes in 1.0 (s.X, s.Y, s.Scale, s.Rotate…, or s.Pose(s.Transform{…})), animated with ui.Animate(…); ui.Transforms([]s.Transform{…}) composes them in the order given, as the calls did
							// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
							ch.Style(s.Rotate(90 * ch.AnimateTo("turn", unit(on), ui.Snappy)))
							fileTile(FileItem{Name: e.Name}, t.Space(6))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(e.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							sizeText(e.Size)
						})
					})
					layout.Collapse(on, func() {
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(1.5), t.Space(3), t.Space(2), t.Space(12))).Children(func() {
							detail := func(name string, bytes int64, share float64, ink s.Color) {
								// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .Width(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									kit.Muted(name).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(20)), s.NoShrink(true))
									ui.Box().Style(s.Grow(1)).Children(func() { progressBar(share, ink) })
									// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									// TODO(mygo 1.0): .Width(t.Space(14)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
									sizeText(bytes).Style(s.FontSize(t.Rem(0.75)), s.Width(t.Space(14)), s.NoShrink(true))
								})
							}
							share := 0.0
							if e.Size > 0 {
								share = min(1, float64(e.Compressed)/float64(e.Size))
							}
							detail(o.Original, e.Size, 1, s.Palette.Border)
							detail(o.Compressed, e.Compressed, share, s.Palette.Success)
						})
					})
					// TODO(mygo 1.0): this handler changes *opened, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
					row.OnClick(func() {
						*opened = i
						if on {
							*opened = -1
						}
						root.SetChanged()
						sound.Play(sound.Toggle)
						kit.Log("ZipList", "toggled", "index", *opened)
					})
				})
			}
		})
	})
	return root
}

// ratio words how much packed shrank, as "−62%".
func ratio(total, packed int64) string {
	if total <= 0 || packed >= total {
		return "0%"
	}
	return "−" + strconv.Itoa(int(100*(1-float64(packed)/float64(total))+0.5)) + "%"
}

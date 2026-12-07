package files

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoragePart is one type's storage use.
type StoragePart struct {
	Name  string
	Bytes int64
}

// StorageOptions word the totals and the free part.
type StorageOptions struct {
	Of, Free string
}

// Storage shows usage by type as a growing stacked bar.
func Storage(label string, parts []StoragePart, total int64, o StorageOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 || total <= 0 {
		panic(fmt.Sprintf("files: Storage %q needs parts and a positive total", label))
	}
	used := int64(0)
	seen := map[string]bool{}
	for _, part := range parts {
		if part.Name == "" || seen[part.Name] || part.Bytes < 0 || part.Bytes > total-used {
			panic(fmt.Sprintf("files: Storage %q needs unique named parts within the total", label))
		}
		seen[part.Name] = true
		used += part.Bytes
	}
	def(&o.Of, "of")
	def(&o.Free, "Free")
	t := c.Theme()
	inks := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger, style.Palette.TextMuted}
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("hard-drive", label, func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(strconv.Itoa(int(100*float64(used)/float64(total)+0.5))+"%").Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
		})
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3))).Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.End)).Children(func() {
				// TODO(mygo 1.0): .FontSize(t.Rem(1.4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				sizeText(used).Style(style.FontSize(t.Rem(1.4)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(o.Of).Style(style.FontSize(t.Rem(0.85)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				sizeText(total).Style(style.FontSize(t.Rem(0.85)))
			})
			// TODO(mygo 1.0): .Height(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(3)), style.Radius(999), style.Background(style.Palette.Surface))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			g := bar.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			shares := make([]float32, len(parts))
			for i, part := range parts {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				shares[i] = bar.AnimateTo(fmt.Sprint("part.", i), float32(float64(part.Bytes)/float64(total)), ui.Smooth) * g
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x := r.X
				for i, s := range shares {
					if w := r.W*s - 2; w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, inks[i%len(inks)], 0)
					}
					x += r.W * s
				}
			}))
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				row := func(i int, key, name string, bytes int64, ink style.Color) {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(key)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					item := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center))
					kit.Stagger(root, item, i).Children(func() {
						ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						sizeText(bytes)
						// TODO(mygo 1.0): .FontSize(t.Rem(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Width(t.Space(10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(strconv.Itoa(int(100*float64(bytes)/float64(total)+0.5))+"%").Style(style.FontSize(t.Rem(0.75)), style.TextColor(style.Palette.TextMuted), style.Width(t.Space(10)), style.NoShrink(true), style.TextAlign(style.End))
					})
				}
				for i, part := range parts {
					row(i, fmt.Sprintf("part %q", part.Name), part.Name, part.Bytes, inks[i%len(inks)])
				}
				row(len(parts), "free", o.Free, total-used, style.Palette.Border)
			})
		})
	})
	return root
}

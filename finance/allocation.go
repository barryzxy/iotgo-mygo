package finance

import (
	"fmt"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AllocationPart is one asset class share.
type AllocationPart struct {
	Name  string
	Share float64
}

// Allocation shows shares as a donut; hover lifts a class.
func Allocation(label string, parts []AllocationPart) ui.Element {
	c := ui.Current()
	if label == "" || len(parts) == 0 {
		panic("finance: Allocation needs a label and parts")
	}
	total, top := 0.0, 0
	for i, part := range parts {
		if part.Name == "" || part.Share <= 0 || part.Share > 1 || !finite(part.Share) ||
			slices.IndexFunc(parts, func(p AllocationPart) bool { return p.Name == part.Name }) != i {
			panic(fmt.Sprintf("finance: Allocation %q part %q needs a unique name and a share in (0,1]", label, part.Name))
		}
		total += part.Share
		if part.Share > parts[top].Share {
			top = i
		}
	}
	if total > 1.0001 {
		panic(fmt.Sprintf("finance: Allocation %q shares exceed one", label))
	}
	t := c.Theme()
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("chart-pie", label, nil)
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			hover := -1
			// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			list := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)))
			list.Children(func() {
				for i, part := range parts {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(part.Name)
					// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius))
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if row.Hovered() {
						hover = i
					}
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					row.Background(row.AnimateColor("bg", s.Palette.SurfaceHover.Alpha(unit(row.Hovered())), ui.Snappy))
					kit.Stagger(list, row, i).Children(func() {
						// TODO(mygo 1.0): .Background(palette(t, i)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999), s.Background(palette(t, i)))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(part.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*(part.Share/total))).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
			shown := top
			if hover >= 0 {
				shown = hover
			}
			ring := ui.Box().Size(t.Space(32), t.Space(32)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
			// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
			grow := ring.Keyframes("crychic.grow", []ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			widths := make([]float32, len(parts))
			for i := range parts {
				// TODO(mygo 1.0): animations keyed on an element are gone: make an animated value once (ui.AnimateTo, ui.Spring) or animate the element's style with ui.Animate(…)
				widths[i] = ring.AnimateTo(fmt.Sprint("w", i), t.Space(3)+t.Space(1.5)*unit(i == hover), ui.Snappy)
			}
			ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				gap := float32(0.006) * unit(len(parts) > 1)
				start := float32(0)
				for i, part := range parts {
					share := float32(part.Share/total) * grow
					var path ui.Path
					path.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(2.5))
					p.StrokePath(path.Trim(start+gap, max(start+gap, start+share-gap)), widths[i], palette(t, i))
					start += share
				}
			}))
			ring.Children(func() {
				// TODO(mygo 1.0): .Gap(t.Space(0.25)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.25))).Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(1.3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf("%.0f%%", 100*(parts[shown].Share/total))).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.NoShrink(true)).
						ContentTransition(ui.ContentTransition{Numeric: true})
					// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(20)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Muted(parts[shown].Name).Style(s.FontSize(t.Rem(0.7)), s.MaxWidth(t.Space(20)), s.SingleLine(true)).
						ContentTransition(ui.ContentTransition{})
				})
			})
		})
	})
	return root
}

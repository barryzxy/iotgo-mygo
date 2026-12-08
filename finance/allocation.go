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
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Width(s.Fill)).Role(ui.RoleGroup).Label(label)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		kit.CardHead("chart-pie", label, nil)
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(4)), s.Align(s.Center), s.Padding(t.Space(3))).Children(func() {
			// 悬停哪一段由信号当家：行里的 Hover 只回声，环的粗细与中心读数
			// 都绑在它上面，正好在 hover 换人时一起动。
			hover := ui.NewSignal(top)
			list := ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5)))
			list.Children(func() {
				for i, part := range parts {
					row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Key(part.Name)
					rowHot := kit.Hover(
						row)

					ui.Watch(rowHot.Get, func(in, _ bool) {
						if in {
							hover.Set(i)
						} else if hover.Peek() == i {
							hover.Set(top)
						}
					})
					row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.SurfaceHover.Alpha(unit(rowHot.Get()))
					}, ui.Snappy).Get))
					kit.Stagger(list, row, i).Children(func() {
						ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999), s.Background(palette(t, i)))
						ui.Text(part.Name).Style(s.FontSize(t.Rem(0.85)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*(part.Share/total))).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
					})
				}
			})
			ring := ui.Box().Style(s.Width(t.Space(32)), s.Height(t.Space(32))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center))
			grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 800 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			widths := make([]*ui.Animated, len(parts))
			for i := range parts {
				i := i
				widths[i] = ui.AnimateTo(func() float32 {
					return t.Space(3) + t.Space(1.5)*unit(hover.Get() == i)
				}, ui.Snappy)
			}
			ring.Draw(kit.Inside(0, func(p *ui.Painter, r ui.Rect) {
				gap := float32(0.006) * unit(len(parts) > 1)
				start := float32(0)
				scale := grow.Get()
				for i, part := range parts {
					share := float32(part.Share/total) * scale
					var path ui.Path
					path.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2-t.Space(2.5))
					p.StrokePath(path.Trim(start+gap, max(start+gap, start+share-gap)), widths[i].Get(), palette(t, i))
					start += share
				}
			}))
			ring.Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(t.Space(0.25))).Children(func() {
					ui.Dynamic(func() {
						shown := hover.Get()
						kit.Numeric(fmt.Sprintf("%.0f%%", 100*(parts[shown].Share/total))).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.3)), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
						kit.Muted(parts[shown].Name).Style(s.FontSize(t.Rem(0.7)), s.MaxWidth(t.Space(20)), s.SingleLine(true)).
							ContentTransition(ui.ContentTransition{})
					})
				})
			})
		})
	})
	return root
}

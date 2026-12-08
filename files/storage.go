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
	t := ui.Untrack(c.Theme)
	inks := []style.Color{style.Palette.Accent, style.Palette.Success, style.Palette.Warning, style.Palette.Danger, style.Palette.TextMuted}
	root := kit.Card().Style(style.Width(style.Fill)).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		kit.CardHead("hard-drive", label, func() {
			kit.Numeric(strconv.Itoa(int(100*float64(used)/float64(total)+0.5))+"%").Style(style.FontSize(t.Rem(0.75)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Accent))
		})
		ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(3)), style.Padding(t.Space(3))).Children(func() {
			ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.End)).Children(func() {
				sizeText(used).Style(style.FontSize(t.Rem(1.4)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text))
				kit.Muted(o.Of).Style(style.FontSize(t.Rem(0.85)))
				sizeText(total).Style(style.FontSize(t.Rem(0.85)))
			})
			bar := ui.Box().Style(style.Width(style.Fill), style.Height(t.Space(3)), style.Radius(999), style.Background(style.Palette.Surface))
			// 进场的生长与每段占比都是补间：Draw 里只取 Peek，别把订阅带进绘制。
			g := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 700 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
			shares := make([]*ui.Animated, len(parts))
			for i, part := range parts {
				shares[i] = ui.AnimateTo(func() float32 { return float32(float64(part.Bytes) / float64(total)) }, ui.Smooth)
			}
			bar.Draw(kit.Inside(999, func(p *ui.Painter, r ui.Rect) {
				x := r.X
				for i := range shares {
					s := shares[i].Peek() * g.Peek()
					if w := r.W*s - 2; w > 0 {
						p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: r.H}, inks[i%len(inks)], 0)
					}
					x += r.W * s
				}
			}))
			ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1.5))).Children(func() {
				row := func(i int, key, name string, bytes int64, ink style.Color) {
					item := ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Key(key)
					kit.Stagger(root, item, i).Children(func() {
						ui.Box().Style(style.Width(t.Space(2.5)), style.Height(t.Space(2.5))).Style(style.NoShrink(true), style.Radius(999), style.Background(ink))
						ui.Text(name).Style(style.FontSize(t.Rem(0.85)), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						sizeText(bytes)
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

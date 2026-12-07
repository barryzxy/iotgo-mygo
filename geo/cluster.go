package geo

import (
	"fmt"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ClusterOptions word the cluster; Label formats the count.
type ClusterOptions struct{ Label, More string }

// Cluster is grouped pins with their count.
func Cluster(count int, o ClusterOptions) ui.Element {
	c := ui.Current()
	def(&o.Label, "%d places")
	def(&o.More, "999+")
	if count < 2 {
		panic(fmt.Sprintf("geo: Cluster %q needs at least 2 places, got %d", o.Label, count))
	}
	t := c.Theme()
	size := float32(10)
	if count >= 100 {
		size = 14
	} else if count >= 10 {
		size = 12
	}
	text := strconv.Itoa(count)
	if count > 999 {
		text = o.More
	}
	root := ui.Box().Style(s.Width(t.Space(size+6)), s.Height(t.Space(size+6))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Role(ui.RoleGroup).Label(fmt.Sprintf(o.Label, count))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(root, s.Transform{Scale: 0.4}, 0)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		var ring ui.Path
		p.FillPath(ring.Circle(r.X+r.W/2, r.Y+r.H/2, r.W/2), s.Palette.Accent.Alpha(0.18))
	})
	return root.Children(func() {
		ui.Box().Style(s.Width(t.Space(size)), s.Height(t.Space(size))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Accent), s.BorderWidth(2), s.BorderColor(s.Palette.Background)).Children(func() {
			// TODO(mygo 1.0): .FontSize(t.Rem(0.62 + size*0.012)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .MaxWidth(t.Space(size - 2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			kit.Numeric(text).Style(s.FontSize(t.Rem(0.62+size*0.012)), s.FontWeight(s.Bold), s.TextColor(s.Palette.AccentText), s.NoShrink(true), s.MaxWidth(t.Space(size-2)), s.SingleLine(true))
		})
	})
}

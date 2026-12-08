package desktop

import (
	"fmt"
	"math"
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/typography"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Process is a running process; CPU is a percent.
type Process struct {
	Name, Icon string
	CPU        float64
	Memory     int64
}

// TaskManagerOptions word the table; CPU formats a percent.
type TaskManagerOptions struct{ Title, CPU string }

// TaskManager lists processes busiest first, with CPU and memory.
func TaskManager(procs []Process, o TaskManagerOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Processes")
	def(&o.CPU, "%.1f%%")
	names := make([]string, len(procs))
	for i, p := range procs {
		if p.Icon == "" || math.IsNaN(p.CPU) || p.CPU < 0 || p.CPU > 100 || p.Memory < 0 {
			panic(fmt.Sprintf("desktop: TaskManager process %q needs an icon, CPU 0 to 100 and memory of 0 or more", p.Name))
		}
		names[i] = p.Name
	}
	unique("TaskManager", names)
	sorted := slices.Clone(procs)
	slices.SortStableFunc(sorted, func(a, b Process) int {
		switch {
		case a.CPU > b.CPU:
			return -1
		case a.CPU < b.CPU:
			return 1
		}
		return 0
	})
	t := c.Theme()
	root := card().Role(ui.RoleTable).Label(o.Title)
	return root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(3), t.Space(4)), s.BorderColor(s.Palette.Border), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			tile("cpu", s.Palette.Accent, t.Space(8))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.92)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			kit.Chip(strconv.Itoa(len(procs)), s.Palette.TextMuted)
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Padding(t.Space(1), 0))
		list.Children(func() {
			for i, p := range sorted {
				c.Key(strconv.Quote(p.Name))
				ink := s.Palette.Accent
				switch {
				case p.CPU >= 50:
					ink = s.Palette.Danger
				case p.CPU >= 20:
					ink = s.Palette.Warning
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(4))).Role(ui.RoleRow)
				kit.Stagger(list, row, i).Children(func() {
					glyph(p.Icon, 16).Style(s.TextColor(s.Palette.TextMuted))
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					ui.Column().Style(s.Width(t.Space(18)), s.NoShrink(true), s.Gap(t.Space(0.5))).Children(func() {
						kit.Numeric(fmt.Sprintf(o.CPU, p.CPU)).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(ink), s.Width(s.Fill), s.TextAlign(s.End), s.SingleLine(true))
						bar := ui.Box().Style(s.Width(s.Fill), s.Height(t.Space(0.75)), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						fill := ui.AnimateTo(func() float32 { return float32(p.CPU / 100) }, ui.Smooth).Get()
						bar.Draw(func(pt *ui.Painter, r ui.Rect) {
							if fill > 0 {
								pt.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * fill, H: r.H}, ink, r.H/2)
							}
						})
					})
					typography.Bytes(p.Memory).Style(s.Font("monospace"), s.FontSize(t.Rem(0.72)), s.TextColor(s.Palette.TextMuted), s.Width(t.Space(18)), s.NoShrink(true), s.TextAlign(s.End), s.SingleLine(true))
				})
			}
		})
	})
}

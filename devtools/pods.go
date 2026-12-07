package devtools

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PodStatus is a container's state.
type PodStatus int

const (
	PodRunning PodStatus = iota
	PodPending
	PodFailed
	PodTerminating
)

// Pod is one container; CPU and Memory are 0..1.
type Pod struct {
	Name, Age   string
	Status      PodStatus
	Restarts    int
	CPU, Memory float64
}

// PodsOptions word the panel; Ready takes ready and total.
type PodsOptions struct {
	Title, Ready, Restarts, CPU, Memory string
	Statuses                            [4]string
}

// Pods lists containers with status and load.
func Pods(pods []Pod, o PodsOptions) ui.Element {
	c := ui.Current()
	if len(pods) == 0 {
		panic("devtools: Pods needs pods")
	}
	names := make([]string, len(pods))
	ready := 0
	for i, p := range pods {
		if p.Age == "" || p.Status < PodRunning || p.Status > PodTerminating || p.Restarts < 0 ||
			!finite(p.CPU) || !finite(p.Memory) || p.CPU < 0 || p.CPU > 1 || p.Memory < 0 || p.Memory > 1 {
			panic(fmt.Sprintf("devtools: Pods %q needs an age, a status, restarts of at least 0 and loads in 0..1", p.Name))
		}
		names[i] = p.Name
		if p.Status == PodRunning {
			ready++
		}
	}
	unique("Pods", names)
	def(&o.Title, "Pods")
	def(&o.Ready, "%d of %d ready")
	def(&o.Restarts, "%d restarts")
	def(&o.CPU, "CPU")
	def(&o.Memory, "Mem")
	for i, name := range [...]string{"Running", "Pending", "Failed", "Terminating"} {
		def(&o.Statuses[i], name)
	}
	t := c.Theme()
	inks := [...]s.Color{s.Palette.Success, s.Palette.Warning, s.Palette.Danger, s.Palette.TextMuted}
	load := func(v float64) s.Color {
		switch {
		case v >= 0.9:
			return s.Palette.Danger
		case v >= 0.7:
			return s.Palette.Warning
		}
		return s.Palette.Accent
	}
	root := card().Role(ui.RoleList)
	root.Children(func() {
		tone := s.Palette.Success
		if ready < len(pods) {
			tone = s.Palette.Warning
		}
		kit.CardHead("box", o.Title, func() { kit.Chip(fmt.Sprintf(o.Ready, ready, len(pods)), tone) })
		// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, p := range pods {
				ink := inks[p.Status]
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(p.Name)
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					d := ui.Box().Size(t.Space(2.5), t.Space(2.5)).Style(s.NoShrink(true), s.Radius(999))
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					d.Background(d.AnimateColor("ink", ink, ui.Snappy))
					if p.Status == PodPending {
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
						d.Style(ui.LiveOpacity(0.4 + 0.6*float32(d.Loop("pulse", 1200*time.Millisecond, ui.EaseInOut))))
					}
					// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						// TODO(mygo 1.0): .FontSize(t.Rem(0.78)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(p.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							// TODO(mygo 1.0): .TextColor(ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Statuses[p.Status]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
							dot()
							// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							kit.Muted(p.Age).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							if p.Restarts > 0 {
								dot()
								// TODO(mygo 1.0): .FontSize(t.Rem(0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Textf(o.Restarts, p.Restarts).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Warning), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					for _, m := range []struct {
						name string
						v    float64
					}{{o.CPU, p.CPU}, {o.Memory, p.Memory}} {
						// TODO(mygo 1.0): .Width(t.Space(16)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Gap(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Column().Style(s.Width(t.Space(16)), s.NoShrink(true), s.Gap(t.Space(0.75))).Children(func() {
							ui.Row().Style(s.Width(s.Fill)).Children(func() {
								// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Muted(m.name).Style(s.FontSize(t.Rem(0.62)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								// TODO(mygo 1.0): .FontSize(t.Rem(0.62)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								kit.Numeric(fmt.Sprintf("%.0f%%", m.v*100)).Style(s.FontSize(t.Rem(0.62)), s.NoShrink(true))
							})
							// TODO(mygo 1.0): .Height(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							meter(float32(m.v), load(m.v)).Style(s.Height(t.Space(1)))
						})
					}
				})
			}
		})
	})
	return root
}

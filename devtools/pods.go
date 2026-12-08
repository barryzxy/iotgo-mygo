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
	t := ui.Untrack(c.Theme)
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
	// 只在真有 pending 的 pod 时起一颗脉冲循环：没有它读，就不该有帧循环常驻。
	var beat *ui.Animated
	for _, p := range pods {
		if p.Status == PodPending {
			beat = ui.Loop(1200*time.Millisecond, ui.EaseInOut)
			break
		}
	}
	root.Children(func() {
		tone := s.Palette.Success
		if ready < len(pods) {
			tone = s.Palette.Warning
		}
		kit.CardHead("box", o.Title, func() { kit.Chip(fmt.Sprintf(o.Ready, ready, len(pods)), tone) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5)), s.Padding(t.Space(1.5)))
		list.Children(func() {
			for i, p := range pods {
				ink := inks[p.Status]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(p.Name)
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get()))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					d := ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.NoShrink(true), s.Radius(999))
					d.Style(s.Background(ui.AnimateColorTo(func() s.Color { return ink }, ui.Snappy).Get))
					if p.Status == PodPending && beat != nil {
						// 呼吸相位由上面那颗共享的 Loop 给，透明度只在绘制层按读数改。
						d.Style(ui.LiveOpacity(func() float32 { return 0.4 + 0.6*beat.Get() }))
					}
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
						ui.Text(p.Name).Style(s.Font("monospace"), s.FontSize(t.Rem(0.78)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.SingleLine(true))
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Text(o.Statuses[p.Status]).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.TextColor(ink), s.NoShrink(true))
							dot()
							kit.Muted(p.Age).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
							if p.Restarts > 0 {
								dot()
								ui.Textf(o.Restarts, p.Restarts).Style(s.FontSize(t.Rem(0.7)), s.TextColor(s.Palette.Warning), s.MinWidth(0), s.SingleLine(true))
							}
						})
					})
					for _, m := range []struct {
						name string
						v    float64
					}{{o.CPU, p.CPU}, {o.Memory, p.Memory}} {
						ui.Column().Style(s.Width(t.Space(16)), s.NoShrink(true), s.Gap(t.Space(0.75))).Children(func() {
							ui.Row().Style(s.Width(s.Fill)).Children(func() {
								kit.Muted(m.name).Style(s.FontSize(t.Rem(0.62)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								kit.Numeric(fmt.Sprintf("%.0f%%", m.v*100)).Style(s.FontSize(t.Rem(0.62)), s.NoShrink(true))
							})
							meter(float32(m.v), load(m.v)).Style(s.Height(t.Space(1)))
						})
					}
				})
			}
		})
	})
	return root
}

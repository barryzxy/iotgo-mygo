package project

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Sprint 是一个 sprint 完成的点数。
type Sprint struct {
	Name   string
	Points int
}

// VelocityOptions 给图表配文案；Average 取平均点数。
type VelocityOptions struct{ Title, Average string }

// Velocity shows points per sprint bars against their average.
func Velocity(sprints []Sprint, o VelocityOptions) ui.Element {
	c := ui.Current()
	if len(sprints) == 0 {
		panic("project: Velocity needs sprints")
	}
	def(&o.Title, "Velocity")
	def(&o.Average, "Avg %.0f pts")
	maxPoints, sum := 1, 0.0
	for _, sprint := range sprints {
		if sprint.Name == "" || sprint.Points < 0 {
			panic(fmt.Sprintf("project: Velocity %q has an invalid sprint %q", o.Title, sprint.Name))
		}
		maxPoints = max(maxPoints, sprint.Points)
		sum += float64(sprint.Points)
	}
	mean := sum / float64(len(sprints))
	t := ui.Untrack(c.Theme)
	barH := t.Space(30)
	root := card()
	root.Children(func() {
		kit.CardHead("chart-column", o.Title, func() { kit.Chip(fmt.Sprintf(o.Average, mean), s.Palette.Accent) })
		chart := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.End), s.Padding(t.Space(3)))
		chart.DrawOver(func(p *ui.Painter, r ui.Rect) {
			y := r.Y + t.Space(3) + t.Space(5) + barH*(1-float32(mean)/float32(maxPoints))
			for x := r.X + t.Space(3); x < r.X+r.W-t.Space(3); x += t.Space(2) {
				p.Line(x, y, min(x+t.Space(1), r.X+r.W-t.Space(3)), y, 1, s.Palette.TextMuted.Alpha(0.6))
			}
		})
		chart.Children(func() {
			for i, sprint := range sprints {
				latest := i == len(sprints)-1
				ink := s.Palette.Accent.Alpha(0.45)
				if latest {
					ink = s.Palette.Accent
				}
				ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Align(s.Center), s.Gap(t.Space(1))).Children(func() {
					kit.Numeric(fmt.Sprint(sprint.Points)).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.Height(t.Space(4)))
					well := ui.Box().Style(s.Width(s.Fill), s.MaxWidth(t.Space(10)), s.Height(barH))
					delay := time.Duration(i) * 50 * time.Millisecond
					frames := []ui.Keyframe{{Value: 0}}
					if delay > 0 {
						frames = append(frames, ui.Keyframe{At: delay})
					}
					// 只有入场是动画：错开由关键帧自带，绘制时与柱高相乘。
					rise := ui.Keyframes(append(frames, ui.Keyframe{At: delay + 600*time.Millisecond, Value: 1, Ease: ui.EaseOut}))
					// 柱高取自装配期就算好的 sprint.Points，读数里一个信号也没有，
					// AnimateTo 建好就到终值，所以只留个比例。
					share := float32(sprint.Points) / float32(maxPoints)
					// 绘制只吃缓存值：入场动画由下面那条 Effect 盯住，变化就重画。
					well.Draw(func(p *ui.Painter, r ui.Rect) {
						h := r.H * share * rise.Peek()
						p.Fill(ui.Rect{X: r.X, Y: r.Y + r.H - h, W: r.W, H: h}, ink, t.Space(1))
					})
					ui.Effect(func() { rise.Get(); well.Repaint() })
					kit.Muted(sprint.Name).Style(s.FontSize(t.Rem(0.65)), s.SingleLine(true), s.MinWidth(0))
				}).Key(i)
			}
		})
	})
	return root
}

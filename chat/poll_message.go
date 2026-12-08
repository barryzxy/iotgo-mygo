package chat

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PollMessageOptions tune a PollMessage.
type PollMessageOptions struct {
	// Total words the vote count, "%d" taking it.
	Total string
}

// PollMessage shows options with vote bars; bars grow.
func PollMessage(question string, options []string, votes *[]int, chosen *int, o PollMessageOptions) ui.Element {
	c := ui.Current()
	if question == "" || len(options) == 0 || votes == nil || len(*votes) != len(options) || chosen == nil || *chosen < -1 || *chosen >= len(options) {
		panic(fmt.Sprintf("chat: PollMessage %q needs a question, options, votes each and a choice or -1", question))
	}
	if *chosen >= 0 && (*votes)[*chosen] == 0 {
		panic(fmt.Sprintf("chat: PollMessage %q votes must cover the choice", question))
	}
	total := 0
	for _, v := range *votes {
		if v < 0 {
			panic(fmt.Sprintf("chat: PollMessage %q votes must not be negative", question))
		}
		total += v
	}
	def(&o.Total, "%d votes")
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.AlignSelf(s.Start), s.Width(t.Space(76)), s.Gap(t.Space(1.5)), s.Padding(t.Space(3)), s.Radius(t.Radius*2), s.Background(s.Palette.
		Surface), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).FocusGroup(ui.Vertical).Role(ui.RoleGroup).Label(question)
	// 票数和选中项是宿主的，镜像成信号；条子进场先长一次，投票后自己补到新比例。
	grow := ui.Keyframes([]ui.Keyframe{{Value: 0}, {At: 500 * time.Millisecond, Value: 1, Ease: ui.EaseOut}})
	counts := make([]*ui.Signal[int], len(options))
	for i := range counts {
		counts[i] = ui.NewSignal((*votes)[i])
	}
	sum := ui.NewSignal(total)
	picked := host(chosen)
	share := func(i int) float32 {
		all := sum.Get()
		if all <= 0 {
			return 0
		}
		return float32(counts[i].Get()) / float32(all)
	}
	root.Children(func() {
		ui.Text(question).Style(s.FontWeight(s.Bold))
		for i, opt := range options {
			if opt == "" {
				panic(fmt.Sprintf("chat: PollMessage %q options must not be empty", question))
			}
			bar := ui.AnimateTo(func() float32 { return share(i) }, ui.Smooth)
			b := kit.Press(ui.ButtonBase().Label(opt).Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2)), s.Radius(t.Radius)).Checked(func() bool { return picked.Get() == i })).Key(i)
			bHot := kit.Hover(b)
			b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				if picked.Get() == i {
					return s.Palette.Accent.Alpha(0.1)
				}
				return t.Background.Mix(t.SurfaceHover, unit(bHot.Get()))
			}, ui.Snappy).Get)).Style(s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			b.Draw(kit.Inside(t.Radius, func(p *ui.Painter, r ui.Rect) {
				if w := bar.Get() * grow.Get(); w > 0 {
					p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * w, H: r.H}, s.Palette.Accent.Alpha(0.18), t.Radius)
				}
			}))
			repaintOn(b, bar, grow)
			b.Children(func() {
				ui.Show(func() bool { return picked.Get() == i }, func() {
					ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.Accent))
				})
				ui.Text(opt).Style(s.Grow(1), s.SingleLine(true))
				kit.Numeric(func() string { return strconv.Itoa(int(share(i)*100+0.5)) + "%" }).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
			})
			b.OnClick(func() {
				prev := picked.Peek()
				if prev == i {
					return
				}
				if prev >= 0 {
					counts[prev].Update(func(v int) int { return v - 1 })
				} else {
					// 第一次投票：总票数加一。
					total++
					sum.Set(total)
				}
				counts[i].Update(func(v int) int { return v + 1 })
				for j := range counts {
					(*votes)[j] = counts[j].Peek()
				}
				picked.Set(i)
				sound.Play(sound.Select)
				kit.Log("PollMessage", "voted", "index", i)
			})
		}
		kit.Muted(func() string { return fmt.Sprintf(o.Total, sum.Get()) }).Style(s.FontSize(t.Rem(0.8))).ContentTransition(ui.ContentTransition{})
	})
	return root
}

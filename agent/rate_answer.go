package agent

import (
	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RateAnswerOptions name the question, actions and thanks.
type RateAnswerOptions struct {
	Question, Like, Dislike, Send, Thanks string
}

// RateAnswer takes a thumb, then a reason, then sends.
func RateAnswer(rating *int, reasons []string, reason *int, sent *bool, o RateAnswerOptions) (root, send ui.Element) {
	c := ui.Current()
	if rating == nil || *rating < -1 || *rating > 1 || reason == nil || *reason < -1 || *reason >= len(reasons) || sent == nil {
		panic("agent: RateAnswer needs a rating from -1 to 1, a reason or -1 and sent")
	}
	seen := map[string]bool{}
	for _, r := range reasons {
		if r == "" || seen[r] {
			panic("agent: RateAnswer reasons must be unique and not empty")
		}
		seen[r] = true
	}
	def(&o.Question, "Was this answer helpful?")
	def(&o.Like, "Helpful")
	def(&o.Dislike, "Not helpful")
	def(&o.Send, "Send feedback")
	def(&o.Thanks, "Thanks for the feedback")
	t := ui.Untrack(c.Theme)
	// 三个值都照宿主镜像成信号：岛只负责结构（要不要长出 chip 排），读数交给绑定。
	// 视图只装配一轮，把 *rating / *reason 当成一次性读出来的定值：勾选与 Disabled 靠岛
	// 重建碰巧还跟得上，但四条补间的目标只在创建那一轮算一次，巡检把它们报成 never run
	// again。眼下看不出来只是因为每次变化都重建了岛，一旦重建条件收窄高亮就停在旧值。
	ratingSig := kit.MirrorPtr(rating)
	reasonSig := kit.MirrorPtr(reason)
	sentSig := kit.MirrorPtr(sent)
	rgen := listGen()
	refresh := func() { bumpList(rgen) }
	// 岛的重建改由信号驱动：这三个值只有镜像一个入口，不必再各自轮询指针。
	ui.Watch(ratingSig.Get, func(_, _ int) { refresh() })
	ui.Watch(reasonSig.Get, func(_, _ int) { refresh() })
	ui.Watch(sentSig.Get, func(_, _ bool) { refresh() })
	root = ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3)), s.Radius(t.Radius), s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.
		Border)).Role(ui.RoleGroup).Label(o.Question)
	root.Children(func() {
		ui.DynamicOn(rgen.Get, func(int) {
			if sentSig.Peek() {
				done := ui.Row().Key("sent").Style(s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.Success))
				kit.Arrive(done, s.Transform{Scale: 0.9}, 0).Children(func() {
					ui.Icon(icon.Must("circle-check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					ui.Text(o.Thanks).Style(s.FontWeight(s.Bold))
				})
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
				ui.Text(o.Question).Style(s.FontSize(t.Rem(0.9)), s.Grow(1), s.MinWidth(0))
				up := round(o.Like, "thumbs-up").Checked(func() bool { return ratingSig.Get() == 1 })
				down := round(o.Dislike, "thumbs-down").Checked(func() bool { return ratingSig.Get() == -1 })
				up.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(ratingSig.Get() == 1)) }, ui.Snappy).Get))
				down.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(ratingSig.Get() == -1)) }, ui.Snappy).Get))
				up.OnClick(func() {
					vote(ratingSig, 1)
					reasonSig.Set(-1)
					refresh()
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("RateAnswer", "rating", ratingSig.Peek())
				})
				down.OnClick(func() {
					vote(ratingSig, -1)
					reasonSig.Set(-1)
					refresh()
					root.SetChanged()
					sound.Play(sound.Toggle)
					kit.Log("RateAnswer", "rating", ratingSig.Peek())
				})
			})
			if ratingSig.Peek() == 0 {
				return
			}
			if len(reasons) > 0 {
				chips := ui.Row().Key(ratingSig.Peek()).Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(1.5))).FocusGroup(ui.Horizontal)
				kit.Arrive(chips, s.Transform{Y: t.Space(1)}, 0).Children(func() {
					for i, r := range reasons {
						on := func() bool { return reasonSig.Get() == i }
						b := kit.Press(ui.ButtonBase().Label(r).Style(s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999)).Checked(on))
						bHot := wireHover(b)
						b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
						// Palette tokens mix as black: resolve the accent before the wash mixes it.
						b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
							return t.Background.Mix(t.Resolve(s.Palette.Accent).Alpha(0.12), unit(on())).Mix(t.SurfaceHover, 0.5*unit(bHot.Get() && !on()))
						}, ui.Snappy).Get))
						b.Children(func() {
							ui.Text(r).Style(s.FontSize(t.Rem(0.85)), s.NoShrink(true), s.MaxWidth(t.Space(60)))
						})
						b.OnClick(func() {
							if !on() {
								reasonSig.Set(i)
								refresh()
								root.SetChanged()
								sound.Play(sound.Select)
								kit.Log("RateAnswer", "reason", "index", i)
							}
						})
					}
				})
			}
			// ready 也是现问的：一颗原因没挑，Send 就得是禁用态，点了 chip 当场能按。
			ready := func() bool { return len(reasons) == 0 || reasonSig.Get() >= 0 }
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.AlignSelf(s.End), s.Direction(s.Horizontal), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(3)), s.Radius(t.Radius))).Disabled(func() bool { return !ready() })
			sendHot := wireHover(send)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.SurfaceHover.Mix(t.Accent.Mix(t.AccentHover, unit(sendHot.Get())), unit(ready()))
			}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.AccentText, unit(ready())) }, ui.Snappy).Get)).Children(func() {
				ui.Icon(icon.Must("send")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
				ui.Text(o.Send).Style(s.FontWeight(s.Bold), s.NoShrink(true))
			})
			kit.Arrive(send, s.Transform{Y: t.Space(1)}, 0)
			send.OnClick(func() {
				if !sentSig.Peek() && ratingSig.Peek() != 0 && ready() {
					sentSig.Set(true)
					refresh()
					root.SetChanged()
					sound.Play(sound.Send)
					kit.Log("RateAnswer", "sent", "rating", ratingSig.Peek())
				}
			})
		})
	})
	return root, send
}

// vote sets or clears a rating. It writes the mirror, which takes care of
// landing the value back on the host's field.
func vote(rating *ui.Signal[int], v int) {
	if rating.Peek() == v {
		rating.Set(0)
	} else {
		rating.Set(v)
	}
}

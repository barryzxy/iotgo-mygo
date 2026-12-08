package project

import (
	"fmt"
	"math"
	"slices"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// VoteOptions word the card; Vote formats each button's label.
type VoteOptions struct{ Title, Vote, Total, One, Top string }

// Vote adds dot votes on cards; cue Pop.
func Vote(cards []string, votes *[]int, o VoteOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Dot vote")
	def(&o.Vote, "Vote for %s")
	def(&o.Total, "%d votes")
	def(&o.One, "1 vote")
	def(&o.Top, "Top")
	if len(cards) == 0 || votes == nil || len(*votes) != len(cards) {
		panic(fmt.Sprintf("project: Vote %q needs one count per card", o.Title))
	}
	unique("Vote", cards)
	total, top := 0, 0
	for i, n := range *votes {
		if n < 0 || total > math.MaxInt-n {
			panic(fmt.Sprintf("project: Vote %q has an invalid count %d for %q", o.Title, n, cards[i]))
		}
		total += n
		top = max(top, n)
	}
	t := ui.Untrack(c.Theme)
	// 票数改的是宿主切片：总数、榜首与每张卡的圆点都读这条版本号，
	// 投完推一格屏幕才跟着换（1.0 的视图只装配一次）。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// at 每次现查卡片在位次里的下标：宿主换过顺序后，装配时的下标就投给了别人。
	at := func(text string) int {
		return slices.IndexFunc(cards, func(card string) bool { return card == text })
	}
	// tally 现算总数与榜首，chip 与「Top」章共用这一份；开头读 rev 才成为依赖。
	tally := func() (sum, lead int) {
		rev.Get()
		for _, n := range *votes {
			sum += n
			lead = max(lead, n)
		}
		return sum, lead
	}
	root := card()
	root.Children(func() {
		kit.CardHead("vote", o.Title, func() {
			// 计数字随 rev 重做：1.0 的 Chip 是被动件，数字定在构造时。
			ui.Dynamic(func() {
				sum, _ := tally()
				count := fmt.Sprintf(o.Total, sum)
				if sum == 1 {
					count = o.One
				}
				kit.Chip(count, s.Palette.Accent)
			})
		})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Padding(t.Space(2.5)))
		list.Children(func() {
			for i, text := range cards {
				// n 跟着宿主的票数走，lead 要跟全场比，两者一起随 rev 刷新。
				n := func() int {
					rev.Get()
					if j := at(text); j >= 0 {
						return (*votes)[j]
					}
					return 0
				}
				lead := func() bool {
					_, top := tally()
					return n() > 0 && n() == top
				}
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius)).Key(text)

				row.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(lead())) }, ui.Snappy).Get))
				row.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(s.Palette.Accent.Alpha(0.06), unit(lead())) }, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
							ui.Text(text).Style(s.FontSize(t.Rem(0.82)), s.Grow(1), s.MinWidth(0))
							ui.Show(lead, func() {
								kit.Arrive(kit.Chip(o.Top, s.Palette.Accent), s.Transform{Scale: 0.7}, 0)
							})
						})
						// 圆点的个数随票数变：结构切换交给 Dynamic，最多画五颗，余数补 +n。
						ui.Dynamic(func() {
							ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center)).Children(func() {
								for d := range min(n(), 5) {
									kit.Arrive(ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(999), s.Background(s.Palette.Accent)), s.Transform{Scale: 0.3}, 0).Key(d)
								}
								if n() > 5 {
									kit.Muted(fmt.Sprintf("+%d", n()-5)).Style(s.FontSize(t.Rem(0.7)), s.NoShrink(true))
								}
							})
						})
					})
					kit.Numeric(func() string { return fmt.Sprint(n()) }).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.NoShrink(true), s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(lead())) }, ui.Snappy).Get))
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Vote, text)).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(func() bool {
						sum, _ := tally()
						return sum == math.MaxInt || n() == math.MaxInt
					}))
					bHot := kit.Hover(
						b)

					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return s.Palette.Accent.Alpha(0.12).Mix(s.Palette.Accent.Alpha(0.22), unit(bHot.Get()))
					}, ui.Snappy).Get))
					b.Style(s.TextColor(s.Palette.Accent)).Children(func() { glyph("plus", 16) })
					b.OnClick(func() {
						j := at(text)
						if j < 0 || (*votes)[j] == math.MaxInt {
							return
						}
						(*votes)[j]++
						bump()
						sound.Play(sound.Pop)
						kit.Log("Vote", "voted", "index", j, "count", (*votes)[j])
					})
				})
			}
		})
	})
	return root
}

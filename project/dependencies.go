package project

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Link is one dependency: an issue key, title and status.
type Link struct {
	Key, Title string
	Status     TaskStatus
}

// DependenciesOptions word the card; Open counts unfinished blockers.
type DependenciesOptions struct{ Title, BlockedBy, Blocks, None, Open, Clear string }

// Dependencies shows blocked-by and blocks links; cue Open.
func Dependencies(blockedBy, blocks []Link, opened *string, o DependenciesOptions) ui.Element {
	c := ui.Current()
	if opened == nil {
		panic("project: Dependencies needs opened state")
	}
	def(&o.Title, "Dependencies")
	def(&o.BlockedBy, "Blocked by")
	def(&o.Blocks, "Blocks")
	def(&o.None, "None")
	def(&o.Open, "%d blocking")
	def(&o.Clear, "Unblocked")
	open := 0
	for _, group := range [][]Link{blockedBy, blocks} {
		keys := make([]string, len(group))
		for i, link := range group {
			if link.Title == "" || link.Status > Done {
				panic(fmt.Sprintf("project: Dependencies %q has an invalid link %q", o.Title, link.Key))
			}
			keys[i] = link.Key
		}
		unique("Dependencies", keys)
	}
	for _, link := range blockedBy {
		if link.Status != Done {
			open++
		}
	}
	t := ui.Untrack(c.Theme)
	root := card()
	root.Children(func() {
		kit.CardHead("git-branch", o.Title, func() {
			if open > 0 {
				kit.Chip(fmt.Sprintf(o.Open, open), s.Palette.Danger)
			} else {
				kit.Chip(o.Clear, s.Palette.Success)
			}
		})
		body := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(2.5), t.Space(2), t.Space(3), t.Space(2)))
		body.Children(func() {
			groups := []struct {
				name, glyph string
				ink         s.Color
				links       []Link
			}{{o.BlockedBy, "octagon-x", s.Palette.Danger, blockedBy}, {o.Blocks, "arrow-right", s.Palette.Accent, blocks}}
			for g, group := range groups {
				ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).Children(func() {
					ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1)), s.TextColor(group.ink)).Children(func() {
						glyph(group.glyph, 14)
						ui.Text(group.name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true))
						kit.Muted(fmt.Sprint(len(group.links))).Style(s.FontSize(t.Rem(0.7)))
					})
					if len(group.links) == 0 {
						kit.Muted(o.None).Style(s.FontSize(t.Rem(0.8)), s.Padding(t.Space(1), t.Space(1)))
					}
					list := ui.Column().Style(s.Width(s.Fill))
					list.Children(func() {
						for i, link := range group.links {
							b := kit.Press(ui.ButtonBase().Label(link.Key).Role(ui.RoleLink).Style(s.Width(s.Fill), s.Align(s.Stretch), s.Padding(t.Space(1.5), t.Space(1)), s.Radius(t.Radius))).Key(link.Key)
							bHot := kit.Hover(
								b)

							b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())) }, ui.Snappy).Get))
							// 悬停时右移的那一下是一条跟着 bHot 走的动画值：目标在
							// 函数里读信号，1.0 才会在悬停变化时重新瞄准。
							nudge := ui.AnimateTo(func() float32 { return t.Space(0.75) * unit(bHot.Get()) }, ui.Snappy)
							kit.Stagger(list, b, i).Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
									name, ink := statusLook(t, link.Status)
									glyph(name, 14).Style(s.TextColor(ink))
									kit.Muted(link.Key).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true))
									text := ui.Text(link.Title).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
									if link.Status == Done {
										text.Style(s.Strikethrough(true), s.TextColor(s.Palette.TextMuted))
									}
									// 位移在 1.0 是样式属性，动画值以 Get 方法值接进去。
									glyph("chevron-right", 14).Style(s.TextColor(s.Palette.TextMuted), s.X(nudge.Get))
								})
							})
							b.OnClick(func() {
								*opened = link.Key

								sound.Play(sound.Open)
								kit.Log("Dependencies", "opened")
							})
						}
					})
				}).Key(g)
			}
		})
	})
	return root
}

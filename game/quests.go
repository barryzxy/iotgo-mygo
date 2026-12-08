package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuestStep is one objective of a quest.
type QuestStep struct {
	Text string
	Done bool
}

// Quest is one quest; Text and Reward are optional.
type Quest struct {
	Title, Text, Reward string
	Steps               []QuestStep
}

// QuestsOptions word the log; Track and Untrack take a title.
type QuestsOptions struct{ Title, Track, Untrack, Done, Steps string }

// Quests is a quest log; tracking plays Select.
func Quests(quests []Quest, tracked *string, o QuestsOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Quests")
	if tracked == nil || len(quests) == 0 {
		panic(fmt.Sprintf("game: Quests %q needs quests and a tracked title", o.Title))
	}
	titles := make([]string, len(quests))
	for i, q := range quests {
		if len(q.Steps) == 0 {
			panic(fmt.Sprintf("game: Quests %q needs steps", q.Title))
		}
		titles[i] = q.Title
	}
	unique("Quests", titles)
	def(&o.Track, "Track %s")
	def(&o.Untrack, "Stop tracking %s")
	def(&o.Done, "Complete")
	def(&o.Steps, "%d of %d")
	t := ui.Untrack(c.Theme)
	// 被追踪的标题住进信号：边框、底色、按钮都跟着它走。
	trk := ui.NewSignal(*tracked)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		kit.CardHead("scroll", o.Title, func() { kit.Chip(fmt.Sprint(len(quests)), style.Palette.Accent) })
		list := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)))
		list.Children(func() {
			for i, q := range quests {
				done := 0
				for _, s := range q.Steps {
					if s.Done {
						done++
					}
				}
				whole := done == len(q.Steps)
				on := func() bool { return trk.Get() == q.Title }
				box := ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Padding(t.Space(3)), style.Radius(t.Radius)).Key(q.Title)
				box.Style(style.BorderWidth(1), style.BorderColor(ui.AnimateColorTo(func() style.Color { return t.Border.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
				box.Style(style.Background(ui.AnimateColorTo(func() style.Color { return t.Background.Mix(t.Accent.Alpha(0.05), unit(on())) }, ui.Snappy).Get))
				kit.Stagger(list, box, i).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2.5)), style.Align(style.Center)).Children(func() {
						ink := style.Palette.Accent
						if whole {
							ink = style.Palette.Success
						}
						tile("scroll", ink, t.Space(8))
						ui.Text(q.Title).Style(style.FontSize(t.Rem(0.85)), style.FontWeight(style.Bold), style.Grow(1), style.MinWidth(0), style.SingleLine(true))
						if whole {
							kit.Chip(o.Done, style.Palette.Success)
						} else {
							kit.Chip(fmt.Sprintf(o.Steps, done, len(q.Steps)), style.Palette.Accent)
						}
						label := func() string {
							if on() {
								return fmt.Sprintf(o.Untrack, q.Title)
							}
							return fmt.Sprintf(o.Track, q.Title)
						}
						b := kit.Press(ui.ButtonBase().Label(label).Style(style.Width(t.Space(8)), style.Height(t.Space(8))).Style(style.Align(style.Center), style.Justify(style.Center), style.Radius(999), style.NoShrink(true)).Checked(on))
						bHot := kit.Hover(
							b)

						b.Style(style.Background(ui.AnimateColorTo(func() style.Color {
							return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(t.Accent.Alpha(0.15), unit(on()))
						}, ui.Snappy).Get))
						b.Children(func() {
							glyph("map-pin", 16).Style(style.TextColor(
								ui.AnimateColorTo(func() style.Color { return t.TextMuted.Mix(t.Accent, unit(on())) }, ui.Snappy).Get))
						})
						b.OnClick(func() {
							if on() {
								*tracked = ""
							} else {
								*tracked = q.Title
							}
							trk.Set(*tracked)
							root.SetChanged()
							sound.Play(sound.Select)
							kit.Log("Quests", "tracked", "index", i, "on", on())
						})
					})
					if q.Text != "" {
						kit.Muted(q.Text).Style(style.FontSize(t.Rem(0.75)), style.Width(style.Fill), style.Wrap(true))
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(t.Space(1))).Children(func() {
						for _, s := range q.Steps {
							ui.Row().Style(style.Width(style.Fill), style.Gap(t.Space(2)), style.Align(style.Center)).Key(s.Done).Children(func() {
								if s.Done {
									kit.Arrive(glyph("circle-check", 14).Style(style.TextColor(style.Palette.Success)), style.Transform{Scale: 0.5}, 0)
								} else {
									glyph("circle", 14).Style(style.TextColor(style.Palette.TextMuted))
								}
								text := ui.Text(s.Text).Style(style.FontSize(t.Rem(0.75)), style.Grow(1), style.MinWidth(0))
								if s.Done {
									text.Style(style.TextColor(style.Palette.TextMuted))
								}
							})
						}
					})
					meter(float32(done)/float32(len(q.Steps)), t.Accent.Mix(t.Success, unit(whole))).Style(style.Height(t.Space(1.25)))
					if q.Reward != "" {
						ui.Row().Style(style.Gap(t.Space(1.5)), style.Align(style.Center)).Children(func() {
							glyph("gift", 14).Style(style.TextColor(style.Palette.Warning))
							ui.Text(q.Reward).Style(style.FontSize(t.Rem(0.72)), style.FontWeight(style.Bold), style.TextColor(style.Palette.Warning), style.MinWidth(0))
						})
					}
				})
			}
		})
	})
	return root
}

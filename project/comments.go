package project

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Comment is one issue comment; When is optional.
type Comment struct {
	Author, Text, When string
}

// CommentsOptions are the comment labels; Author signs new comments.
type CommentsOptions struct{ Title, Placeholder, Send, Author, Empty string }

// Comments shows a thread with composer; cue Send.
func Comments(comments *[]Comment, draft *string, o CommentsOptions) (root, send ui.Element) {
	c := ui.Current()
	if comments == nil || draft == nil {
		panic("project: Comments needs comments and draft")
	}
	for i, comment := range *comments {
		if comment.Author == "" || comment.Text == "" {
			panic(fmt.Sprintf("project: Comments has an invalid comment %d", i))
		}
	}
	def(&o.Title, "Comments")
	def(&o.Placeholder, "Write a comment")
	def(&o.Send, "Send")
	def(&o.Author, "You")
	def(&o.Empty, "No comments yet")
	t := ui.Untrack(c.Theme)
	root = card()
	// draft 是宿主的 *string 在 1.0 里的样子：输入框只认信号，发送后再由信号
	// 写回宿主，界面上读草稿也一律读这条信号。
	draftSig := ptrString(draft)
	// 视图在 1.0 只装配一次：发完一条改的是宿主切片，线程、空态与计数都读
	// 这条版本号，推一格才换得动屏幕。
	rev := ui.NewSignal(0)
	bump := func() { rev.Set(rev.Peek() + 1) }
	// 回车与发送键共用这一手：1.0 里没有「事后再看有没有新草稿」的时机，落盘
	// 只能写在事件回调里；草稿信号清空后经 Watch 写回宿主指针。
	sendIt := func(text string) {
		if text == "" {
			return
		}
		*comments = append(*comments, Comment{Author: o.Author, Text: text})
		draftSig.Set("")
		bump()
		sound.Play(sound.Send)
		kit.Log("Comments", "sent", "runes", utf8.RuneCountInString(text))
	}
	root.Children(func() {
		kit.CardHead("messages-square", o.Title, func() {
			// 计数随 rev 重做：1.0 的 Chip 是被动件，数字定在构造时。
			ui.Dynamic(func() {
				rev.Get()
				kit.Chip(fmt.Sprint(len(*comments)), s.Palette.TextMuted)
			})
		})
		thread := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Padding(t.Space(3)))
		thread.Children(func() {
			ui.Show(func() bool {
				rev.Get()
				return len(*comments) == 0
			}, func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.TextColor(s.Palette.TextMuted)).Children(func() {
					glyph("message-square-dashed", 16)
					ui.Text(o.Empty).Style(s.FontSize(t.Rem(0.8)))
				})
			})
			// 线程只追加：按位次认行，发一条就在末尾添一行，早先的行不动。
			ui.For(func() []int {
				rev.Get()
				out := make([]int, len(*comments))
				for i := range out {
					out[i] = i
				}
				return out
			}, func(i int) int { return i }, func(i int) {
				comment := (*comments)[i]
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2.5)), s.Align(s.Start)).Key(i)
				kit.Stagger(thread, row, i).Children(func() {
					display.Avatar(comment.Author, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.FontSize(t.Rem(0.65)))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(1))).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
							ui.Text(comment.Author).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
							if comment.When != "" {
								kit.Muted(comment.When).Style(s.FontSize(t.Rem(0.7)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
							}
						})
						ui.Text(comment.Text).Style(s.FontSize(t.Rem(0.8)), s.Width(s.Fill), s.Padding(t.Space(2), t.Space(2.5)), s.Radius(t.Radius), s.Background(s.Palette.
							SurfaceHover.Alpha(0.6)))
					})
				})
			})
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(2.5), t.Space(3)), s.BorderColor(s.Palette.
			Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			display.Avatar(o.Author, nil).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.FontSize(t.Rem(0.6)))
			field := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Padding(t.Space(1), t.Space(2.5)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
			field.Children(func() {
				// Label 与 Style 返回的是 ui.Element，会把带 OnTextKey 的输入框
				// 句柄「降级」，所以事件先挂，样式后写。
				in := ui.TextInputBase(draftSig)
				in.Placeholder(o.Placeholder)
				// 回车发送与按发送键走同一条路：1.0 的视图只装配一次，没有「事后
				// 再看一眼有没有新草稿」的机会，发送动作必须在事件里就地完成。
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					sendIt(strings.TrimSpace(k.Text()))
					k.SetText("")
					return true
				})
				in.Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
				// 焦点与草稿都在信号里，边框色读它们即可，不再每帧问控件。
				field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
			})
			send = kit.Press(ui.ButtonBase().Label(o.Send).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.TextColor(s.Palette.
				AccentText)).Disabled(func() bool { return strings.TrimSpace(draftSig.Get()) == "" }))
			sendHot := kit.Hover(send)
			send.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(sendHot.Get()))
			}, ui.Snappy).Get))
			send.Children(func() { glyph("send", 14) })
			send.OnClick(func() { sendIt(strings.TrimSpace(draftSig.Get())) })
		})
	})
	return root, send
}

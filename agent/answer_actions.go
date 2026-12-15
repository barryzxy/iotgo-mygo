package agent

import (
	"github.com/barryzxy/iotgo-mygo/button"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// AnswerActionsOptions name the actions.
type AnswerActionsOptions struct {
	Copy, Retry, Like, Dislike string
}

// AnswerActions are copy, retry, like and dislike.
func AnswerActions(text string, vote *int, o AnswerActionsOptions) (root, copy, retry ui.Element) {
	c := ui.Current()
	if text == "" || vote == nil || *vote < -1 || *vote > 1 {
		panic("agent: AnswerActions needs text and a vote from -1 to 1")
	}
	def(&o.Copy, "Copy")
	def(&o.Retry, "Retry")
	def(&o.Like, "Like")
	def(&o.Dislike, "Dislike")
	t := ui.Untrack(c.Theme)
	// 投票映成信号：两颗的勾选与墨色都现问它，点一下当场换，宿主从别处
	// 改了历史投票（恢复会话、拉回服务端的值）也跟得上。视图只装配一轮，把
	// *vote == 1 与 up / down 一次定下，这两处就一起冻住（探针实测两条补间被
	// 巡检报成 never run again，而 root.SetChanged() 只通知宿主，不重跑子树）。
	voteSig := kit.MirrorPtr(vote)
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5))).Role(ui.RoleGroup)
	var like, dislike ui.Element
	root.Children(func() {
		copy = button.CopyButton(o.Copy, text)
		retry = round(o.Retry, "rotate-cw")
		like = round(o.Like, "thumbs-up").Checked(func() bool { return voteSig.Get() == 1 })
		dislike = round(o.Dislike, "thumbs-down").Checked(func() bool { return voteSig.Get() == -1 })
	})
	retry.OnClick(func() {
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("AnswerActions", "retry")
	})
	pick := func(v int, name string) {
		if voteSig.Peek() == v {
			voteSig.Set(0)
		} else {
			voteSig.Set(v)
		}
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("AnswerActions", name, "vote", voteSig.Peek())
	}
	like.OnClick(func() {
		pick(1, "like")
	})
	dislike.OnClick(func() {
		pick(-1, "dislike")
	})
	// 墨色也是现问的：挑中才用强调色，否则哑色；写成定值的话点了也不换色。
	up := func() s.Color {
		if voteSig.Get() == 1 {
			return s.Palette.Accent
		}
		return s.Palette.TextMuted
	}
	down := func() s.Color {
		if voteSig.Get() == -1 {
			return s.Palette.Accent
		}
		return s.Palette.TextMuted
	}
	like.Style(s.TextColor(ui.AnimateColorTo(up, ui.Snappy).Get))
	dislike.Style(s.TextColor(ui.AnimateColorTo(down, ui.Snappy).Get))
	return root, copy, retry
}

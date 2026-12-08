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
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root = ui.Row().Style(s.AlignSelf(s.Start), s.Gap(t.Space(0.5))).Role(ui.RoleGroup)
	var like, dislike ui.Element
	root.Children(func() {
		copy = button.CopyButton(o.Copy, text)
		retry = round(o.Retry, "rotate-cw")
		like = round(o.Like, "thumbs-up").Checked(*vote == 1)
		dislike = round(o.Dislike, "thumbs-down").Checked(*vote == -1)
	})
	retry.OnClick(func() {
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("AnswerActions", "retry")
	})
	pick := func(v int, name string) {
		if *vote == v {
			*vote = 0
		} else {
			*vote = v
		}
		root.SetChanged()
		sound.Play(sound.Pop)
		kit.Log("AnswerActions", name, "vote", *vote)
	}
	like.OnClick(func() {
		pick(1, "like")
	})
	dislike.OnClick(func() {
		pick(-1, "dislike")
	})
	up, down := s.Palette.TextMuted, s.Palette.TextMuted
	if *vote == 1 {
		up = s.Palette.Accent
	}
	if *vote == -1 {
		down = s.Palette.Accent
	}
	like.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return up }, ui.Snappy).Get))
	dislike.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return down }, ui.Snappy).Get))
	return root, copy, retry
}

package project

import (
	"fmt"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// QuickAddOptions word the field, due chip and note.
type QuickAddOptions struct{ Placeholder, Add, Due, Added, NoDue, DateFormat string }

// QuickAdd enters a task with parsed due; cue Pop.
func QuickAdd(title *string, due *time.Time, created *bool, o QuickAddOptions) (root, add ui.Element) {
	c := ui.Current()
	if title == nil || due == nil || created == nil {
		panic("project: QuickAdd needs title, due, and state")
	}
	def(&o.Placeholder, "Task and due")
	def(&o.Add, "Add")
	def(&o.Due, "Due %s")
	def(&o.Added, "Added · %s")
	def(&o.NoDue, "no due date")
	def(&o.DateFormat, "Mon, Jan 2")
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(2)), s.Padding(t.Space(2.5)))
	// 标题与「加过一条」的回执各一条信号：输入框只认信号，回执还要能自己出现。
	titleSig := ptrString(title)
	note := ui.NewSignal[string]("")
	// 日期解析放在函数里读标题信号：标题一变就重算，日期片与添加动作都认这一份。
	dueOf := func() time.Time { return parseQuickDue(c.Now(), titleSig.Get()) }
	dueText := ui.NewMemo(func() string { return dueOf().Format(o.DateFormat) })
	// 回车与按钮共用一个回落：1.0 没有「事后轮询 Clicked」的时机，落盘必须
	// 写在事件里；回执写进信号，Show 那一行才会自己浮出来。
	addIt := func() {
		*due = dueOf()
		*created = true
		when := o.NoDue
		if !due.IsZero() {
			when = fmt.Sprintf(o.Due, due.Format(o.DateFormat))
		}
		note.Set(fmt.Sprintf(o.Added, when))
		sound.Play(sound.Pop)
		kit.Log("QuickAdd", "added", "hasDue", !due.IsZero())
	}
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			field := ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(1.5), t.Space(2.5)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
				Border))
			field.Children(func() {
				glyph("circle-plus", 16).Style(s.TextColor(s.Palette.TextMuted))
				// Label 与 Style 返回的是 ui.Element，会把带 OnTextKey 的句柄降级，
				// 所以事件先挂、样式后写。
				in := ui.TextInputBase(titleSig)
				in.Placeholder(o.Placeholder)
				in.OnTextKey(func(k ui.TextKey) bool {
					if k.Key != ui.KeyEnter || strings.TrimSpace(k.Text()) == "" {
						return false
					}
					addIt()
					return true
				})
				in.OnChange(func() {
					note.Set("")
				})
				in.Label(o.Placeholder).Style(s.Grow(1), s.MinWidth(0))
				field.Style(s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(in.Focused())) }, ui.Snappy).Get))
				// 有日期就挂日期片，没有就退回回车提示：这是结构切换，交给 ui.Show。
				ui.Show(func() bool { return !dueOf().IsZero() }, func() {
					chip := ui.Row().Style(s.NoShrink(true), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.Background(s.Palette.
						Accent.Alpha(0.12)), s.TextColor(s.Palette.
						Accent))
					kit.Arrive(chip, s.Transform{Scale: 0.7}, 0).Children(func() {
						glyph("calendar", 12)
						ui.Textf(o.Due, dueText).Style(s.FontSize(t.Rem(0.7)), s.FontWeight(s.Bold), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{})
					})
				}, func() {
					glyph("corner-down-left", 14).Style(s.TextColor(s.Palette.TextMuted))
				})
			})
			add = kit.Press(ui.ButtonBase().Label(o.Add).Style(s.Padding(t.Space(2), t.Space(3.5)), s.Radius(t.Radius), s.NoShrink(true), s.TextColor(s.Palette.
				AccentText)).Disabled(func() bool { return strings.TrimSpace(titleSig.Get()) == "" }))
			addHot := kit.Hover(add)
			add.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return t.Accent.Mix(t.AccentHover, unit(addHot.Get()))
			}, ui.Snappy).Get))
			add.Children(func() {
				ui.Text(o.Add).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
			add.OnClick(addIt)
		})
		// 回执只在有字时占一行，字本身跟着信号。
		ui.Show(func() bool { return note.Get() != "" }, func() {
			row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(0, t.Space(1)), s.TextColor(s.Palette.Success))
			kit.Arrive(row, s.Transform{Y: t.Space(1)}, 0).Children(func() {
				glyph("circle-check", 14)
				ui.Text(note.Get).Style(s.FontSize(t.Rem(0.75)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			})
		})
	})
	return root, add
}

func parseQuickDue(now time.Time, title string) time.Time {
	text := strings.ToLower(strings.TrimSpace(title))
	for _, field := range strings.Fields(text) {
		switch field {
		case "today":
			return now
		case "tomorrow":
			return now.AddDate(0, 0, 1)
		default:
			if parsed, err := time.ParseInLocation("2006-01-02", field, now.Location()); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}

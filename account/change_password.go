package account

import (
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PasswordChange is one password change form.
type PasswordChange struct {
	Current, New string
}

// ChangePasswordOptions word the form and its two rules.
type ChangePasswordOptions struct{ Title, Current, New, Submit, Long, Different, Changed string }

// ChangePassword changes the current password; cue Success.
func ChangePassword(value *PasswordChange, o ChangePasswordOptions) (root, submit ui.Element) {
	c := ui.Current()
	if value == nil {
		panic("account: ChangePassword needs a value")
	}
	def(&o.Title, "Change password")
	def(&o.Current, "Current password")
	def(&o.New, "New password")
	def(&o.Submit, "Update password")
	def(&o.Long, "At least 8 characters")
	def(&o.Different, "Different from the current one")
	def(&o.Changed, "Password updated")
	t := ui.Untrack(c.Theme)
	root = card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// 规则与提交按钮读字段信号：输入变了信号才动，绑定才重跑。
	currentText := ptrString(&value.Current)
	newText := ptrString(&value.New)
	long := func() bool { return utf8.RuneCountInString(newText.Get()) >= 8 }
	different := func() bool { return newText.Get() != "" && newText.Get() != currentText.Get() }
	valid := func() bool { return currentText.Get() != "" && long() && different() }
	done := ui.NewSignal[bool](false)
	root.Children(func() {
		head("lock-keyhole", o.Title, "")
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Children(func() {
			curEl := fieldSignal(o.Current, "lock", currentText, true)
			newEl := fieldSignal(o.New, "lock-keyhole", newText, true)
			resetDone := func() { done.Set(false) }
			curEl.OnChange(resetDone)
			newEl.OnChange(resetDone)
		})
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Children(func() {
			for i, rule := range []struct {
				text string
				ok   func() bool
			}{{o.Long, long}, {o.Different, different}} {
				row := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Key(i)
				row.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Success, unit(rule.ok())) }, ui.Snappy).Get)).Children(func() {
					ui.Show(rule.ok, func() {
						kit.Arrive(glyph("circle-check", 14), s.Transform{Scale: 0.5}, 0)
					}, func() {
						kit.Arrive(glyph("circle", 14), s.Transform{Scale: 0.5}, 0)
					})
					ui.Text(rule.text).Style(s.FontSize(t.Rem(0.78)))
				})
			}
		})
		submit = primary(o.Submit, "").Style(s.Width(s.Fill)).Disabled(func() bool { return !valid() })
		ui.Show(done.Get, func() {
			note("circle-check", o.Changed, s.Palette.Success).Key("done")
		})
		submit.OnClick(func() {
			if valid() {
				done.Set(true)
				submit.SetChanged()
				sound.Play(sound.Success)
				kit.Log("ChangePassword", "changed")
			}
		})
	})
	return root, submit
}

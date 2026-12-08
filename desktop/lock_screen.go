package desktop

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockScreenOptions dress the screen; Clock and Date are layouts.
type LockScreenOptions struct {
	Photo                                *ui.Bitmap
	Clock, Date, Password, Unlock, Wrong string
	Welcome                              string
}

// LockScreen unlocks when check passes; cue Success.
func LockScreen(user string, password *string, check func(string) bool, unlocked *bool, o LockScreenOptions) ui.Element {
	c := ui.Current()
	def(&o.Clock, "15:04")
	def(&o.Date, "Monday, January 2")
	def(&o.Password, "Password")
	def(&o.Unlock, "Unlock")
	def(&o.Wrong, "Wrong password. Try again.")
	def(&o.Welcome, "Welcome back")
	if strings.TrimSpace(user) == "" || password == nil || check == nil || unlocked == nil {
		panic(fmt.Sprintf("desktop: LockScreen %q needs a password, a check and an unlocked flag", user))
	}
	t := theme()
	// 钟面跟着整分走；密码是输入框写的；解锁标志 app 也可能从外面置起来。
	at := clock()
	pw := bind(password)
	open := host(unlocked)
	// 错一次抖一下：抖是 60ms 后自己停的，不用视图每帧去看时间差。
	wrong := ui.NewSignal(false)
	shake := ui.NewSignal(false)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(t.Space(8), t.Space(5)), s.Radius(t.Radius*2), s.Overflow(s.Clip), s.Background(t.Accent.Mix(t.Background, 0.82))).Role(ui.RoleGroup).Label(user)
	kit.Arrive(root, s.Transform{}, 0)
	root.Children(func() {
		kit.Numeric(tick(at, o.Clock)).Style(s.FontSize(t.Rem(3.2)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		ui.Text(tick(at, o.Date)).Style(s.FontSize(t.Rem(0.9)), s.TextColor(t.Text.Alpha(0.7)), s.NoShrink(true), s.MaxWidth(t.Space(80)), s.SingleLine(true))
		ui.Box().Style(s.Height(t.Space(6)))
		avatar(user, o.Photo, 16)
		ui.Text(user).Style(s.FontSize(t.Rem(0.95)), s.FontWeight(s.Bold), s.Width(s.Fill), s.MinWidth(0), s.TextAlign(s.Center), s.SingleLine(true))
		submit := func() {
			if pw.Peek() == "" {
				return
			}
			if check(pw.Peek()) {
				open.Set(true)
				wrong.Set(false)
				sound.Play(sound.Success)
				kit.Log("LockScreen", "unlocked")
			} else {
				wrong.Set(true)
				shake.Set(true)
				c.After(60*time.Millisecond, func() { shake.Set(false) })
				sound.Play(sound.Error)
				kit.Log("LockScreen", "refused", "runes", utf8.RuneCountInString(pw.Peek()))
			}
			pw.Set("")
			root.SetChanged()
		}
		// 两半各画一次：解锁与否在 1.0 里只能由 Show 跟着信号切换。
		ui.Show(open.Get, func() {
			kit.Arrive(ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)), s.Transform{Scale: 0.9}, 0).Children(func() {
				glyph("unlock", 16).Style(s.TextColor(t.Success))
				ui.Text(o.Welcome).Style(s.FontSize(t.Rem(0.84)), s.FontWeight(s.Bold), s.TextColor(t.Success), s.NoShrink(true), s.MaxWidth(t.Space(60)), s.SingleLine(true))
			}).Key("open")
		}, func() {
			field := ui.Row().Style(s.Width(t.Space(64)), s.MaxWidth(t.Space(64)), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(1), t.Space(1), t.Space(3)), s.Radius(999), s.Background(t.
				Background.Alpha(0.85))).Key("field")
			field.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color {
				return t.Border.Mix(t.Accent, unit(field.FocusWithin())).Mix(t.Danger, unit(wrong.Get()))
			}, ui.Snappy).Get))
			// 错了往右一顿：X 收函数值，动画值就落在布局偏移上。
			kick := ui.AnimateTo(func() float32 { return t.Space(3) * unit(shake.Get()) }, ui.Bouncy)
			field.Style(s.X(kick.Get)).Children(func() {
				in := ui.TextInputBase(pw).Placeholder(o.Password).Password(true).Label(o.Password).Style(s.FontSize(t.Rem(0.86)), s.Grow(1), s.MinWidth(0))
				in.OnChange(func() {
					wrong.Set(false)
					root.SetChanged()
					kit.Log("LockScreen", "typed", "runes", utf8.RuneCountInString(pw.Peek()))
				})
				// 1.0 没有 Submitted：回车与按解锁键走同一条路，都在事件里就地提交。
				in.OnKey(func(k ui.KeyEvent) bool {
					if k.Key != ui.KeyEnter {
						return false
					}
					submit()
					return true
				})
				enter := kit.Press(ui.ButtonBase().Label(o.Unlock).Style(s.Width(t.Space(7)), s.Height(t.Space(7))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999)).Disabled(func() bool { return pw.Get() == "" }))
				enterHot := kit.Hover(enter)
				enter.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Accent.Mix(t.Text, 0.12*unit(enterHot.Get()))
				}, ui.Snappy).Get))
				enter.Children(func() { glyph("arrow-right", 14).Style(s.TextColor(t.AccentText)) })
				enter.OnClick(submit)
			})
			ui.Text(o.Wrong).Style(s.FontSize(t.Rem(0.76)), s.TextColor(t.Danger), s.Opacity(ui.AnimateTo(func() float32 { return unit(wrong.Get()) }, ui.Snappy).Get), s.MaxWidth(t.Space(64)), s.TextAlign(s.Center)).Key("note")
		})
	})
	return root
}

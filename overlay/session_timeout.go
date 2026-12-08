package overlay

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// SessionTimeoutOptions tune a SessionTimeout.
type SessionTimeoutOptions struct {
	Title, Stay, Leave string
	// Text takes the seconds left.
	Text string
	// OnStay runs as the user stays, OnLeave as they sign out, before the panel
	// closes. 1.0 的 OnClick 是一个槽位，宿主再往返回的按钮上挂一个就把它顶掉，
	// 所以动作从选项进来，和 ConfirmDialog.Confirmed 一致。
	OnStay, OnLeave func()
}

// SessionTimeout counts down to deadline; it closes itself at zero. The host
// keeps the deadline, and an extended session is a new one: the view runs once,
// so it reads the host's *time.Time through a signal and a moved deadline is
// heard while the panel is still up.
func SessionTimeout(deadline *time.Time, open *bool, o SessionTimeoutOptions) (root, stay, leave ui.Element) {
	c := ui.Current()
	if deadline == nil || deadline.IsZero() || open == nil {
		panic("overlay: SessionTimeout needs a deadline and open")
	}
	def(&o.Title, "Still there?")
	def(&o.Text, "You will be signed out in %d s.")
	def(&o.Stay, "Stay signed in")
	def(&o.Leave, "Sign out")
	t := ui.Untrack(c.Theme)
	root = ui.Box()
	at := hostTime(root, deadline)
	flag := hostOpen(root, open)
	now := ui.NewSignal(c.Now())
	left := func() time.Duration { return at.Get().Sub(now.Get()) }
	// 剩余整秒和 0.x 一个算法：向上取整，刚过期就是 0，不显示负数。
	secs := func() int64 {
		if d := left(); d > 0 {
			return int64((d + time.Second - 1) / time.Second)
		}
		return 0
	}
	var openSig *leaving
	shut := func(why string, answered func()) {
		openSig.Choose()
		root.SetChanged()
		sound.Play(sound.Tap)
		kit.Log("SessionTimeout", why)
		if answered != nil {
			answered()
		}
	}
	openSig = dialog(root, flag, t.Space(90), dialogOpts{Label: o.Title}, func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			tick := ui.Loop(time.Second, ui.Bounce(ui.EaseInOut))
			ui.Icon(icon.Must("timer")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx), s.TextColor(s.Palette.Warning), s.Rotate(func() float32 { return 12 * (tick.Get() - 0.5) }))
			// TODO(mygo 1.0): .FontSize(t.Rem(1.1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(o.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)))
		})
		// 秒数读在绑定里：秒针与宿主的 deadline 各是一路信号，换任何一路字都跟着走。
		kit.Numeric(func() string { return fmt.Sprintf(o.Text, secs()) }).Style(s.TextColor(s.Palette.TextMuted))
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Justify(s.End)).Children(func() {
			// 两颗钮的点击归组件（关面板、走答案），宿主的动作从 Options 进来：
			// 返回的元素上再挂 OnClick 会顶掉这一下。
			leave = quiet(o.Leave)
			leave.OnClick(func() {
				shut("left", o.OnLeave)
			})
			stay = primary(o.Stay, s.Palette.Accent, s.Palette.AccentText)
			stay.OnClick(func() {
				shut("stayed", o.OnStay)
			})
		})
	})
	// 到点自己收起。0.x 靠每帧比一次 c.Now() 与 deadline；视图只装配一次，所以
	// 得有人替它盯着：秒针负责走字，闹钟按剩余时间排一次，到点就落地。
	expire := func() {
		if !flag.Peek() {
			return
		}
		openSig.Choose()
		root.SetChanged()
		kit.Log("SessionTimeout", "expired")
	}
	var stop, ring func()
	var step func()
	step = func() {
		stop = c.After(time.Second, func() {
			now.Set(c.Now())
			if flag.Peek() {
				step()
			}
		})
	}
	// arm 按现在的 deadline 重排闹钟：开门时排一次，宿主换 deadline 时再排一次。
	var arm func()
	arm = func() {
		if ring != nil {
			ring()
			ring = nil
		}
		if !flag.Peek() {
			return
		}
		if d := left(); d > 0 {
			ring = c.After(d, expire)
			return
		}
		expire()
	}
	ui.Watch(flag.Get, func(v, was bool) {
		if v && !was {
			// 开门从这一刻重新走表：关着的时候不该有秒针每秒把应用唤醒一次。
			now.Set(c.Now())
			step()
			arm()
		}
	})
	ui.Watch(at.Get, func(v, was time.Time) {
		if v != was {
			arm()
		}
	})
	ui.OnCleanup(func() {
		if stop != nil {
			stop()
		}
		if ring != nil {
			ring()
		}
	})
	// 留下来的两条按钮各报一次（见 shut），dim 与 Escape 由底座报。
	moved(openSig.Signal, "SessionTimeout", func() { sound.Play(sound.Warning) }, nil)
	return root, stay, leave
}

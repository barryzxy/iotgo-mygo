package account

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// LockoutOptions word the card.
type LockoutOptions struct{ Title, Note, Wait, Ready string }

// Lockout counts down a sign-in lock from from to until.
func Lockout(from, until time.Time, o LockoutOptions) ui.Element {
	c := ui.Current()
	if !until.After(from) || until.Unix() <= from.Unix() {
		panic(fmt.Sprintf("account: Lockout %q needs until at least a second after from", o.Title))
	}
	def(&o.Title, "Too many attempts")
	def(&o.Note, "For your security, sign-in is paused.")
	def(&o.Wait, "Try again in")
	def(&o.Ready, "You can try again now")
	t := ui.Untrack(c.Theme)
	total := until.Unix() - from.Unix()
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(6), t.Space(5)), s.Align(s.Center)).Role(ui.RoleStatus)
	secsLeft := func() int64 {
		now := ui.Current().Now()
		s := until.Unix() - now.Unix()
		if until.Nanosecond() > now.Nanosecond() {
			s++
		}
		return max(0, s)
	}
	// 计时器自己维护的状态：初拍就在装配期跑一次，写上走 OwnedWrite 报备（同 ui.Animated）。
	secs := ui.NewSignal(secsLeft()).OwnedWrite()
	var schedule func()
	schedule = func() {
		cur := ui.Current()
		left := secsLeft()
		secs.Set(left)
		root.SetChanged()
		if left <= 0 {
			return
		}
		step := time.Second
		if time.Duration(left)*time.Second < step {
			step = time.Duration(left) * time.Second
		}
		if step < time.Millisecond {
			step = time.Millisecond
		}
		cur.After(step, func() { schedule() })
	}
	schedule()
	root.Children(func() {
		ui.Text(o.Title).Style(s.FontSize(t.Rem(1.1)), s.FontWeight(s.Bold), s.TextAlign(s.Center))
		kit.Muted(o.Note).Style(s.FontSize(t.Rem(0.85)), s.Wrap(true), s.TextAlign(s.Center))
		ui.Show(func() bool { return secs.Get() == 0 }, func() {
			halo := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Success.Alpha(0.1)), s.TextColor(s.Palette.Success))
			kit.Arrive(halo, s.Transform{Scale: 0.6, Rotate: -12}, 0).Children(func() { glyph("lock-open", 28) })
			note("circle-check", o.Ready, s.Palette.Success).Key("ready")
		})
		ui.Show(func() bool { return secs.Get() > 0 }, func() {
			halo := ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.Danger.Alpha(0.1)), s.TextColor(s.Palette.Danger))
			kit.Arrive(halo, s.Transform{Scale: 0.6, Rotate: -12}, 0).Children(func() { glyph("lock", 28) })
			ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
				kit.Muted(o.Wait).Style(s.FontSize(t.Rem(0.78)))
				kit.Numeric(func() string {
					left := secs.Get()
					parts := fmt.Sprintf("%02d:%02d", left/60%60, left%60)
					if left >= 3600 {
						parts = fmt.Sprintf("%d:%02d:%02d", left/3600, left/60%60, left%60)
					}
					return parts
				}).Style(s.FontSize(t.Rem(1.8)), s.FontWeight(s.Bold), s.Font("monospace"), s.NoShrink(true))
				meter(func() float32 { return float32(float64(secs.Get()) / float64(total)) }, s.Palette.Danger)
			}).Key("wait")
		})
	})
	return root
}

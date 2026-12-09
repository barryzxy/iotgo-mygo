package game

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ChessClockOptions word the clock; Press takes a side name.
type ChessClockOptions struct {
	Names              [2]string
	Press, Pause, Flag string
}

// ChessClock runs one side's clock; turn -1 pauses; cue Tick.
func ChessClock(left *[2]time.Duration, turn *int, o ChessClockOptions) ui.Element {
	c := ui.Current()
	if left == nil || turn == nil || *turn < -1 || *turn > 1 || left[0] < 0 || left[1] < 0 {
		panic("game: ChessClock needs non-negative times and a turn of -1, 0 or 1")
	}
	if o.Names == [2]string{} {
		o.Names = [2]string{"White", "Black"}
	}
	def(&o.Press, "End %s's move")
	def(&o.Pause, "Pause")
	def(&o.Flag, "Time")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	since := ui.NewSignal(c.Now())
	last := ui.NewSignal(*turn)
	gen := ui.NewSignal(0)
	redraw := func() { gen.Set(gen.Peek() + 1) }
	// 宿主的换手 1.0 视图看不见：每 250 毫秒轮询一次，把上一方的用时落账。
	// 暂停最多晚四分之一秒，账面与显示都这么算，秒数向上取整看不出来。
	var poll func()
	poll = func() {
		if now := c.Now(); *turn != last.Peek() {
			if l := last.Peek(); l >= 0 {
				left[l] = max(0, left[l]-now.Sub(since.Peek()))
			}
			since.Set(now)
			last.Set(*turn)
			redraw()
		}
		c.After(250*time.Millisecond, poll)
	}
	c.After(250*time.Millisecond, poll)
	// A side shows what it had when its turn began, less the time since.
	remain := func(i int) time.Duration {
		if *turn != i {
			return max(0, left[i])
		}
		return max(0, left[i]-c.Now().Sub(since.Get()))
	}
	flagged := func() bool { return *turn >= 0 && remain(*turn) == 0 }
	commit := func() {
		if *turn >= 0 {
			left[*turn] = remain(*turn)
		}
	}
	pHot := ui.NewSignal(false)
	// Each tick redraws the running side; a press puts the count back on.
	ui.Effect(func() {
		gen.Get()
		if *turn < 0 {
			return
		}
		run := remain(*turn)
		if run == 0 {
			return
		}
		next := run % time.Second
		if run < 10*time.Second {
			next = run % (100 * time.Millisecond)
		}
		if next == 0 {
			next = min(run, 100*time.Millisecond)
		}
		// 不加那一毫秒：以前每次多等 1ms，25 拍之后显示就快了十分之一秒。
		ui.OnCleanup(c.After(next, redraw))
	})
	root.Children(func() {
		ui.DynamicOn(gen.Get, func(int) {
			// 这一轮只为画得像：remain 里读 since，走 Untrack 取快照，秒针靠上面那条
			// Effect 推着重绘，body 里挂订阅只会让每 250ms 多重建一次整排。
			at := func(i int) time.Duration { return ui.Untrack(func() time.Duration { return remain(i) }) }
			flag := ui.Untrack(flagged)
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
				for i := range 2 {
					on := *turn == i
					low := at(i) < 10*time.Second
					out := at(i) == 0 && flag && on
					ink := s.Palette.Accent
					switch {
					case out:
						ink = s.Palette.Danger
					case low:
						ink = s.Palette.Warning
					}
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Press, o.Names[i])).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(t.Space(30)), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius*1.5)).Disabled(flag || *turn == 1-i)).Key(i)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(ink, unit(on)) }, ui.Snappy).Get))
					b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.AccentText, unit(on)) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Text(o.Names[i]).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(30)), s.SingleLine(true))
						text := tenths(at(i))
						if out {
							text = o.Flag
						}
						kit.Numeric(text).Style(s.Font("monospace"), s.FontSize(t.Rem(1.9)), s.FontWeight(s.Bold), s.NoShrink(true)).
							ContentTransition(ui.ContentTransition{Numeric: true})
					})
					b.OnClick(func() {
						if !flagged() && *turn != 1-i {
							commit()
							*turn = 1 - i
							since.Set(c.Now())
							last.Set(1 - i)
							redraw()
							sound.Play(sound.Tick)
							kit.Log("ChessClock", "pressed", "side", i)
						}
					})
				}
			})
			p := kit.Press(ui.ButtonBase().Label(o.Pause).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)).
				Disabled(*turn < 0 || flag))
			p.OnHover(func(in bool) { pHot.Set(in) })
			p.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.SurfaceHover, unit(pHot.Get())) }, ui.Snappy).Get))
			p.Children(func() {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					glyph("pause", 14)
					ui.Text(o.Pause).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
			p.OnClick(func() {
				if *turn >= 0 && !flagged() {
					commit()
					*turn = -1
					last.Set(-1)
					redraw()
					sound.Play(sound.Tick)
					kit.Log("ChessClock", "paused")
				}
			})
		})
	})
	return root
}

// tenths formats m:ss, with tenths under ten seconds.
func tenths(d time.Duration) string {
	if d < 10*time.Second {
		return fmt.Sprintf("0:%02d.%d", d/time.Second, d%time.Second/(100*time.Millisecond))
	}
	secs := int64(d / time.Second)
	if d%time.Second != 0 {
		secs++
	}
	return clock(secs)
}

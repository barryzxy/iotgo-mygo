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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(3))).Role(ui.RoleGroup)
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	since := ui.Local(root, "since", func() time.Time { return c.Now() })
	last := ui.Local(root, "turn", func() int { return *turn })
	now := c.Now()
	// A caller's turn change keeps the last side's used time.
	if *turn != *last {
		if *last >= 0 {
			left[*last] = max(0, left[*last]-now.Sub(*since))
		}
		*since, *last = now, *turn
	}
	shown := *left
	if *turn >= 0 {
		shown[*turn] = max(0, left[*turn]-now.Sub(*since))
	}
	flagged := *turn >= 0 && shown[*turn] == 0
	if *turn >= 0 && !flagged {
		run := shown[*turn]
		next := run % time.Second
		if run < 10*time.Second {
			next = run % (100 * time.Millisecond)
		}
		if next == 0 {
			next = min(run, 100*time.Millisecond)
		}
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(next + time.Millisecond)
	}
	commit := func() {
		if *turn >= 0 {
			left[*turn] = shown[*turn]
		}
	}
	root.Children(func() {
		// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Children(func() {
			for i := range 2 {
				on := *turn == i
				low := shown[i] < 10*time.Second
				out := shown[i] == 0 && flagged && on
				ink := s.Palette.Accent
				switch {
				case out:
					ink = s.Palette.Danger
				case low:
					ink = s.Palette.Warning
				}
				// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
				c.Key(i)
				// TODO(mygo 1.0): .Height(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Press, o.Names[i])).Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(t.Space(30)), s.Direction(s.Vertical), s.Align(s.Center), s.Justify(s.Center), s.Gap(t.Space(1)), s.Radius(t.Radius*1.5)).Disabled(flagged || *turn == 1-i))
				b.Background(b.AnimateColor("bg", t.SurfaceHover.Mix(ink, unit(on)), ui.Snappy))
				b.TextColor(b.AnimateColor("ink", t.Text.Mix(t.AccentText, unit(on)), ui.Snappy))
				b.Children(func() {
					// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .MaxWidth(t.Space(30)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.MaxWidth(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(o.Names[i]).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.MaxWidth(t.Space(30)), s.SingleLine(true))
					text := tenths(shown[i])
					if out {
						text = o.Flag
					}
					kit.Numeric(text).Font("monospace").FontSize(t.Rem(1.9)).Bold().Shrink(0).
						ContentTransition(ui.ContentTransition{Numeric: true})
				})
				if b.Clicked() && !flagged && *turn != 1-i {
					commit()
					*turn, *since, *last = 1-i, now, 1-i
					root.SetChanged()
					sound.Play(sound.Tick)
					kit.Log("ChessClock", "pressed", "side", i)
				}
			}
		})
		// TODO(mygo 1.0): .Padding(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		p := kit.Press(ui.ButtonBase().Label(o.Pause).Style(s.Padding(t.Space(1.5), t.Space(4)), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.NoShrink(true)).
			Disabled(*turn < 0 || flagged))
		p.Background(p.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(p.Hovered())), ui.Snappy))
		p.Children(func() {
			// TODO(mygo 1.0): .Gap(t.Space(1.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
				glyph("pause", 14)
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(o.Pause).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		if p.Clicked() && *turn >= 0 && !flagged {
			commit()
			*turn, *last = -1, -1
			root.SetChanged()
			sound.Play(sound.Tick)
			kit.Log("ChessClock", "paused")
		}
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

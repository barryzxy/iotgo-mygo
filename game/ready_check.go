package game

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ReadyCheckOptions word the check; Count takes ready and total.
type ReadyCheckOptions struct{ Title, Ready, NotReady, Count, All string }

// ReadyCheck toggles your ready mark beside the others'; cue Select.
func ReadyCheck(others []Seat, ready *bool, o ReadyCheckOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Ready check")
	if ready == nil || len(others) > 15 {
		panic(fmt.Sprintf("game: ReadyCheck %q needs your state and at most 15 others", o.Title))
	}
	names := make([]string, len(others))
	count := 0
	for i, p := range others {
		names[i] = p.Name
		if p.Ready {
			count++
		}
	}
	if len(names) > 0 {
		unique("ReadyCheck", names)
	}
	total := len(others) + 1
	def(&o.Ready, "Ready")
	def(&o.NotReady, "Not ready")
	def(&o.Count, "%d of %d ready")
	def(&o.All, "Everyone is ready")
	t := ui.Untrack(c.Theme)
	// 我自己那一票住进信号：人数、药丸、按钮都跟着它算。
	mine := ui.NewSignal(*ready)
	numReady := func() int {
		if mine.Get() {
			return count + 1
		}
		return count
	}
	root := card().Style(s.Gap(t.Space(4)), s.Padding(t.Space(4))).Role(ui.RoleGroup)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			glyph("users", 16).Style(s.TextColor(s.Palette.Accent))
			ui.Text(o.Title).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
			ui.DynamicOn(func() bool { return numReady() == total }, func(all bool) {
				if all {
					kit.Arrive(kit.Chip(o.All, s.Palette.Success), s.Transform{Scale: 0.7}, 0)
				} else {
					// 计数走 getter：别人加入时这一行也跟着变，不必等 all 翻转才重装配。
					kit.Chip(func() string { return fmt.Sprintf(o.Count, numReady(), total) }, s.Palette.Warning)
				}
			})
		})
		ui.DynamicOn(numReady, func(n int) {
			meter(float32(n)/float32(total), t.Warning.Mix(t.Success, unit(n == total))).Style(s.Height(t.Space(1.5)))
		})
		seats := ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(t.Space(2)))
		seats.Children(func() {
			for i, p := range others {
				chip := ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5), t.Space(1), t.Space(1)), s.Radius(999)).Key(p.Name)
				chip.Style(s.Background(ui.AnimateColorTo(func() s.Color { return t.SurfaceHover.Mix(t.Success.Alpha(0.14), unit(p.Ready)) }, ui.Snappy).Get))
				kit.Stagger(seats, chip, i).Children(func() {
					display.Avatar(p.Name, nil).Style(s.Width(t.Space(6)), s.Height(t.Space(6))).Style(s.FontSize(t.Rem(0.55)))
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.75)), s.FontWeight(s.Bold), s.NoShrink(true), s.MaxWidth(t.Space(28)), s.SingleLine(true))
					mark, ink := "hourglass", s.Palette.TextMuted
					if p.Ready {
						mark, ink = "circle-check", s.Palette.Success
					}
					kit.Arrive(glyph(mark, 14).Style(s.TextColor(ink)), s.Transform{Scale: 0.5}, 0).Key(p.Ready)
				})
			}
		})
		b := kit.Press(ui.ButtonBase().Label(func() string {
			if mine.Get() {
				return o.NotReady
			}
			return o.Ready
		}).Style(s.Width(s.Fill), s.Padding(t.Space(2.5)), s.Radius(t.Radius)).Checked(mine.Get))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return t.Success.Mix(t.Success.Mix(t.Text, 0.15), unit(bHot.Get())).Mix(t.SurfaceHover, unit(mine.Get()))
		}, ui.Snappy).Get))
		b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Background.Mix(t.Text, unit(mine.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.DynamicOn(mine.Get, func(on bool) {
				ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center)).Children(func() {
					mark, text := "circle-check", o.Ready
					if on {
						mark, text = "x", o.NotReady
					}
					kit.Arrive(glyph(mark, 16), s.Transform{Scale: 0.5}, 0)
					ui.Text(text).Style(s.FontSize(t.Rem(0.9)), s.FontWeight(s.Bold), s.NoShrink(true))
				})
			})
		})
		b.OnClick(func() {
			*ready = !*ready
			mine.Set(*ready)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("ReadyCheck", "ready", mine.Peek())
		})
	})
	return root
}

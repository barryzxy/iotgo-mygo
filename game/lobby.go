package game

import (
	"fmt"
	"strconv"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Seat is one player in a lobby or ready check.
type Seat struct {
	Name        string
	Ready, Host bool
}

// LobbyOptions word the lobby; Count takes ready and seats.
type LobbyOptions struct{ Title, Count, Waiting, Host, Ready, NotReady string }

// Lobby lists players with ready marks and empty seats.
func Lobby(players []Seat, seats int, o LobbyOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Lobby")
	if len(players) == 0 || seats < len(players) || seats > 16 {
		panic(fmt.Sprintf("game: Lobby %q needs players and at most 16 seats, enough for them", o.Title))
	}
	names := make([]string, len(players))
	ready, hosts := 0, 0
	for i, p := range players {
		names[i] = p.Name
		if p.Ready {
			ready++
		}
		if p.Host {
			hosts++
		}
	}
	unique("Lobby", names)
	if hosts > 1 {
		panic(fmt.Sprintf("game: Lobby %q has %d hosts", o.Title, hosts))
	}
	def(&o.Count, "%d of %d ready")
	def(&o.Waiting, "Waiting for a player")
	def(&o.Host, "Host")
	def(&o.Ready, "Ready")
	def(&o.NotReady, "Not ready")
	t := c.Theme()
	root := card().Role(ui.RoleList)
	root.Children(func() {
		tone := s.Palette.Warning
		if ready == seats {
			tone = s.Palette.Success
		}
		kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, ready, seats), tone) })
		// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i := range seats {
				if i >= len(players) {
					// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
					c.Key(emptySeat(i))
					// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					seat := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border), s.BorderStyle(s.Dashed))
					kit.Stagger(list, seat, i).Children(func() {
						d := ui.Box().Size(t.Space(8), t.Space(8)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// TODO(mygo 1.0): .Opacity is an attribute now: put s.Opacity(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): animations keyed on an element are gone: ui.Keyframes(frames, options…), made once; play again with its Play (see docs/ui/migration.md#animation)
						d.Style(ui.LiveOpacity(0.5 + 0.5*float32(d.Keyframes("wait", []ui.Keyframe{{Value: 0}, {At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseInOut}},
							ui.KeyframeOptions{Repeat: 1, Alternate: true}))))
						d.Children(func() { glyph("user-plus", 14).Style(s.TextColor(s.Palette.TextMuted)) })
						// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						kit.Muted(o.Waiting).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
					continue
				}
				p := players[i]
				// Quoted, a name cannot read as a seat key.
				c.Key(strconv.Quote(p.Name))
				// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius))
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				row.Background(row.AnimateColor("bg", t.Background.Mix(t.SurfaceHover, unit(row.Hovered())).Mix(s.Palette.Success.Alpha(0.06), unit(p.Ready)), ui.Snappy))
				kit.Stagger(list, row, i).Children(func() {
					display.Avatar(p.Name, nil).Size(t.Space(8), t.Space(8))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
					if p.Host {
						// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
							glyph("crown", 14).Style(s.TextColor(s.Palette.Warning))
							// TODO(mygo 1.0): .FontSize(t.Rem(0.68)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(o.Host).Style(s.FontSize(t.Rem(0.68)), s.FontWeight(s.Bold), s.TextColor(s.Palette.Warning), s.NoShrink(true))
						})
					}
					ui.Box().Style(s.Grow(1))
					readyMark(p.Ready, o.Ready, o.NotReady)
				})
			}
		})
	})
	return root
}

// readyMark is a ready or waiting pill that swaps in.
func readyMark(ready bool, yes, no string) {
	c := ui.Current()
	t := c.Theme()
	// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
	c.Key(ready)
	ink, mark, text := s.Palette.TextMuted, "hourglass", no
	if ready {
		ink, mark, text = s.Palette.Success, "circle-check", yes
	}
	// TODO(mygo 1.0): .Gap(t.Space(1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(ink.Alpha(0.12)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	pill := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.NoShrink(true), s.Background(ink.Alpha(0.12)), s.TextColor(ink))
	// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
	kit.Arrive(pill, s.Transform{Scale: 0.7}, 0).Children(func() {
		glyph(mark, 14)
		// TODO(mygo 1.0): .FontSize(t.Rem(0.72)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}

type emptySeat int

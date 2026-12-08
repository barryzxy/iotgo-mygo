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
	t := ui.Untrack(c.Theme)
	root := card().Role(ui.RoleList)
	root.Children(func() {
		tone := s.Palette.Warning
		if ready == seats {
			tone = s.Palette.Success
		}
		kit.CardHead("users", o.Title, func() { kit.Chip(fmt.Sprintf(o.Count, ready, seats), tone) })
		list := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1)), s.Padding(t.Space(2)))
		list.Children(func() {
			for i := range seats {
				if i >= len(players) {
					seat := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius), s.BorderWidth(1), s.BorderColor(s.Palette.
						Border), s.BorderStyle(s.Dashed)).Key(emptySeat(i))
					kit.Stagger(list, seat, i).Children(func() {
						d := ui.Box().Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999), s.Background(s.Palette.SurfaceHover))
						// 呼吸灯走一条往返关键帧：0→1→0，比锯齿回卷顺眼。
						breath := ui.Keyframes([]ui.Keyframe{
							{Value: 0},
							{At: 900 * time.Millisecond, Value: 1, Ease: ui.EaseInOut},
							{At: 1800 * time.Millisecond, Value: 0, Ease: ui.EaseInOut},
						}, ui.KeyframeOptions{Repeat: ui.RepeatForever})
						d.Style(s.Opacity(func() float32 { return 0.5 + 0.5*breath.Get() }))
						d.Children(func() { glyph("user-plus", 14).Style(s.TextColor(s.Palette.TextMuted)) })
						kit.Muted(o.Waiting).Style(s.FontSize(t.Rem(0.8)), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
					})
					continue
				}
				p := players[i]
				// Quoted, a name cannot read as a seat key.
				row := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2)), s.Radius(t.Radius)).Key(strconv.Quote(p.Name))
				rowHot := kit.
					Hover(row)

				row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
					return t.Background.Mix(t.SurfaceHover, unit(rowHot.Get())).Mix(t.Success.Alpha(0.06), unit(p.Ready))
				}, ui.Snappy).Get))
				kit.Stagger(list, row, i).Children(func() {
					display.Avatar(p.Name, nil).Style(s.Width(t.Space(8)), s.Height(t.Space(8)))
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.MinWidth(0), s.SingleLine(true))
					if p.Host {
						ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true)).Children(func() {
							glyph("crown", 14).Style(s.TextColor(s.Palette.Warning))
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
	t := ui.Untrack(c.Theme)
	ink, mark, text := s.Palette.TextMuted, "hourglass", no
	if ready {
		ink, mark, text = s.Palette.Success, "circle-check", yes
	}
	// 键挂在药丸上：就绪与未就绪是两段不同的入场，不该共用。
	pill := ui.Row().Style(s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(t.Space(0.5), t.Space(2)), s.Radius(999), s.NoShrink(true), s.Background(ink.Alpha(0.12)), s.TextColor(ink)).Key(ready)
	kit.Arrive(pill, s.Transform{Scale: 0.7}, 0).Children(func() {
		glyph(mark, 14)
		ui.Text(text).Style(s.FontSize(t.Rem(0.72)), s.FontWeight(s.Bold), s.NoShrink(true))
	})
}

type emptySeat int

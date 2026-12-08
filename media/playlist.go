package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Track is one song or episode; Cover may be nil.
type Track struct {
	Title, Artist string
	Length        time.Duration
	Cover         *ui.Bitmap
}

// PlaylistOptions tune a Playlist.
type PlaylistOptions struct{}

// Playlist lists tracks; the playing one shows moving bars.
func Playlist(label string, tracks []Track, playing *int, o PlaylistOptions) ui.Element {
	c := ui.Current()
	if label == "" || len(tracks) == 0 {
		panic(fmt.Sprintf("media: Playlist %q needs a label and tracks", label))
	}
	for _, k := range tracks {
		tracked("Playlist", k)
	}
	chosen("Playlist", label, playing, -1, len(tracks))
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	sel := host(playing)
	rows := make([]ui.Element, len(tracks))
	root.Children(func() {
		for i := range tracks {
			i := i
			r := kit.Press(ui.ButtonBase().Label(tracks[i].Title).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius))).Key(i)
			rows[i] = r
			kit.Arrive(r, s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
		}
	})
	for i, r := range rows {
		i, r := i, r
		on := func() bool { return i == sel.Get() }
		hot := kit.Hover(r)
		r.OnClick(func() {
			if i != sel.Peek() {
				sel.Set(i)
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("Playlist", "played", "index", i)
			}
		})
		// 底与字色都读「在播」和悬停：换曲时两样一起补间，行不用重挂。
		r.Checked(on).Style(s.Background(ui.AnimateColorTo(func() s.Color {
			if on() {
				return s.Palette.Accent.Alpha(0.1)
			}
			return s.Palette.SurfaceHover.Alpha(unit(hot.Get()))
		}, ui.Snappy).Get), s.TextColor(ui.AnimateColorTo(func() s.Color {
			if on() {
				return s.Palette.Accent
			}
			return s.Palette.Text
		}, ui.Snappy).Get)).Children(func() {
			ui.Box().Style(s.Width(t.Space(5)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				ui.Show(func() bool { return !on() }, func() {
					kit.Numeric(fmt.Sprint(i + 1)).Style(s.TextColor(s.Palette.TextMuted))
				})
				ui.Show(on, func() {
					// 三根柱同一条循环相位各错三分之一，像在数拍。
					ph := ui.Loop(900*time.Millisecond, ui.Linear)
					ui.Row().Style(s.Height(t.Space(4)), s.Gap(t.Space(0.5)), s.Align(s.End)).Children(func() {
						for k := range 3 {
							k := k
							ui.Box().Style(s.Width(t.Space(0.75)), s.Radius(999), s.Background(s.Palette.Accent),
								s.Height(func() float32 {
									h := 0.3 + 0.7*math.Abs(math.Sin(2*math.Pi*(float64(ph.Get())+float64(k)/3)))
									return t.Space(4) * float32(h)
								}))
						}
					})
				})
			})
			ui.Column().Style(s.Grow(1)).Children(func() {
				ui.Text(tracks[i].Title).Style(s.SingleLine(true), s.FontWeight(s.Bold))
				kit.Muted(tracks[i].Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
			})
			kit.Numeric(clock(tracks[i].Length)).Style(s.TextColor(s.Palette.TextMuted))
		})
	}
	return root
}

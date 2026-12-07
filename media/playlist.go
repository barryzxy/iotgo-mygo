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
	t := c.Theme()
	// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(0.5))).FocusGroup(ui.Vertical).Label(label)
	rows := make([]ui.Element, len(tracks))
	root.Children(func() {
		for i := range tracks {
			// TODO(mygo 1.0): c.Key is gone: give an element its key with .Key(k), and keyed rows with ui.For
			c.Key(i)
			// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Padding(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			rows[i] = kit.Press(ui.ButtonBase().Label(tracks[i].Title).Style(s.Width(s.Fill), s.Direction(s.Horizontal), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(2), t.Space(3)), s.Radius(t.Radius)))
			// TODO(mygo 1.0): style.Transform has no Fade: fade with s.Opacity(1 - fade) (Fade 1 was left out)
			kit.Arrive(rows[i], s.Transform{Y: t.Space(1.5)}, time.Duration(i)*30*time.Millisecond)
		}
	})
	for i, r := range rows {
		if r.Clicked() && i != *playing {
			*playing = i
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("Playlist", "played", "index", i)
		}
	}
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for i, r := range rows {
		on := i == *playing
		bg := s.Palette.SurfaceHover.Alpha(unit(r.Hovered()))
		if on {
			bg = s.Palette.Accent.Alpha(0.1)
		}
		r.Checked(on).Background(r.AnimateColor("bg", bg, ui.Snappy)).Children(func() {
			// TODO(mygo 1.0): .Width(t.Space(5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(t.Space(5)), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				if !on {
					c.Key("n")
					kit.Numeric(fmt.Sprint(i + 1)).Style(s.TextColor(s.Palette.TextMuted))
					return
				}
				c.Key("eq")
				// TODO(mygo 1.0): .Height(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Gap(t.Space(0.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				eq := ui.Row().Style(s.Height(t.Space(4)), s.Gap(t.Space(0.5)), s.Align(s.End))
				// TODO(mygo 1.0): animations keyed on an element are gone: ui.Loop(period, ease), made once (see docs/ui/migration.md#animation)
				ph := float64(eq.Loop("eq", 900*time.Millisecond, ui.Linear))
				eq.Children(func() {
					for k := range 3 {
						h := 0.3 + 0.7*math.Abs(math.Sin(2*math.Pi*(ph+float64(k)/3)))
						// TODO(mygo 1.0): .Width(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						// TODO(mygo 1.0): .Height(t.Space(4) * float32(h)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Box().Style(s.Width(t.Space(0.75)), s.Height(t.Space(4)*float32(h)), s.Radius(999), s.Background(s.Palette.Accent))
					}
				})
			})
			fg := s.Palette.Text
			if on {
				fg = s.Palette.Accent
			}
			ui.Column().Style(s.Grow(1)).Children(func() {
				// TODO(mygo 1.0): .TextColor(r.AnimateColor("fg", fg, ui.Snappy)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(tracks[i].Title).Style(s.SingleLine(true), s.FontWeight(s.Bold), s.TextColor(r.AnimateColor("fg", fg, ui.Snappy)))
				// TODO(mygo 1.0): .FontSize(t.Rem(0.8)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				kit.Muted(tracks[i].Artist).Style(s.SingleLine(true), s.FontSize(t.Rem(0.8)))
			})
			kit.Numeric(clock(tracks[i].Length)).Style(s.TextColor(s.Palette.TextMuted))
		})
	}
	return root
}

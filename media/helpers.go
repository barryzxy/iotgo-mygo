// Package media holds image, audio and player components.
package media

import (
	"fmt"
	"github.com/barryzxy/iotgo-mygo/theme"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// def fills an empty string with its default.
func def(s *string, d string) {
	if *s == "" {
		*s = d
	}
}

func unit(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func abs(v float32) float32 { return max(v, -v) }

// clock writes d as m:ss, or h:mm:ss past an hour.
func clock(d time.Duration) string {
	s := int64(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// pictures panics on a missing label or image.
func pictures(component, label string, images []*ui.Bitmap) {
	if label == "" || len(images) == 0 {
		panic(fmt.Sprintf("media: %s %q needs a label and images", component, label))
	}
	for _, img := range images {
		if img == nil {
			panic(fmt.Sprintf("media: %s %q images must not be nil", component, label))
		}
	}
}

// chosen panics unless at runs from lo to n-1.
func chosen(component, label string, at *int, lo, n int) {
	if at == nil || *at < lo || *at >= n {
		panic(fmt.Sprintf("media: %s %q needs a choice from %d to %d", component, label, lo, n-1))
	}
}

// size panics on a bad size; zero becomes d.
func size(component, label string, v *float32, d float32) {
	if *v < 0 || math.IsNaN(float64(*v)) || math.IsInf(float64(*v), 0) {
		panic(fmt.Sprintf("media: %s %q sizes must be finite and not negative", component, label))
	}
	if *v == 0 {
		*v = d
	}
}

// tracked panics on a track without a title or length.
func tracked(component string, k Track) {
	if k.Title == "" || k.Length <= 0 {
		panic(fmt.Sprintf("media: %s tracks need a title and a length", component))
	}
}

// cover is a track's art, or a music glyph.
func cover(art *ui.Bitmap, side float32) ui.Element {
	c := ui.Current()
	t := c.Theme()
	b := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center))
	return b.Children(func() {
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if art != nil {
			ui.Image(art).Fit(ui.Cover).Style(s.Width(s.Fill), s.Height(s.Fill))
			return
		}
		ui.Icon(icon.Must("music")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).Style(s.TextColor(s.Palette.TextMuted))
	})
}

// round is an icon button; the caller plays its cue.
func round(name, glyph string, side float32) ui.Element {
	b := kit.Press(ui.ButtonBase().Label(name).Tooltip(name).Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999)))
	// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
	// TODO(mygo 1.0): animations keyed on an element are gone: ui.AnimateColorTo(func() style.Color { … }, a) or ui.NewAnimatedColor, made once (see docs/ui/migration.md#animation)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(b.Hovered())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// ends gives back and forth glyphs and keys.
func ends() (back, forth string, prev, next ui.Key) {
	c := ui.Current()
	back, forth, prev, next = "chevron-left", "chevron-right", ui.KeyLeft, ui.KeyRight
	if c.Direction() == ui.RightToLeft {
		back, forth, prev, next = forth, back, next, prev
	}
	return back, forth, prev, next
}

// released plays Tick after a drag or key move.
func released(s ui.Element, component string, value float64) {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	moved := ui.Local(s, "moved", func() bool { return false })
	*moved = *moved || s.Changed()
	if _, _, held := s.Dragged(); *moved && !held {
		*moved = false
		sound.Play(sound.Tick)
		kit.Log(component, "changed", "value", value)
	}
}

// fits reports whether a crop lies inside the image.
func fits(k Crop, least float64) bool {
	const eps = 1e-9
	return k.X >= -eps && k.Y >= -eps && k.W >= least-eps && k.H >= least-eps && k.X+k.W <= 1+eps && k.Y+k.H <= 1+eps
}

// shift moves a crop, kept inside the image.
func shift(k Crop, dx, dy float64) Crop {
	k.X = max(0, min(1-k.W, k.X+dx))
	k.Y = max(0, min(1-k.H, k.Y+dy))
	return k
}

// resize drags crop corner i, top left first.
func resize(k Crop, i int, dx, dy, least float64) Crop {
	if i%2 == 0 {
		x := max(0, min(k.X+k.W-least, k.X+dx))
		k.W, k.X = k.W+k.X-x, x
	} else {
		k.W = max(least, min(1-k.X, k.W+dx))
	}
	if i < 2 {
		y := max(0, min(k.Y+k.H-least, k.Y+dy))
		k.H, k.Y = k.H+k.Y-y, y
	} else {
		k.H = max(least, min(1-k.Y, k.H+dy))
	}
	return k
}

// look draws an image in filter f.
func look(image *ui.Bitmap, f Filter) ui.Element {
	c := ui.Current()
	t := c.Theme()
	return ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		img := ui.Image(image).Fit(ui.Cover).Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill))
		var tint s.Color
		switch f {
		case Mono:
			img.Grayscale()
		case Soft:
			img.Blur(t.Space(0.75))
		case Warm:
			tint = s.Palette.Warning.Alpha(0.25)
		case Cool:
			tint = s.Palette.Accent.Alpha(0.22)
		case Faded:
			tint = s.Palette.Background.Alpha(0.4)
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if f >= Warm {
			// TODO(mygo 1.0): .Background(tint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.ColumnStart(1), s.RowStart(1), s.Width(s.Fill), s.Height(s.Fill), s.Background(tint))
		}
	})
}

// advance runs pos while *playing; true when play restarts.
func advance(root ui.Element, now time.Time, pos *time.Duration, total time.Duration, playing *bool, component string) bool {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	last := ui.Local(root, "last", func() time.Time { return time.Time{} })
	// TODO(mygo 1.0): .IsZero is not in 1.0: see docs/ui/migration.md
	switch {
	case !*playing:
		*last = time.Time{}
	case last.IsZero():
		if *pos >= total {
			*pos = 0
		}
		*last = now
		return true
	default:
		*pos = min(total, *pos+now.Sub(*last))
		*last = now
		if *pos >= total {
			*playing, *last = false, time.Time{}
			root.SetChanged()
			kit.Log(component, "ended")
		}
	}
	return false
}

// spin gives e's turn, coasting to rest when stopped.
func spin(e ui.Element, playing bool, rps float32) float32 {
	c := ui.Current()
	now := c.Now()
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	turn := ui.Local(e, "turn", func() float64 { return 0 })
	last := ui.Local(e, "spun", func() time.Time { return now })
	speed := e.AnimateTo("speed", rps*unit(playing && !c.Preferences().ReduceMotion), ui.Smooth)
	*turn = math.Mod(*turn+float64(speed)*now.Sub(*last).Seconds(), 1)
	*last = now
	if speed != 0 {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	return float32(*turn)
}

// bands gives n sprung bar heights from 0 to 1.
func bands(e ui.Element, n int, playing bool) []float32 {
	c := ui.Current()
	live := playing && !c.Preferences().ReduceMotion
	sec := float64(c.Now().UnixMilli()%600000) / 1000
	hs := make([]float32, n)
	for i := range hs {
		f := float64(i) / float64(n)
		aim := 0.06
		switch {
		case live:
			aim = (0.15 + 0.85*math.Abs(math.Sin(sec*(2.1+1.7*f)+float64(i)*0.9))) * (1 - 0.55*f)
		case playing:
			aim = 0.6 * (1 - 0.55*f)
		}
		hs[i] = e.AnimateTo(fmt.Sprint("bar.", i), float32(aim), ui.Snappy)
	}
	if live {
		// TODO(mygo 1.0): c.AnimationFrame is gone: an animated value (ui.NewAnimated, ui.Spring) or ui.OnFrame asks for frames while it moves; in a Draw, p.RepaintNext()
		c.AnimationFrame()
	}
	return hs
}

// white reports whether MIDI note m is a white key.
func white(m int) bool {
	switch m % 12 {
	case 1, 3, 6, 8, 10:
		return false
	}
	return true
}

// pitch is MIDI note m in Hz.
func pitch(m int) float64 { return 440 * math.Pow(2, float64(m-69)/12) }

// named writes MIDI note m as C4 or F#5.
func named(m int) string {
	names := [12]string{"C", "C#", "D", "D#", "E", "F", "F#", "G", "G#", "A", "A#", "B"}
	return fmt.Sprintf("%s%d", names[m%12], m/12-1)
}

// strike reports a pointer, Enter or Space press.
func strike(e ui.Element) bool {
	return struck(e) || e.Shortcut(0, ui.KeyEnter) || e.Shortcut(0, ui.KeySpace)
}

// flash dips to 1 and back per strike.
func flash(e ui.Element, run int) float32 {
	if run == 0 {
		return 0
	}
	return e.Keyframes(run, []ui.Keyframe{{Value: 1}, {At: 180 * time.Millisecond, Value: 0, Ease: ui.EaseOut}})
}

// struck reports a pointer press on e, once per press.
func struck(e ui.Element) bool {
	// TODO(mygo 1.0): ui.Local is gone: make the state in the component with ui.NewSignal, and clean up with ui.OnCleanup
	hit := ui.Local(e, "struck", func() bool { return false })
	e.HandleInput(func(ev ui.InputEvent) bool {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			*hit = true
		}
		return false
	})
	was := *hit
	*hit = false
	return was
}

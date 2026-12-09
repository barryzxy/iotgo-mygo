// Package media holds image, audio and player components.
package media

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/theme"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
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

// ptr mirrors a host field in a signal the component owns: every move of the
// signal lands on the field, so the host reads what the user did.
func ptr[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("media: nil state")
	}
	sig := ui.NewSignal(*p)
	ui.Watch(sig.Get, func(v, _ T) { *p = v })
	return sig
}

// host mirrors a host field two components share, as a play button and a seek
// bar share a position: writes land on the field at once, and a poll brings
// back the writes a sibling makes to it, which nothing else would since the
// view runs once. last keeps the poll from mistaking the mirror's own write
// for a sibling's, and from undoing one that has not run yet.
func host[T comparable](p *T) *ui.Signal[T] {
	if p == nil {
		panic("media: nil state")
	}
	sig := ui.NewSignal(*p)
	last := *p
	ui.Watch(sig.Get, func(v, _ T) { *p, last = v, v })
	kit.EveryTick(func() {
		if v := *p; v != last && v != sig.Peek() {
			sig.Set(v)
		}
	})
	return sig
}

// cover is a track's art, or a music glyph.
func cover(art *ui.Bitmap, side float32) ui.Element {
	c := ui.Current()
	t := ui.Untrack(c.Theme)
	b := ui.Box().Style(s.Width(side), s.Height(side)).Style(s.NoShrink(true), s.Radius(t.Radius), s.Overflow(s.Clip), s.Background(s.Palette.Surface), s.Align(s.Center), s.Justify(s.Center))
	return b.Children(func() {
		// 封面是建件时定下的：art 不会在挂载期间换人，所以这是一支常量分支，
		// 不需要 ui.Show。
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
	bHot := kit.Hover(b)
	b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
	return b.Children(func() {
		ui.Icon(icon.Must(glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)).ContentTransition(ui.ContentTransition{})
	})
}

// ends gives back and forth glyphs and keys.
func ends() (back, forth string, prev, next ui.Key) {
	c := ui.Current()
	back, forth, prev, next = "chevron-left", "chevron-right", ui.KeyLeft, ui.KeyRight
	if ui.Untrack(c.Direction) == ui.RightToLeft {
		back, forth, prev, next = forth, back, next, prev
	}
	return back, forth, prev, next
}

// forward is the way along the line: +1 left to right, -1 right to
// left. 用 memo 而不是当场读：1.0 把视图装配一次，建件时读到的方向会一直冻在那里，
// 宿主后来把线调头，键和姿态都得跟着变，memo 才会重读。
func forward() *ui.Memo[int] {
	c := ui.Current()
	return ui.NewMemo(func() int {
		if c.Direction() == ui.RightToLeft {
			return -1
		}
		return 1
	})
}

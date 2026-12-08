package media

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Filter is a look ImageFilters applies.
type Filter uint8

const (
	Original Filter = iota
	Mono
	Soft
	Warm
	Cool
	Faded
	filterCount
)

// ImageFiltersOptions tune an ImageFilters.
type ImageFiltersOptions struct {
	// Names label the filters in order; English when empty.
	Names []string
	// Height of the preview; zero gives the default.
	Height float32
}

// ImageFilters previews filter presets on a thumbnail strip.
func ImageFilters(label string, image *ui.Bitmap, filter *Filter, o ImageFiltersOptions) ui.Element {
	c := ui.Current()
	pictures("ImageFilters", label, []*ui.Bitmap{image})
	if filter == nil || *filter >= filterCount || len(o.Names) != 0 && len(o.Names) != int(filterCount) {
		panic(fmt.Sprintf("media: ImageFilters %q needs a known filter and a name for each or none", label))
	}
	if len(o.Names) == 0 {
		o.Names = []string{"Original", "Mono", "Soft", "Warm", "Cool", "Faded"}
	}
	t := ui.Untrack(c.Theme)
	size("ImageFilters", label, &o.Height, t.Space(56))
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(3))).Label(label)
	sel := host(filter)
	pick := func(f Filter) {
		if f >= filterCount || f == sel.Peek() {
			return
		}
		sel.Set(f)
		root.SetChanged()
		sound.Play(sound.Select)
		kit.Log("ImageFilters", "picked", "filter", int(f))
	}
	_, _, prev, next := ends()
	return root.Children(func() {
		main := ui.Box().Style(s.Columns(s.Repeat(1, s.Fr(1))), s.Rows(s.Tracks(s.Fr(1))), s.Width(s.Fill), s.Height(o.Height), s.Radius(t.Radius), s.Overflow(s.Clip))
		thumbs := make([]ui.Element, filterCount)
		strip := ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).FocusGroup(ui.Horizontal)
		strip.OnShortcut(0, prev, func() {
			if v := sel.Peek(); v > 0 {
				pick(v - 1)
			}
		})
		strip.OnShortcut(0, next, func() {
			if v := sel.Peek(); v+1 < filterCount {
				pick(v + 1)
			}
		})
		strip.Children(func() {
			for f := range filterCount {
				f := Filter(f)
				b := kit.Press(ui.ButtonBase().Label(o.Names[f]).Style(s.Direction(s.Vertical), s.Gap(t.Space(1)), s.Align(s.Center), s.NoShrink(true))).Key(int(f))
				thumbs[f] = b
				b.OnClick(func() { pick(f) })
				// 选中的名字亮起来：字色读信号补间，重选不重挂。
				b.Checked(func() bool { return f == sel.Get() }).
					Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
						if f == sel.Get() {
							return s.Palette.Accent
						}
						return s.Palette.TextMuted
					}, ui.Snappy).Get))
				b.Children(func() {
					ui.Box().Style(s.Width(t.Space(16)), s.Height(t.Space(16))).Style(s.Radius(t.Radius), s.Overflow(s.Clip)).Children(func() { look(image, f) })
					ui.Text(o.Names[f]).Style(s.SingleLine(true), s.FontSize(t.Rem(0.75)))
				})
			}
		})
		main.Children(func() {
			// 大图随选中的滤镜交接：旧的淡出、新的淡入。
			ui.DynamicOn(func() Filter { return sel.Get() }, func(f Filter) {
				look(image, f).Style(s.ColumnStart(1), s.RowStart(1), s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
					ui.Animate(&ui.Transition{Colors: true, Pose: true, Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut}})).Key(int(f))
			})
		})
	})
}

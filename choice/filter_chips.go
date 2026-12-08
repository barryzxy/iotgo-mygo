package choice

import (
	"slices"
	"strconv"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// FilterChips is chips choosing several, with a rolling count.
func FilterChips(label string, options []string, selected *[]string) ui.Element {
	c := ui.Current()
	distinct(who("FilterChips", label), options)
	subset(who("FilterChips", label), options, selected)
	if label == "" {
		panic("choice: " + who("FilterChips", label) + " needs a label")
	}
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Gap(t.Space(2)))
	rev := ui.NewSignal(0)
	return root.Children(func() {
		ui.Row().Style(s.Gap(t.Space(2))).Children(func() {
			ui.Text(label).Style(s.FontWeight(s.Bold))
			kit.Numeric(func() string { rev.Get(); return strconv.Itoa(len(*selected)) }).Style(s.TextColor(s.Palette.TextMuted))
		})
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(2))).Label(label).FocusGroup(ui.Horizontal).Children(func() {
			for _, option := range options {
				opt := option
				state := ui.NewSignal(slices.Contains(*selected, opt))
				chip := ui.ToggleBase(state).Label(opt).Style(s.Gap(t.Space(1)), s.Padding(theme.InsetChip.Pad()), s.Radius(999)).Key(opt)
				chip.Style(s.Dynamic(func() s.Attr {
					if state.Get() {
						return s.Of(
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.TextColor(s.Palette.Accent),
							s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.4)),
						)
					}
					return s.Of(
						s.Background(s.Palette.Background),
						s.TextColor(s.Palette.Text),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
					)
				}), ui.Animate(&ui.Transition{Colors: true, Animation: quick}))
				w := ui.AnimateTo(func() float32 {
					if state.Get() {
						return 16
					}
					return 0
				}, ui.Snappy)
				kit.Press(chip).Children(func() {
					check := ui.Icon(icon.Must("check")).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx))
					check.Style(s.Width(func() float32 { return max(w.Get(), 0) }), ui.LiveOpacity(func() float32 {
						x := w.Get() / 16
						return min(max(x, 0), 1)
					}))
					ui.Text(opt).Style(s.SingleLine(true))
				})
				kit.Change(chip, sound.Toggle, func() {
					*selected = flip(*selected, opt)
					state.Set(slices.Contains(*selected, opt))
					rev.Set(rev.Get() + 1)
					root.SetChanged()
					kit.Log("FilterChips", "toggled", "count", len(*selected))
				})
			}
		})
	})
}

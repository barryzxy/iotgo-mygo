package feedback

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// StoragePart is a named share in the caller's color.
type StoragePart struct {
	Name  string
	Size  float64
	Color s.Color
}

// StorageBarOptions tune a StorageBar.
type StorageBarOptions struct {
	// Format writes each part's size; "%.0f GB" when empty.
	Format string
}

// StorageBar is a usage bar of growing parts, with legend.
func StorageBar(label string, parts []StoragePart, total float64, o StorageBarOptions) ui.Element {
	c := ui.Current()
	sum := 0.0
	names := make([]string, len(parts))
	for i, p := range parts {
		if p.Name == "" || slices.Contains(names[:i], p.Name) || !(p.Size >= 0) || math.IsInf(p.Size, 0) {
			panic("feedback: StorageBar parts need distinct names and finite sizes")
		}
		names[i] = p.Name
		sum += p.Size
	}
	if label == "" || len(parts) == 0 || math.IsInf(total, 0) || !(sum <= total) {
		panic("feedback: StorageBar needs a label, parts and a finite total over their sum")
	}
	if o.Format == "" {
		o.Format = "%.0f GB"
	}
	t := c.Theme()
	rad := t.Space(1)
	// TODO(mygo 1.0): .Gap(t.Space(2)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)))
	return root.Children(func() {
		// TODO(mygo 1.0): .Height(t.Space(2.5)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Radius(rad) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		bar := ui.Row().Style(s.Width(s.Fill), s.Height(t.Space(2.5)), s.Radius(rad), s.Background(s.Palette.Border), s.Overflow(s.Clip), s.Gap(1)).
			Role(ui.RoleMeter).Label(label).Range(0, total, sum)
		bar.Children(func() {
			for i, p := range parts {
				a := ui.Smooth
				a.Delay = time.Duration(i) * 80 * time.Millisecond
				growAnim := ui.Keyframes(grow, ui.KeyframeOptions{Delay: a.Delay})
				widthPct := ui.AnimateTo(func() float32 { return float32(p.Size / total) }, a)
				ui.Box().Key(p.Name).Style(s.Height(s.Fill), s.Background(p.Color),
					s.Width(func() s.Length { return s.Percent(widthPct.Get() * growAnim.Get() * 100) }))
			}
		})
		// TODO(mygo 1.0): .Gap(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Wrap(true), s.Gap(t.Space(4))).Children(func() {
			for _, p := range parts {
				ui.Row().Style(s.Gap(t.Space(1.5))).Children(func() {
					// TODO(mygo 1.0): .Radius(t.Space(0.75)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Radius(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(p.Color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Box().Style(s.Width(t.Space(2.5)), s.Height(t.Space(2.5))).Style(s.Radius(t.Space(0.75)), s.Background(p.Color))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(p.Name).Style(s.FontSize(t.Rem(0.85)))
					// TODO(mygo 1.0): .FontSize(t.Rem(0.85)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.FontSize(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					kit.Numeric(fmt.Sprintf(o.Format, p.Size)).Style(s.FontSize(t.Rem(0.85)), s.TextColor(s.Palette.TextMuted))
				}).Key(p.Name)
			}
		})
	})
}

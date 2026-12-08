package account

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// A11y holds accessibility choices; TextSize runs 0 to 3.
type A11y struct {
	ReduceMotion, HighContrast bool
	TextSize                   int
}

// AccessibilityOptions word the card; Size takes the step number.
type AccessibilityOptions struct{ Title, Motion, MotionNote, Contrast, ContrastNote, Text, Size, Glyph, Sample string }

// Accessibility sets motion, contrast, and text size; cue Toggle.
func Accessibility(value *A11y, o AccessibilityOptions) ui.Element {
	c := ui.Current()
	if value == nil || value.TextSize < 0 || value.TextSize > 3 {
		panic(fmt.Sprintf("account: Accessibility %q needs a value with text size 0..3", o.Title))
	}
	def(&o.Title, "Accessibility")
	def(&o.Motion, "Reduce motion")
	def(&o.MotionNote, "Fewer animations across the app.")
	def(&o.Contrast, "High contrast")
	def(&o.ContrastNote, "Stronger borders and text.")
	def(&o.Text, "Text size")
	def(&o.Size, "Text size %d")
	def(&o.Glyph, "Aa")
	def(&o.Sample, "The quick brown fox jumps over the lazy dog.")
	t := ui.Untrack(c.Theme)
	root := card().Style(s.Gap(t.Space(3)), s.Padding(t.Space(5))).Role(ui.RoleGroup)
	// 两个开关与字号都镜像成信号：1.0 的 SetChanged 不再重建视图，
	// 只有绑信号（或 DynamicOn 重建）才跟得上点击。
	motion := ptrBool(&value.ReduceMotion)
	contrast := ptrBool(&value.HighContrast)
	size := ptrInt(&value.TextSize)
	root.Children(func() {
		head("accessibility", o.Title, "")
		for k, row := range []struct {
			title, note, mark string
			on                *ui.Signal[bool]
		}{{o.Motion, o.MotionNote, "move", motion}, {o.Contrast, o.ContrastNote, "contrast", contrast}} {
			b := kit.Press(ui.ButtonBase().Label(row.title).Style(s.Width(s.Fill), s.Padding(t.Space(2), 0), s.Radius(t.Radius)).
				Role(ui.RoleSwitch).Checked(row.on.Get)).Key(k)
			bHot := wireHover(b)
			b.Children(func() {
				// 整行随开关重建：tile 的墨色与 track 的静态端都要读新值。
				ui.DynamicOn(row.on.Get, func(on bool) {
					ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(3)), s.Align(s.Center)).Children(func() {
						ink := s.Palette.TextMuted
						if on {
							ink = s.Palette.Accent
						}
						tile(row.mark, ink, t.Space(9))
						ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(0.5))).Children(func() {
							ui.Text(row.title).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Width(s.Fill))
							kit.Muted(row.note).Style(s.FontSize(t.Rem(0.75)), s.Wrap(true), s.Width(s.Fill))
						})
						track(func() bool { return on }, bHot)
					})
				})
			})
			b.OnClick(func() {
				row.on.Set(!row.on.Get())
				root.SetChanged()
				sound.Play(sound.Toggle)
				kit.Log("Accessibility", "toggled", "row", k, "on", row.on.Peek())
			})
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Padding(t.Space(3), 0, 0, 0), s.BorderColor(s.Palette.Border), s.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Text(o.Text).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold))
			ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleRadioGroup).Children(func() {
				for i := range 4 {
					// 选中态读 size 信号，点击后样式与 Checked 都跟着动，无需重建。
					b := kit.Press(ui.ButtonBase().Label(fmt.Sprintf(o.Size, i+1)).Style(s.Grow(1), s.Basis(0), s.Height(t.Space(11)), s.Radius(t.Radius)).Checked(func() bool { return size.Get() == i }))
					bHot := wireHover(b)
					b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
						return t.Background.Mix(t.SurfaceHover, unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.08), unit(size.Get() == i))
					}, ui.Snappy).Get))
					b.Style(s.BorderWidth(1), s.BorderColor(ui.AnimateColorTo(func() s.Color { return t.Border.Mix(t.Accent, unit(size.Get() == i)) }, ui.Snappy).Get))
					b.Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.TextMuted.Mix(t.Accent, unit(size.Get() == i)) }, ui.Snappy).Get))
					b.Children(func() {
						ui.Text(o.Glyph).Style(s.FontSize(t.Rem(0.75+0.2*float32(i))), s.FontWeight(s.Bold), s.NoShrink(true))
					})
					b.OnClick(func() {
						if size.Get() != i {
							size.Set(i)
							root.SetChanged()
							sound.Play(sound.Toggle)
							kit.Log("Accessibility", "size", "step", i)
						}
					})
				}
			})
			sample := ui.Text(o.Sample).Style(s.Width(s.Fill))
			sample.Style(s.FontSize(ui.AnimateTo(func() float32 { return t.Rem(0.8 + 0.15*float32(size.Get())) }, ui.Smooth).Get))
		}).Key("size")
	})
	return root
}

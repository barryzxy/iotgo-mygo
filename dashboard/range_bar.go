package dashboard

import (
	"fmt"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// RangeBarOptions 文案化bar；Day and Days 取 the length.。
type RangeBarOptions struct{ Compare, Previous, Next, Format, Day, Days string }

// RangeBar steps a range by its length; cue Select.
func RangeBar(start, end *time.Time, compare *bool, o RangeBarOptions) ui.Element {
	c := ui.Current()
	if start == nil || end == nil || start.After(*end) || compare == nil {
		panic("dashboard: RangeBar needs a start before its end and a compare flag")
	}
	def(&o.Compare, "Compare")
	def(&o.Previous, "Previous")
	def(&o.Next, "Next")
	def(&o.Format, "Jan 2, 2006")
	def(&o.Day, "%d day")
	def(&o.Days, "%d days")
	// Calendar days from Unix seconds: Sub saturates past 292 years.
	day := func(d time.Time) int64 {
		return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC).Unix() / 86400
	}
	// 三只宿主指针先进信号：视图只装配一轮，日期文本、天数 chip、对比按钮的勾选与图标
	// 读的都是装配那一眼的值——翻了页文字不动，按下 Compare 图标也不换。
	startSig, endSig := kit.MirrorPtr(start), kit.MirrorPtr(end)
	compareSig := kit.MirrorPtr(compare)
	// 跨度与步长跟着区间算，不再是装配期定下的常量：宿主在外面把区间拉长，按钮就跟着改口。
	span := func() int { return int(day(endSig.Get()) - day(startSig.Get())) }
	step := func() int { return max(1, span()) }
	t := ui.Untrack(c.Theme)
	root := kit.Card().Style(s.Direction(s.Horizontal), s.Width(s.Fill), s.Gap(t.Space(1)), s.Align(s.Center), s.Padding(theme.InsetBar.Pad())).Role(ui.RoleGroup)
	kit.Arrive(root, s.Transform{Y: t.Space(2)}, 0)
	root.Children(func() {
		for i, action := range []struct {
			name, glyph string
			dir         int
		}{{o.Previous, "chevron-left", -1}, {o.Next, "chevron-right", 1}} {
			b := kit.Press(ui.ButtonBase().Label(action.name).Tooltip(action.name).Style(s.Width(t.Space(8)), s.Height(t.Space(8))).Style(s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(999))).Key(i)
			bHot := kit.
				Hover(b)

			b.Style(s.Background(ui.AnimateColorTo(func() s.Color { return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())) }, ui.Snappy).Get))
			b.Children(func() { ui.Icon(icon.Must(action.glyph)).Style(s.Width(theme.IconSizePx), s.Height(theme.IconSizePx)) })
			b.OnClick(func() {
				days := action.dir * step()
				// 写镜像而不是写指针：值顺着 MirrorPtr 的 Watch 落回宿主的 *start/*end，
				// 这一趟的读数与宿主看到的永远是同一个数。
				startSig.Set(startSig.Peek().AddDate(0, 0, days))
				endSig.Set(endSig.Peek().AddDate(0, 0, days))
				root.SetChanged()
				sound.Play(sound.Select)
				kit.Log("RangeBar", "shifted", "days", days)
			})
		}
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(t.Space(2)), s.Align(s.Center), s.Padding(0, t.Space(1))).Children(func() {
			ui.Icon(icon.Must("calendar")).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).Style(s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
			ui.Text(func() string { return startSig.Get().Format(o.Format) + " – " + endSig.Get().Format(o.Format) }).Style(s.FontSize(t.Rem(0.85)), s.FontWeight(s.Bold), s.Grow(1), s.MinWidth(0), s.SingleLine(true)).
				ContentTransition(ui.ContentTransition{})
			// 单复数与数字一起绑：原先 length/span 是装配期算好的，翻成一天就再也不会回到复数。
			kit.Chip(func() string {
				if span() == 1 {
					return fmt.Sprintf(o.Day, span())
				}
				return fmt.Sprintf(o.Days, span())
			}, s.Palette.TextMuted)
		})
		b := kit.Press(ui.ButtonBase().Label(o.Compare).Style(s.NoShrink(true), s.Radius(999), s.BorderWidth(1), s.BorderColor(s.Palette.Border)).Checked(compareSig.Get))
		bHot := kit.
			Hover(b)

		b.Style(s.Background(ui.AnimateColorTo(func() s.Color {
			return s.Palette.SurfaceHover.Alpha(unit(bHot.Get())).Mix(s.Palette.Accent.Alpha(0.14), unit(compareSig.Get()))
		}, ui.Snappy).Get)).Style(s.TextColor(ui.AnimateColorTo(func() s.Color { return t.Text.Mix(t.Accent, unit(compareSig.Get())) }, ui.Snappy).Get))
		b.Children(func() {
			ui.Row().Style(s.Gap(t.Space(1.5)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2.5))).Children(func() {
				// 图标绑成读数而不是装配期挑一个：两个名字先 Must 过，缺图照样当场 panic。
				on, off := icon.Must("check"), icon.Must("git-compare")
				ui.Icon(func() *ui.SVG {
					if compareSig.Get() {
						return on
					}
					return off
				}).Style(s.Width(theme.IconSizeSmallPx), s.Height(theme.IconSizeSmallPx)).ContentTransition(ui.ContentTransition{})
				ui.Text(o.Compare).Style(s.FontSize(t.Rem(0.8)), s.FontWeight(s.Bold), s.NoShrink(true))
			})
		})
		b.OnClick(func() {
			on := !compareSig.Peek()
			compareSig.Set(on)
			root.SetChanged()
			sound.Play(sound.Select)
			kit.Log("RangeBar", "compare", "value", on)
		})
	})
	return root
}

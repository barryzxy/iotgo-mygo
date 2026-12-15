package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PictogramOptions 用于配置 Pictogram。
type PictogramOptions struct {
	// Per is one icon's value; zero gives 1.
	Per float64
	// Format 打印数值；空则用 "%g"。
	Format string
}

// Pictogram 每名填充一行图标。
func Pictogram(label string, names []string, vs []float64, glyph string, at *int, o PictogramOptions) ui.Element {
	c := ui.Current()
	values("Pictogram", label, names, vs)
	finite("Pictogram", label, o.Per)
	if o.Per < 0 {
		panic(fmt.Sprintf("chart: Pictogram %q per must not be negative", label))
	}
	if o.Per == 0 {
		o.Per = 1
	}
	most := 0
	for _, v := range vs {
		if v < 0 {
			panic(fmt.Sprintf("chart: Pictogram %q values must not be negative", label))
		}
		most = max(most, int(math.Ceil(v/o.Per)))
	}
	if most > 100 {
		panic(fmt.Sprintf("chart: Pictogram %q needs 100 icons a row at most; raise Per", label))
	}
	chosen("Pictogram", label, at, len(names))
	picked := sel(at)
	def(&o.Format, "%g")
	svg := icon.Must(glyph)
	t := ui.Untrack(c.Theme)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(1.5))).Role(ui.RoleList).Label(label)
	return root.Children(func() {
		for i, v := range vs {
			rowAt := i
			full := int(math.Round(v / o.Per))
			tip := names[i] + ": " + fmt.Sprintf(o.Format, v)
			row := kit.Press(ui.ButtonBase().Label(tip).Tooltip(tip).Style(s.Width(s.Fill), s.Justify(s.Start), s.Gap(t.Space(3)), s.Align(s.Center), s.Padding(t.Space(1), t.Space(2)), s.Radius(t.Radius)))
			row.Checked(func() bool { return picked.Get() == rowAt })
			// The row keeps its own hover signal; the shade is a binding that
			// reads hover and the pick, so either rides through without a
			// rebuild.
			hover := ui.NewSignal(false)
			row.OnHover(func(in bool) { hover.Set(in) })
			row.Style(s.Background(ui.AnimateColorTo(func() s.Color {
				return s.Palette.SurfaceHover.Alpha(unit(hover.Get() || picked.Get() == rowAt))
			}, ui.Snappy).Get)).Children(func() {
				kit.Muted(names[i]).Style(s.Width(t.Space(20)), s.NoShrink(true), s.NoWrap(true))
				ui.Row().Style(s.Wrap(true), s.Gap(t.Space(0.5))).Children(func() {
					for k := range most {
						// The ink dims the other rows' glyphs while one is
						// picked, off a binding that reads picked.
						// The glyphs pop in one after another. An Enter animation
						// plays only for an element a diff brings in, and these are
						// there from the window's first frame, so the stagger rides
						// keyframes posed as they paint.
						pop := ui.Keyframes(
							[]ui.Keyframe{{Value: 0.4}, {At: 200 * time.Millisecond, Value: 1, Ease: ui.EaseOut}},
							ui.KeyframeOptions{Delay: time.Duration(k) * 20 * time.Millisecond},
						)
						glyphBox := ui.Icon(svg).Style(s.Width(t.Space(4)), s.Height(t.Space(4)), ui.LivePose(ui.AnimatedPose{Scale: pop}))
						glyphAt := k
						if glyphAt >= full {
							// 超出本行数值的空位，墨色由数据一次定下，读数里一个信号都没有——
							// 套补间只每帧多造一个初值即终值的 Animated。Border 是 token，画进
							// 像素时才由主题填色，所以直接交值也跟得住热切换。
							glyphBox.Style(s.TextColor(s.Palette.Border))
							continue
						}
						// 满位的格要跟着选中走：ink 压暗那一支读的是 picked。
						glyphBox.Style(s.TextColor(ui.AnimateColorTo(func() s.Color {
							ink := tone(t, rowAt)
							if at := picked.Get(); at >= 0 && at != rowAt {
								ink = ink.Alpha(0.4)
							}
							return ink
						}, ui.Snappy).Get))
					}
				})
			})
			row.OnClick(func() {
				choose(root, picked, i, "Pictogram")
			})
		}
	})
}

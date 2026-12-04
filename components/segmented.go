package components

// segmented.go 是「在几个视图之间切换」的那排按钮。用 ui.SegmentedBase：
// 它本身就是一个 radio group（整组只占一个 Tab 停靠点，方向键可切换），
// 这里只负责按 token 画轨道与选中段。

import (
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// SegmentedProps 配置 Segmented。
type SegmentedProps struct {
	// Size 是尺寸档；零值 theme.SizeDefault。
	Size theme.Size
	// Fill 让各段等分父容器宽度（ui.SegmentedBase 的 FillEqually）。
	Fill bool
	// Disabled 禁止切换，整组降不透明度。
	Disabled bool
	// Label 是这组的无障碍名，读屏会念「视图」之类的分组标题。
	Label string
}

// Segmented 绘制分段控件，*selected 是被选中段的下标，切换后由返回元素的
// Changed() 汇报。labels 为空时只画出一条空轨道，不 panic。
//
// 选中段用「抬起来的面」表达（Card 底色 + 一层投影），不只靠颜色：
// 高对比度与色觉障碍下都看得出哪一段是活的。没做滑动的指示条，因为要读
// 兄弟节点的 Bounds() 才能定位，那一帧的延迟会让指示条在快速切换时抖动，
// 而底色淡入已经足够说明「换了一档」。
// 调用前需 c.Key 给予稳定身份。
func Segmented(c *ui.Context, selected *int, labels []string, p SegmentedProps) ui.Element {
	if selected == nil {
		panic("components.Segmented: selected must not be nil")
	}
	pal := theme.Palette(c)
	parts := ui.SegmentedBase(c, selected, len(labels))
	track := parts.Track
	track.Label(p.Label).Tooltip(p.Label).
		AlignItems(ui.Stretch).Gap(theme.Space(c, 0.5)).Padding(theme.Space(c, 0.5)).
		Radius(theme.Radius(c, theme.RadiusMd)).
		Background(pal.Muted).Border(theme.Edge(c), pal.Border).
		Disabled(p.Disabled)
	if p.Disabled {
		track.Opacity(.5)
	}
	track.Children(func() {
		for i, label := range labels {
			drawSegment(c, pal, parts.Segment(i), label, i == *selected, p)
		}
	})
	if p.Fill {
		// 必须在建好各段之后再调用：它要给每个段补 Grow(1)。
		track.FillEqually()
	}
	return track
}

// drawSegment 画一段。hovered 与 selected 分开取：键盘切换时也会换选中段，
// 但指针没动，此时不该有一段顶着悬停底色。
func drawSegment(c *ui.Context, pal theme.Colors, seg ui.Element, label string, selected bool, p SegmentedProps) {
	seg.Label(label).Tooltip(label).
		MinHeight(theme.Height(c, theme.ShapeButton, p.Size)).
		Padding(theme.Space(c, 1), buttonPad(c, p.Size)).
		Radius(theme.Radius(c, theme.RadiusSm)).
		Justify(ui.Center).AlignItems(ui.Center).Shrink(0).
		Disabled(p.Disabled)
	if !p.Disabled {
		seg.Cursor(ui.CursorPointer)
	}
	fg, want := pal.MutedForeground, ui.Transparent
	switch {
	case selected:
		fg, want = pal.Foreground, pal.Card
	case !p.Disabled && seg.Hovered():
		fg, want = pal.Foreground, pal.SubtleHover
	}
	bg := seg.AnimateColor("bg", want, theme.Fade(theme.MotionState))
	seg.Background(bg).TextColor(fg)
	if selected {
		theme.Paint(seg, c, theme.LayerField)
		seg.FontWeight(500)
	}
	seg.Children(func() {
		ui.Text(c, label).FontSize(theme.FontSize(c, 1)).SingleLine().
			Grow(0).Shrink(1)
	})
}

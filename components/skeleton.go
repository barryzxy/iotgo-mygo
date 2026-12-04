package components

// skeleton.go 是内容还没到时的占位块。
//
// MyGo 没有 Skeleton：原生只有 ui.Progress 的不确定扫光和 ui.Spinner，
// 都没有「按将要出现的内容摆形状」这件事。所以这一块是本库自绘的——
// 底用语义色里的 Muted，一条比底亮的带子按 theme.Effects().ShimmerPeriod
// 从左扫到右；周期 <=0 或桌面要求减少动效时它静止不动（见 skeletonSweep），
// 静止的占位不需要每帧一画，所以也不问帧。
//
// 形状由调用方给，因为它最清楚真实内容排成什么样：几行文字、行首有没有
// 头像。读屏那边只需要一句话：整块占位挂一个 RoleStatus + 「正在加载」，
// 里面的小条一律不带名字——一堆矩形念给谁都不是信息。

import (
	"cmp"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// SkeletonProps 配置一块占位。零值是一块撑满所在宽度、一行字高的圆角条。
type SkeletonProps struct {
	// Width、Height 是 DIP。Width 为 0 时撑满，Height 为 0 时取一行字高。
	Width  float32
	Height float32
	// Round 是矩形的圆角档；Circle 为真时是正圆（头像位、圆形图标位）。
	Round  theme.RadiusKind
	Circle bool
}

// Skeleton 画一块占位。它自己不对读屏说话：占位的名字属于整块区域，
// 见 SkeletonText / SkeletonRows 的 Label。
func Skeleton(c *ui.Context, p SkeletonProps) ui.Element {
	pal := theme.Palette(c)
	fx := theme.Effects()
	base := pal.Muted
	// 亮的一头：浅色下把灰底往白推，深色下推的幅度小得多——同样的量
	// 在暗底上看着刺眼，在亮底上却几乎看不出来。
	peakShare := fx.ShimmerPeak
	if c.Theme().Dark {
		peakShare = fx.ShimmerPeakDark
	}
	peak := base.Mix(ui.RGB(255, 255, 255), peakShare)
	height := cmp.Or(p.Height, theme.FontSize(c, 1))
	el := ui.Box(c)
	if p.Circle {
		d := cmp.Or(p.Width, height)
		el = el.Size(d, d).Radius(theme.Radius(c, theme.RadiusFull))
	} else {
		el = el.Height(height).Radius(theme.Radius(c, p.Round))
		if p.Width > 0 {
			el = el.Width(p.Width)
		} else {
			el = el.AlignSelf(ui.Stretch)
		}
	}
	el = el.Shrink(0).Clip()
	if center, ok := skeletonSweep(c); ok {
		// 扫光用渐变而不是叠一层元素：叠一层要为它单独裁剪、单独要帧，
		// 而这里要的只是「底上有一条亮一点的地方」。带宽复用 SweepBand：
		// 不确定进度的扫光与骨架屏的微光是同一种「一条带子扫过去」，
		// 不需要两个各说一遍宽度的 token（周期则分开，两者节奏本就不同）。
		el.LinearGradient(ui.LinearGradient{
			Angle: 90,
			Stops: shimmerStops(base, peak, center, fx.SweepBand/2),
		})
	} else {
		el.Background(base)
	}
	return el
}

// skeletonSweep 给出这一帧扫光带的中心位置（可以跑到块外面去，-0.2~1.2）；
// 该静止时返回 ok=false，同时不去要帧。
func skeletonSweep(c *ui.Context) (float32, bool) {
	period := theme.Effects().ShimmerPeriod
	if period <= 0 || c.Preferences().ReduceMotion {
		return 0, false
	}
	// 位置只由这帧的时间算出来，不存跨帧状态：测试里时钟停在某个刻度，
	// 带子就停在那儿，不会因为「什么时候跑的」而变。
	c.AnimationFrame()
	phase := float32(c.Now().Sub(time.Unix(0, 0))%period) / float32(period)
	return -0.2 + 1.4*phase, true
}

// shimmerStops 把（底、亮、带中心、带半宽）摊成渐变的停靠点，保证 At 从小到大
// 落在 0~1 之内：乱序或越界的停靠点会让渐变反过来画，甚至整块变成亮色。
func shimmerStops(base, peak ui.Color, center, band float32) []ui.GradientStop {
	lo, hi := center-band, center+band
	if hi <= 0 || lo >= 1 {
		// 整条带子还在块外，看不见，也就不必摆中间那个点。
		return []ui.GradientStop{{Color: base, At: 0}, {Color: base, At: 1}}
	}
	stops := []ui.GradientStop{{Color: base, At: 0}}
	if lo > 0 {
		stops = append(stops, ui.GradientStop{Color: base, At: lo})
	}
	stops = append(stops, ui.GradientStop{Color: peak, At: clamp01(center)})
	if hi < 1 {
		stops = append(stops, ui.GradientStop{Color: base, At: hi})
	}
	return append(stops, ui.GradientStop{Color: base, At: 1})
}

// clamp01 把一个比例夹进 0~1。
func clamp01(v float32) float32 { return min(max(v, 0), 1) }

// SkeletonTextProps 配置几行占位文字。
type SkeletonTextProps struct {
	// Lines 是几行，<=0 按一行算。
	Lines int
	// LastWidth 是最后一行占整行的百分比（70 即七成宽）：真实段落极少
	// 正好排满，占位留个短尾比一排齐边更像内容。0 用 60。
	LastWidth float32
	// Height 是每条的高度；0 用一行字高。
	Height float32
	// Round 是圆角档。
	Round theme.RadiusKind
	// Gap 是行距的倍数（theme.Space 的单位）；0 用 1。
	Gap float32
	// Label 是读屏听到的那句话，空时用 "Loading"。
	Label string
}

// SkeletonText 画几行占位文字，最后一行短一截。
func SkeletonText(c *ui.Context, p SkeletonTextProps) ui.Element {
	lines := max(p.Lines, 1)
	col := ui.Column(c).Gap(theme.Space(c, cmp.Or(p.Gap, 1))).AlignSelf(ui.Stretch).
		Role(ui.RoleStatus).Label(cmp.Or(p.Label, "Loading"))
	col.Children(func() {
		for i := range lines {
			sk := SkeletonProps{Height: p.Height, Round: p.Round}
			if i == lines-1 {
				// 最后一行用百分比而不是固定宽度：容器宽窄一变它就跟着变。
				SkeletonLine(c, sk, cmp.Or(p.LastWidth, 60))
				continue
			}
			Skeleton(c, sk)
		}
	})
	return col
}

// SkeletonLine 画一行占位，宽度按父容器的百分比（percent 是百分数，
// 写 70 而不是 0.7）。单独给出来是因为宿主常要「这一行占七成」。
func SkeletonLine(c *ui.Context, p SkeletonProps, percent float32) ui.Element {
	return Skeleton(c, p).AlignSelf(ui.Stretch).MaxWidthPercent(percent)
}

// SkeletonRowsProps 配置一摞占位行，给列表、表格、设备清单这类还没回来的结果。
type SkeletonRowsProps struct {
	// Rows 是几行，<=0 按三行算。
	Rows int
	// Lines 是每行几条文字（含标题那条），<=0 按两条算。
	Lines int
	// Avatar 在每行行首留一个圆块（设备图标、用户头像位）。
	Avatar bool
	// AvatarSize 是那个圆块的档位。
	AvatarSize theme.Size
	// Height 是每条文字的高度；0 用一行字高。
	Height float32
	// Label 是读屏听到的那句话，空时用 "Loading"。
	Label string
}

// SkeletonRows 画一摞占位行。行间不需要分隔线：占位是在说「这里将有内容」，
// 画得多实只会让人以为内容已经出来了。
func SkeletonRows(c *ui.Context, p SkeletonRowsProps) ui.Element {
	rows := max(p.Rows, 3)
	lines := max(p.Lines, 2)
	col := ui.Column(c).Gap(theme.Space(c, 2.5)).AlignSelf(ui.Stretch).
		Role(ui.RoleStatus).Label(cmp.Or(p.Label, "Loading"))
	col.Children(func() {
		for range rows {
			ui.Row(c).AlignItems(ui.Center).Gap(theme.Space(c, 2.5)).
				AlignSelf(ui.Stretch).Children(func() {
				if p.Avatar {
					d := theme.Height(c, theme.ShapeAvatar, p.AvatarSize)
					Skeleton(c, SkeletonProps{Circle: true, Width: d, Height: d})
				}
				body := ui.Column(c).Grow(1).Shrink(1).MinWidth(0).
					Gap(theme.Space(c, 1))
				body.Children(func() {
					for i := range lines {
						sk := SkeletonProps{Height: p.Height}
						if i == 0 {
							// 第一行是标题，比后面的行粗一点。
							sk.Height = cmp.Or(p.Height, theme.FontSize(c, 1.1))
						}
						if i == lines-1 && lines > 1 {
							SkeletonLine(c, sk, 55)
							continue
						}
						Skeleton(c, sk)
					}
				})
			})
		}
	})
	return col
}

package components

// progress.go 是「还要多久」这一类反馈：进度条、转圈、盖在区域上的加载态。
//
// 进度条与转圈都直接用 MyGo 原生的（ui.Progress / ui.Spinner），不在这里重画。
// 前者已经按 c.Theme() 画好填充与轨道、给读屏 progress 角色和 0~1 的取值，负数
// 还是自己会走的扫光：Element.Draw 换掉的正是原生画那条带子的函数（不是往上面
// 再叠一层），所以自绘确实能让扫过一遍的时长听 theme 的 SpinnerPeriod /
// SweepPeriod；但原生的填充色走的是「窗口失焦时强调色变灰」那条内部规则，外壳
// 读不回来，自己画会把这点弄丢——于是那两个 token 只留给真正无原生可依的场合
// （骨架屏借了 SweepBand 当带宽，见 skeleton.go）。
//
// 外壳补的是本库才有的那几件事：按 Tone 换填充色、把 Label 与百分比排成一行、
// 以及区域加载时按住那一下闪动（theme.Effects().LoadingDelay）并把这块区域
// 标成 Busy，让读屏等到内容真的变了再念。

import (
	"cmp"
	"math"
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/theme"
)

// ProgressProps 配置进度条。零值是一条不确定长度、用主题强调色的条。
type ProgressProps struct {
	// Value 是完成的比例（0~1）。给了 Max 它就换成「当前量」，见 Max。
	Value float64
	// Max 大于 0 时按 Value/Max 算比例，省得调用处除零：传字节数、条数即可。
	Max float64
	// Tone 换填充色。ToneNeutral 保留原生的主题强调色——进度本身不是「出事了」，
	// 默认不该抢走文字的量；跑完想变绿由宿主把 Tone 拨成 ToneSuccess。
	Tone Tone
	// Label 是这条进度在说什么：既是读屏听到的名字，也是条上方左边的文字。
	Label string
	// ShowValue 在条上方右边显示百分比。不确定长度时不显示——不知道就不编。
	ShowValue bool
	// Format 覆盖右边那段文字，收到的是算好的比例（0~1）。写「3/10」「2.1 MB/s」
	// 这类靠它；空时用百分比。
	Format func(fraction float64) string
	// Height 是条的厚度（DIP）；0 用原生的那一档（随主题间距走）。
	Height float32
}

// ProgressFraction 算出进度条要的那个比例：Max 大于 0 时按 Value/Max，
// 否则直接用 Value。负数一律收成 -1（「不知道还要多久」），正数夹在 0~1，
// 免得超量时读屏念出 130%。
func ProgressFraction(value, max float64) float64 {
	f := value
	if max > 0 && value > 0 {
		f = value / max
	}
	if f < 0 {
		return -1
	}
	return min(f, 1)
}

// Progress 画一条进度条。带 Label 时它是「文字在上、条在下」的一小块：
// 返回值已经 AlignSelf(Stretch)，放进 ui.Column 就撑满，不必再包一层。
func Progress(c *ui.Context, p ProgressProps) ui.Element {
	f := ProgressFraction(p.Value, p.Max)
	unknown := f < 0
	t := c.Theme()
	pal := theme.Palette(c)
	// 有 Label 或有百分比可说时才多那一行；不确定长度没百分比可说。
	showValue := p.ShowValue && !unknown
	col := ui.Column(c).Gap(theme.Space(c, 1)).AlignSelf(ui.Stretch)
	col.Children(func() {
		var name ui.Element
		if p.Label != "" || showValue {
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Gap(theme.Space(c, 2)).Children(func() {
				if p.Label != "" {
					name = ui.Text(c, p.Label).Shrink(1).MaxWidthPercent(100)
				}
				if showValue {
					ui.Text(c, progressText(f, p.Format)).Shrink(0).Grow(0).
						TextColor(pal.MutedForeground)
				}
			})
		}
		bar := ui.Progress(c, f).AlignSelf(ui.Stretch)
		// 条自己需要一个名字：上面那行字是独立节点，读屏未必会把它算作条的名字，
		// 所以 LabelledBy 指过去（Label 非空时那一行一定画了，name 一定赋过值）。
		if p.Label != "" {
			bar.LabelledBy(name)
		}
		if p.Tone != ToneNeutral {
			bar.TextColor(toneColor(t, p.Tone))
		}
		if p.Height > 0 {
			bar.Height(p.Height)
		}
	})
	return col
}

// progressText 是条上方右边那几个字。默认百分比（四舍五入，不写 42.3%），
// 宿主给了 Format 就听宿主的。
func progressText(fraction float64, format func(float64) string) string {
	if format != nil {
		return format(fraction)
	}
	return strconv.Itoa(int(math.Round(fraction*100))) + "%"
}

// SpinProps 配置转圈。零值是只有一个转圈、没有文字。
type SpinProps struct {
	// Text 说明现在在做什么，同时也是转圈的无障碍名。空时就剩一个转圈，
	// 名字由宿主在外面用 Label 给（图标旁边本来就该有文字，见图标约定）。
	Text string
	// Tone 换转圈颜色；中性档跟着主题走（原生用的是次要文字色）。
	Tone Tone
	// Size 是转圈与文字的档位。转圈的高度等于字号，所以这里换算的是字号。
	Size theme.Size
}

// Spin 画一个转圈，可选带一句「正在做什么」。
//
// 原生 Spinner 已经知道自己转（一圈的时长由引擎掌握，读屏看到的是一个
// 不确定长度的进度指示），这里只是把它和本库的文字排成一行。
func Spin(c *ui.Context, p SpinProps) ui.Element {
	t := c.Theme()
	pal := theme.Palette(c)
	glyph := theme.Icon(c, p.Size)
	row := ui.Row(c).Gap(theme.Space(c, 1.5)).AlignItems(ui.Center).
		Label(cmp.Or(p.Text, "Loading"))
	row.Children(func() {
		sp := ui.Spinner(c).FontSize(glyph).Shrink(0)
		if p.Tone != ToneNeutral {
			sp.TextColor(toneColor(t, p.Tone))
		}
		if p.Text != "" {
			ui.Text(c, p.Text).Shrink(1).MaxWidthPercent(100).
				FontSize(glyph).TextColor(pal.MutedForeground)
		}
	})
	return row
}

// overlayTiming 记住这一轮加载是从哪一帧开始的，用来实现「等一下再显示指示」。
// 存在 ui.Local 里：跨帧的只有时间点，不存元素句柄。
type overlayTiming struct {
	start time.Time
	shown bool
}

// SpinOverlay 画 content，并在 loading 为真时把它压暗、在上面浮一个转圈。
//
// 与直接在内容位置换成 Spin 相比，这里保住的是原来那份数据：刷新点表、
// 重新扫描这类「旧结果还在屏幕上」的加载，内容抖一下比空一下好读。
// 两块区域之间的差别是 theme 的 LoadingDelay——比它更早结束的加载不配
// 有一个指示，否则每次点都闪一下转圈。返回的元素会 Grow 填满给它的格子。
func SpinOverlay(c *ui.Context, loading bool, p SpinProps, content func()) ui.Element {
	fx := theme.Effects()
	box := ui.Box(c).Grow(1).MinHeight(0)
	st := ui.Local(box, "spinOverlay", func() overlayTiming { return overlayTiming{} })
	// 什么时候该把指示撤掉：加载一结束就归零，下次从头等起。
	if !loading {
		st.start = time.Time{}
		st.shown = false
	} else if st.start.IsZero() {
		st.start = c.Now()
	}
	if loading && !st.shown {
		if left := fx.LoadingDelay - c.Now().Sub(st.start); left > 0 {
			// 还差一会儿：约一帧到点再看，不空转要帧。
			c.After(left)
		} else {
			st.shown = true
		}
	}
	waiting := loading && st.shown
	box.Children(func() {
		wrap := ui.Box(c).Fill()
		if waiting {
			wrap.Busy(true)
		}
		// 压暗是几何之外的变化，用 Fade 让它在「减少动效」下照样过渡；
		// 目标值随 waiting 走，加载结束时它会自己回到不压暗。
		target := float32(1)
		if waiting && fx.RefreshOpacity > 0 {
			target = fx.RefreshOpacity
		}
		wrap.Opacity(wrap.AnimateTo("refresh", target, theme.Fade(theme.MotionState)))
		wrap.Children(content)
		if waiting {
			ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).Center().
				Children(func() { Spin(c, p) })
		}
	})
	return box
}

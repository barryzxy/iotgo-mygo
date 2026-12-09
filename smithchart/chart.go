package smithchart

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// keyStep 为方向键一次移动的步长，占圆盘半径的比例：足以走到兴趣点，
// 又能在该停处停下。
const keyStep = 0.02

// Grid 指定图表网格由哪些环族构成。
type Grid struct {
	// Density 为各族选取绘制用的阶梯，供调用方要更密或更疏的图、
	// 而非自列环值。下方显式 Resistance/Reactance 优先；
	// Density 为零表示不表态。
	Density Density
	// Resistance 与 Reactance 为各族绘制的数值，单位与系统一致。
	// 省略则用纸质图默认环；空切片表示该族不绘制。
	Resistance []float64
	Reactance  []float64
	// Admittance 在同一圆盘上叠绘电导/电纳网，相对阻抗网转半圈：
	// 同一图反向阅读，即并联等效。自有 Density 控制疏密，
	// 两网皆满会糊成一片；下方一对切片可选只绘其中一族。
	// 所绘环即阻抗环翻转，故以电导读数时整盘亦需旋转，见 Props.Rotate。
	Admittance        bool
	AdmittanceDensity Density
	// Conductance 与 Susceptance 为第二网两族的取值，规则同阻抗对：
	// 省略则密度给出整架阶梯，空切片则该族不绘。
	// 因而可一族一族开关，例如只绘电导环不要电纳弧。
	// 两族皆空则仍请求导纳网但不绘任何曲线——开关在调用方，
	// 图表不应捏造未要求的曲线。
	Conductance []float64
	Susceptance []float64
	// Thin 裁去所绘各阶梯（含命名网格与底下稠密网）在轴两端过密处。
	// 各族曲线汇聚于开路，匹配点之后又汇向短路，长阶梯在轴两端成墨墙。
	// 启用后仅当某梯级距前一保留梯级、自匹配中心量起有足够间距才绘制；
	// 尾段每深入一阶间距加倍：中段保留全阶梯，外侧逐步变疏而非一刀切，
	// 数字随所标曲线。
	Thin bool
}

// Labels 指定绘制哪些图表自有标记。标记内容从不用词：
// 环用数字、圆边用波长份或角度，故此处无需本地化即可阅读。
type Labels struct {
	// Rings 在圆边写向发生器方向的波长，并标下一格的起点。
	Rings bool
	// RimLoad 在发生器列外再加同刻度第二列（向负载方向读数）。
	// RimDegrees 再外写反射系数角度（度）。
	RimLoad    bool
	RimDegrees bool
	// Resistance 在环与轴交点处标电阻；Reactance 在弧伸出盘缘处标电抗。
	Resistance bool
	Reactance  bool
	// Conductance 与 Susceptance 用第二网色标其环与弧。
	// Grid.Admittance 未绘或该族被清空时不写，免得标注不存在的曲线。
	// 二者不画曲线，曲线仍由 Grid 绘制。
	Conductance bool
	Susceptance bool
	// FineGrid 此处唯一不写数字的选项：纸质图在命名环下铺的稠密网，便于插读。
	FineGrid bool
	// Axis 为零电抗线，自短路画至开路；网格横穿并沿其编号，缺之则数字悬空。
	// 单独列出，以便只要扫掠、不要任何坐标线。
	Axis bool
	// Coordinates 画与轴正交的另一坐标线：反射系数纯虚的点，
	// 供与轴的偏移对照，纸质图亦有。
	Coordinates bool
	// Quality 用等 Q 弧绕盘，每条过短路、开路，在弧顶标 Q；
	// 表示电路相对其电阻的反应性，单族环无法单独说明。
	Quality bool
	// StandingWave 沿轴绘制驻波电压，把所持读数说成线而非点。
	// 须有读数才绘制，见 standing.go。
	StandingWave bool
}

// AllLabels 打开图表所能写出的全部标记，供文档插图或手绘示例。
// 轴始终包含；坐标线、Q 弧与驻波不含，因属盘上推算而非盘自带刻度。
func AllLabels() Labels {
	return Labels{
		Rings:      true,
		RimLoad:    true,
		RimDegrees: true,
		FineGrid:   true,
		Resistance: true,
		Reactance:  true,
		Axis:       true,
	}
}

// anyRim 表示是否在盘缘外写任一列数字，即图表向布局预留圆边空间。
func (l Labels) anyRim() bool { return l.Rings || l.RimLoad || l.RimDegrees }

// Point 表示图表上标出的一个阻抗点。
type Point struct {
	Z Z
	// Name 为调用方名称，写在点旁；图表无自有文案，无名则仅圆点。
	Name string
	// Color 为点色；调用方有指定则用，否则用 palette。
	Color s.Color
	// VSWR 经该点画驻波比圆，使比值可沿图目视追踪。
	VSWR bool
}

// Trace 为扫掠：相继测得的阻抗用线连接。
type Trace struct {
	Name   string
	Points []Z
	Color  s.Color
	Style  Style
	// FreqHz 为各点频率（Hz）。FreqGradient 且 len(FreqHz)==len(Points) 时，
	// 笔划由低频向高频着色。
	FreqHz []float64
	// FreqGradient 沿 FreqHz 为扫掠着色。
	FreqGradient bool
	// Arrows 在扫掠上画方向 chevron。
	Arrows bool
	// ArrowEvery 为相邻箭头间隔的段数；零则大约每条扫掠八个。
	ArrowEvery int
}

// Props 为展示图表所需的全部属性。
type Props struct {
	Grid   Grid
	Labels Labels
	Points []Point
	Traces []Trace
	// View 为应用对图表的状态：指针所求读数及读取时尺寸。
	// 省略则只显示网格与点，图表自身不记读数。
	View *View
	// Palette 为图表外观；省略则跟随窗口主题。
	Palette *Palette
	// Label 供辅助技术命名图表，用应用语言，是图表向调用方索要的唯一字符串。
	Label string
	// Rotate 绕中心顺时针旋转整图（度）。半圈为导纳图：
	// 短路读作开路、阅读方向相反，圆盘与数字不变，仅持握方式变。
	// 四分之一圈相当于挂在墙上从顶部阅读。
	Rotate float64
	// Scale 为圆盘占布局盒的比例：1 或未说则为留刻度后最大圆盘；
	// 更大则放大且边缘可超出可视区，适合读数挤在局部；
	// 更小则整图缩小。指针、按键与圆边刻度均随该圆盘，故缩放不改变读数含义。
	Scale float64
	// Snap 指定指针吸附到何处：所经扫掠或所指网格交叉。
	// 未启用则为光标下的 plain 位置。仅指针吸附，方向键仍逐步走格，
	// 否则吸附交叉后无法用键越过交叉。
	Snap Snap
	// OnPick 在指针松开或 Enter 确认时以阻抗回调。
	// 为 nil 则不接指针与按键，图仅供观看。
	OnPick func(Z)
	// ReferenceZ0 为系统阻抗（欧姆）。为正时写在指针读数旁及无障碍描述中。
	ReferenceZ0 float64
}

// View 保存图表在两次 build 间的状态；自有字段为显示内容，其余为帧间衔接。
type View struct {
	// Picked 为指针或按键最后置放的读数，Shown 表示是否显示读数；由图表写入。
	// 应用若要用 Show 自定读数，则存平面位置而非阻抗：
	// 盘右为开路，阻抗往返会失位置。
	Picked Z
	Shown  bool

	gamma Gamma
	held  bool
	disk  disk
	// pal 为上一帧绘制所用外观，与 disk 成对保存：指针无主题可问，
	// 吸附须对准已绘网格而非抽稀前的阶梯。
	pal Palette
	// keys 是这棵树自己的根元素：1.0 里 Element 不再一帧就过期，握住它就能在事件里
	// 调 Focus、也能像现在这样给它挂快捷键，所以旧的 ui.Handle 消失了。
	keys ui.Element
	// desc 是无障碍读数：1.0 里改字段不会自动刷新 Description。
	desc *ui.Signal[string]
}

// Show 将读数置于给定阻抗，等同指针在该处松手。
// 盘外位置无效，会清除读数而非推到边缘冒充已测。
func (v *View) Show(z Z) {
	g := FromZ(z)
	if !g.Inside() {
		v.Shown = false
		v.syncDesc(nil)
		return
	}
	v.set(g)
}

// Place 返回读数的平面位置，与读作何阻抗不同：
// 盘缘无法往返成阻抗，求 VSWR 等须从位置算。
// 无读数时返回圆心，Shown 亦为假。
func (v *View) Place() Gamma { return v.gamma }

// set 在确定读取某位置后更新内部状态。
func (v *View) set(g Gamma) {
	v.gamma, v.Picked, v.Shown = g, g.Z(), true
}

func (v *View) syncDesc(readout func() string) {
	if readout == nil {
		if v.desc != nil {
			v.desc.Set("")
		}
		return
	}
	if v.desc == nil {
		v.desc = ui.NewSignal("")
	}
	v.desc.Set(readout())
}

// chart 是一次 build 的 Chart 实现；不跨 build 持有状态，props/view/应用状态才持久。
type chart struct {
	props Props
	view  *View
}

func newChart(props Props) *chart {
	ch := &chart{props: props, view: props.View}
	if ch.view == nil {
		ch.view = &View{}
	}
	return ch
}

// Chart 以原生组件展示 Smith 图：在应用视图中调用一次，填满布局所给区域。
//
//	smithchart.Chart(c, smithchart.Props{
//		Points: []smithchart.Point{{Z: a.feeder, VSWR: true}},
//		Labels: smithchart.Labels{Rings: true, Resistance: true, Reactance: true},
//	示例：	View:   &a.smithView, Label: "Smith Chart", OnPick: a.noteSmith,
//	})
//
// 返回 Element，应用不可长期持有：仅 props、view 与句柄可跨 build。
func Chart(props Props) ui.Element {
	return newChart(props).build()
}

// palette 为图表配色：调用方提供则用其值，未填项从主题补齐。
func (ch *chart) palette() Palette {
	c := ui.Current()
	pal := DefaultPalette(ui.Untrack(c.Theme))
	if ch.props.Palette != nil {
		pal = ch.props.Palette.filled(pal)
	}
	return pal
}

func (ch *chart) build() ui.Element {
	pal := ch.palette()
	root := ui.Box().Key("smithchart").Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip))
	root.Ref(&ch.view.keys)
	root.Draw(func(p *ui.Painter, r ui.Rect) {
		// 指针坐标属元素自身，disk 按盒测量，绘制时再平移：
		// 下一帧事件须对照此 disk。
		// 旋转作用于指针所读的同一 disk，翻转图拾取所绘位置而非直图位置。
		ch.view.disk = diskFor(ui.Rect{W: r.W, H: r.H}, ch.margin(pal)).
			turned(ch.props.Rotate * math.Pi / 180).zoomed(ch.zoom())
		ch.view.pal = pal
		// 盒是图表对应用的承诺；放大越界时保留盘心而非圆边：
		// 此处裁剪，因盒 Clip 不约束 Draw，未裁的圆边数字会压到邻项标题。
		p.Clip(r, 0, func() {
			ch.paint(p, pal, ch.view.disk.offset(r.X, r.Y), r)
		})
	})
	if ch.view.desc == nil {
		ch.view.desc = ui.NewSignal(ch.readout())
	}
	root = root.Label(ch.props.Label).Description(ch.view.desc)
	if ch.props.OnPick != nil {
		root = root.Focusable().
			OnPointerMove(func(x, y float32) { ch.look(x, y) }).
			OnPointer(ch.pointer())
		ch.bindKeys()
	}
	return root
}

// zoom 返回圆盘占盒比例。未指定则为 1，即默认全占；
// 其他值相对当前盒计算，请求两倍空间则半径加倍而非夹到同半径。
func (ch *chart) zoom() float32 {
	if ch.props.Scale <= 0 {
		return 1
	}
	return float32(ch.props.Scale)
}

// margin 为盘缘外数字各占去每边的宽度。
// 盒太窄仍取最大内接圆；数字可溢出而不缩小所标网格。
func (ch *chart) margin(pal Palette) float32 {
	if ch.props.Labels.anyRim() {
		return rimRoom(pal, ch.props.Labels)
	}
	if ch.props.Labels.Reactance || ch.props.Labels.Resistance {
		return pal.TextSize * 0.6
	}
	return 0
}

// rimRoom 为圆边刻度带伸出盘缘的距离。数字随圆边旋转，
// 沿半径占高而非宽；最外为收口圆，量至该圆再加半线宽，
// 避免布局裁切线。在请求列中取最外列及其数字度量。
func rimRoom(pal Palette, l Labels) float32 {
	columns := rimColumns(l, pal)
	if len(columns) == 0 {
		return 0
	}
	return rimBezel(columns, pal) + 2
}

// pointer 处理鼠标与触摸：所指位置按绘制网格的同一映射读成阻抗，
// 松手时把阻抗交给应用。
//
// 1.0 把「这一帧有没有事件」换成了回调，所以旧的 `func(ui.InputEvent) bool`（返回值
// 说这个事件被吃掉了吗）落成 `func(ui.PointerEvent)`：OnPointer 只会把指针真正落在
// 本件上的事件送进来，不再需要有人回答消不消费。系统接管的那次松手也不再是
// `InputPointerUp` 带着 Canceled 标志，而是单独的 `ui.PointerCancel`。
// 要把 Picked/held 换成信号，绘制读它们，指针才跟得上手。
func (ch *chart) pointer() func(ui.PointerEvent) {
	return func(ev ui.PointerEvent) {
		v := ch.view
		if v.disk.R <= 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 {
				return
			}
			ch.look(ev.X, ev.Y)
			v.held = true
		case ui.PointerMove:
			ch.look(ev.X, ev.Y)
		case ui.PointerRelease:
			held := v.held
			v.held = false
			// 还在图上松手才是「我就是要这个阻抗」；否则只是一次拖动的结束。
			if held && v.Shown {
				ch.props.OnPick(v.Picked)
			}
		case ui.PointerCancel:
			// 系统把指针拿走了（触控手势、窗口失焦）：拖动到此为止，但不许把它
			// 说成一次选择，否则一次误触就成了 app 收到的读数。
			v.held = false
		}
	}
}

// look 读指针下阻抗：在盘内则更新，在刻度带或盘外则无读数，
// 贴边不等于测量。启用 Snap 时先吸附最近扫掠或交叉再读，
// 使绘制、读数与 OnPick 一致。
func (ch *chart) look(x, y float32) {
	g := ch.view.disk.gammaAt(x, y)
	if !g.Inside() {
		ch.view.Shown = false
		ch.view.syncDesc(nil)
		return
	}
	ch.view.set(ch.snap(g))
	ch.view.syncDesc(ch.readout)
}

// bindKeys 无指针时移动读数，使图表成为控件：方向键步走平面，Enter 同松手确认。
func (ch *chart) bindKeys() {
	step := func(dx, dy float64) func() {
		return func() {
			v := ch.view
			g := v.gamma
			if !v.Shown {
				// 尚无读数时从匹配中心起步，而非盘缘。
				g = Gamma{}
			}
			g.Re += dx * keyStep
			g.Im += dy * keyStep
			if g.Magnitude() > 1 {
				// 走出圆盘则止于边缘上，恰好在圆周：
				// 略内缩会继续走向开路并读出荒谬电阻。
				g = At(g.Angle(), 1)
			}
			v.set(g)
			v.syncDesc(ch.readout)
		}
	}
	ch.view.keys.OnShortcut(0, ui.KeyLeft, step(-1, 0))
	ch.view.keys.OnShortcut(0, ui.KeyRight, step(1, 0))
	ch.view.keys.OnShortcut(0, ui.KeyUp, step(0, 1))
	ch.view.keys.OnShortcut(0, ui.KeyDown, step(0, -1))
	ch.view.keys.OnShortcut(0, ui.KeyEnter, func() {
		v := ch.view
		if !v.Shown {
			return
		}
		ch.props.OnPick(v.Picked)
	})
}

// readout 为无障碍自述：指针读数或所列点。数字无需翻译，故由图表自报。
func (ch *chart) readout() string {
	ref := ""
	if ch.props.ReferenceZ0 > 0 {
		ref = FormatReferenceZ0(ch.props.ReferenceZ0) + ". "
	}
	if ch.view.Shown {
		return ref + FormatZ(ch.view.Picked)
	}
	var parts []string
	for _, p := range ch.props.Points {
		g := FromZ(p.Z)
		if !g.Inside() {
			continue
		}
		if p.Name != "" {
			parts = append(parts, p.Name+" "+FormatZ(p.Z))
			continue
		}
		parts = append(parts, FormatZ(p.Z))
	}
	if len(parts) == 0 {
		return strings.TrimSpace(ref)
	}
	return ref + strings.Join(parts, ", ")
}

package flow

import (
	"fmt"
	"strings"
)

// Box 是画面单位中的矩形。
type Box struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	W float32 `json:"w"`
	H float32 `json:"h"`
}

// Right、Bottom 为框的右、下边界。
func (b Box) Right() float32  { return b.X + b.W }
func (b Box) Bottom() float32 { return b.Y + b.H }

// Center 为框中心。
func (b Box) Center() Point { return Point{b.X + b.W/2, b.Y + b.H/2} }

// Point 是画面单位中的位置。
type Point struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// ShapeKind 是节点绘制、填充与命中的轮廓。
type ShapeKind int

const (
	// ShapeRect 为普通矩形：零值，未声明形状即为矩形。
	ShapeRect ShapeKind = iota
	// ShapeRectRound 为带 palette 圆角的矩形。
	ShapeRectRound
	// ShapeTriangle 指向右，如放大级。
	ShapeTriangle
	// ShapeTriangleUp 指向上。
	ShapeTriangleUp
	// ShapeTrapezoid 右侧收窄，如滤波器或号筒。
	ShapeTrapezoid
	// ShapeDiamond 为菱形，用于开关与判决。
	ShapeDiamond
	// ShapeCircle 为填满外框的椭圆。
	ShapeCircle
	// ShapeGroup 为子项浅色框，标题在上。
	ShapeGroup
	// ShapePath 绘制 SVG 路径，用于基元未覆盖的符号：天线、变压器等。数据在 Node.SVG。
	ShapePath
)

// Side 为端口在节点框上的位置。
type Side int

const (
	SideLeft Side = iota
	SideRight
	SideTop
	SideBottom
	// SideCenter 为正中，用于无起点的引线。
	SideCenter
)

// RowKind 为节点列表一行显示的内容。
type RowKind int

const (
	// RowIndicator 为带状态点的标签：零值。
	RowIndicator RowKind = iota
	// RowValue 为带数字的标签，按 Format 与 Unit。
	RowValue
	// RowText 为带文字值或仅标签。
	RowText
	// RowTrend 为 RowValue 并在旁绘制近期走势：同标签读数加走向。
	RowTrend
)

// RowLayout 为节点内行的排布方式。
type RowLayout int

const (
	// RowStack 逐行堆叠，标签起、点止：零值。
	RowStack RowLayout = iota
	// RowGrid 尽量多列铺开，如锁框下「external, wind, door」行。
	RowGrid
	// RowBracket 均分宽并列于支线下，联锁一行多读作一项多条件而非多项检查。
	RowBracket
)

// RouteKind 为连线在端口间的寻路方式。
type RouteKind int

const (
	// RouteStraight 直线相连：零值，也是本屏管线画法，只走端口间更易目追。
	RouteStraight RouteKind = iota
	// RouteOrthogonal 沿轴圆角折线，需垂直离侧且不横穿中间障碍。
	RouteOrthogonal
)

// FlowKind 为沿连线移动的内容种类。
type FlowKind int

const (
	// FlowNone 静止管线：零值。
	FlowNone FlowKind = iota
	// FlowForward 虚线自 From 向 To。
	FlowForward
	// FlowBackward 反向。
	FlowBackward
	// FlowPulse 单格往返，如轮询检查或联锁。
	FlowPulse
	// FlowGlow 亮头暗尾沿管移动，表示此刻有物在线而非仅可载流。
	FlowGlow
)

// ArrowMode 为连线哪些端画箭头。
type ArrowMode int

const (
	// ArrowAuto 有流动时在 To 画箭头：零值。
	ArrowAuto ArrowMode = iota
	// ArrowAlways 总在 To 画，不论流动。
	ArrowAlways
	// ArrowBoth 两端都画。
	ArrowBoth
	// ArrowNever 不画。
	ArrowNever
)

// State 为 tag 所报画面部件在做什么。
type State int

const (
	// StateUnknown 无值或过旧不可信：绘灰。
	StateUnknown State = iota
	// StateOff 未激励、空闲：暗。
	StateOff
	// StateOn 正常运行。
	StateOn
	// StateWarn 超出舒适范围仍运行。
	StateWarn
	// StateAlarm 须操作员处置。
	StateAlarm
	// StateFault 故障：级烧、转换坏等。
	StateFault
)

// String 为日志与测试命名状态。
func (s State) String() string {
	switch s {
	case StateOff:
		return "off"
	case StateOn:
		return "on"
	case StateWarn:
		return "warn"
	case StateAlarm:
		return "alarm"
	case StateFault:
		return "fault"
	}
	return "unknown"
}

// Style 覆盖节点或行外观，颜色写为 "#rgb"、"#rgba"、"#rrggbb"、"#rrggbbaa"。
// 零值字段跟 palette，画面只写要改的。
type Style struct {
	Fill        string  `json:"fill,omitempty"`
	Border      string  `json:"border,omitempty"`
	Text        string  `json:"text,omitempty"`
	Radius      float32 `json:"radius,omitempty"`
	BorderWidth float32 `json:"borderWidth,omitempty"`
}

// LinkStyle 覆盖连线外观。
type LinkStyle struct {
	Color  string    `json:"color,omitempty"`
	Live   string    `json:"live,omitempty"` // 流动部分，以及仍载流的静止线
	Width  float32   `json:"width,omitempty"`
	Dash   []float32 `json:"dash,omitempty"` // 静止线型，画面单位
	Arrows ArrowMode `json:"arrows,omitempty"`
}

// Node 是画面的一个框、符号或框架。
type Node struct {
	// ID 在 Doc 内唯一：元素 key 及回调、View.RevealTo 所用。
	ID string `json:"id"`
	// Shape 为轮廓；SVG、SVGBox 仅 ShapePath 需要。
	Shape ShapeKind `json:"shape,omitempty"`
	// SVG 为路径数据，等同 SVG d，用于 ShapePath。
	SVG string `json:"svg,omitempty"`
	// SVGBox 为数据绘制范围，视图映射到 Box；24×24 图标即 Box{W:24,H:24}。恒写入：
	// 文件写出每部分每字段，读者不必猜省略含义。
	SVGBox Box `json:"svgBox"`

	Box Box `json:"box"`
	// Title 为组件名，可含换行，如窄级手折标签。
	Title string `json:"title,omitempty"`
	// TitleSize 为画面单位字号；零用 palette。
	TitleSize float32 `json:"titleSize,omitempty"`
	// Rows 为内部标签与状态列表。
	Rows []Row `json:"rows,omitempty"`
	// RowLayout 为行如何排。
	RowLayout RowLayout `json:"rowLayout,omitempty"`
	// Tag 为节点自身状态来源；行无 tag 时显示此 tag。
	Tag   string `json:"tag,omitempty"`
	Style Style  `json:"style"`
	// Hidden 隐藏节点、其行及相连连线。
	Hidden bool `json:"hidden,omitempty"`
}

// Row 为节点列表一行。
type Row struct {
	Label string `json:"label,omitempty"`
	// Tag 为值来源；空则退回节点 tag。
	Tag  string  `json:"tag,omitempty"`
	Kind RowKind `json:"kind,omitempty"`
	Unit string  `json:"unit,omitempty"`
	// Format 为 RowValue 的浮点动词，如 "%.1f"。
	Format string `json:"format,omitempty"`
	// Trend 为 RowTrend 数值走势，最旧在前。画面只绘制不管填：
	// 保有历史的应用填入，无则画平线。
	Trend []float64 `json:"trend,omitempty"`
	Style Style     `json:"style"`
}

// Port 为连线一端：节点侧面或画布上的点。
type Port struct {
	// Node 为节点 ID，Side 为所接侧面。
	Node string `json:"node,omitempty"`
	Side Side   `json:"side,omitempty"`
	// At 为画布点，用于无节点的引线：锁框内支路、天线馈线等。
	At *Point `json:"at,omitempty"`
}

// Link 为两端口间的管道或引线。
type Link struct {
	// ID 可选，仅画面自有簿记用，不必唯一。
	ID   string `json:"id,omitempty"`
	From Port   `json:"from"`
	To   Port   `json:"to"`
	// Via 为连线途经点（画面单位）；有则停止自动路由仅经此转折。
	Via   []Point   `json:"via,omitempty"`
	Route RouteKind `json:"route,omitempty"`
	Flow  FlowKind  `json:"flow,omitempty"`
	// Tag 声明是否载流；空则在 Flow 非 FlowNone 时视为载流。
	Tag   string    `json:"tag,omitempty"`
	Style LinkStyle `json:"style"`
}

// Doc 为整屏：部件、引线及尺寸。
type Doc struct {
	// Name 为画面标题，用于可访问描述。
	Name string `json:"name"`
	// Width、Height 为画面单位，视图自适应之框。1920×800 为常见板幅，作者须声明；
	// 无尺寸由 Validate 拒绝而非静默用他人尺寸。
	Width  float32 `json:"width"`
	Height float32 `json:"height"`
	// Background 为画布色；空跟 palette。
	Background string `json:"background,omitempty"`

	Nodes []Node `json:"nodes,omitempty"`
	Links []Link `json:"links,omitempty"`

	// hist 记编辑途中的状态，不属于画面文件：保存写画面而非来路。
	hist *History[[]byte]
}

// NodeByID 返回该 ID 节点，或 nil。
func (d *Doc) NodeByID(id string) *Node {
	for i := range d.Nodes {
		if d.Nodes[i].ID == id {
			return &d.Nodes[i]
		}
	}
	return nil
}

// VisibleNodes 为视图绘制的节点，按写入顺序。
func (d *Doc) VisibleNodes() []Node {
	out := make([]Node, 0, len(d.Nodes))
	for _, n := range d.Nodes {
		if !n.Hidden {
			out = append(out, n)
		}
	}
	return out
}

// touches 报告连线是否在该节点有端。
func (l *Link) touches(id string) bool { return l.From.Node == id || l.To.Node == id }

// VisibleLinks 为视图绘制的连线：两端均可见。
func (d *Doc) VisibleLinks() []Link {
	out := make([]Link, 0, len(d.Links))
	for _, l := range d.Links {
		if l.From.Node != "" {
			if n := d.NodeByID(l.From.Node); n == nil || n.Hidden {
				continue
			}
		}
		if l.To.Node != "" {
			if n := d.NodeByID(l.To.Node); n == nil || n.Hidden {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// Validate 检查否则只在绘制时才暴露的问题：画面宜早失败。
func (d *Doc) Validate() error {
	if d.Width <= 0 || d.Height <= 0 {
		return fmt.Errorf("flow: screen %q has no size", d.Name)
	}
	seen := make(map[string]bool, len(d.Nodes))
	for _, n := range d.Nodes {
		switch {
		case n.ID == "":
			return fmt.Errorf("flow: a node has no ID")
		case seen[n.ID]:
			return fmt.Errorf("flow: duplicate node ID %q", n.ID)
		case n.Box.W <= 0 || n.Box.H <= 0:
			return fmt.Errorf("flow: node %q has no size", n.ID)
		case n.Shape == ShapePath && !symbolOK(n.SVG):
			return fmt.Errorf("flow: node %q is a path with no data that reads", n.ID)
		case n.Shape == ShapePath && (n.SVGBox.W <= 0 || n.SVGBox.H <= 0):
			return fmt.Errorf("flow: node %q has a path with no box to fit", n.ID)
		}
		seen[n.ID] = true
		for _, r := range n.Rows {
			if r.Kind == RowValue && r.Format != "" && !formatOK(r.Format) {
				return fmt.Errorf("flow: node %q row %q has format %q, which is not one number", n.ID, r.Label, r.Format)
			}
		}
	}
	for _, l := range d.Links {
		for _, p := range [2]Port{l.From, l.To} {
			if p.At != nil {
				continue
			}
			if p.Node == "" {
				return fmt.Errorf("flow: a link has an end with neither a node nor a place")
			}
			if d.NodeByID(p.Node) == nil {
				return fmt.Errorf("flow: a link ends at %q, which is not a node of this screen", p.Node)
			}
		}
	}
	return nil
}

// formatOK 报告 format 是否只打印一个数：行 format 来自作者，错误动词会在运行时印进画面。
func formatOK(format string) bool {
	return !strings.Contains(fmt.Sprintf(format, 1.5), "%!")
}

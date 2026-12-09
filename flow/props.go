package flow

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// NodeRef 是应用回调所见的节点：是什么，在画面单位中何处。
type NodeRef struct {
	ID    string
	Title string
	Shape ShapeKind
	Box   Box
	Tag   string
}

func nodeRefOf(n Node) NodeRef {
	return NodeRef{ID: n.ID, Title: n.Title, Shape: n.Shape, Box: n.Box, Tag: n.Tag}
}

// LinkRef 是应用回调所见的管线：连线本身及操作员所指的画面单位位置。
// 同处经过两次的支路按该位置区分。
type LinkRef struct {
	Link Link
	At   Point
}

// ViewOptions 是操作员可对画面做的及限度。零值禁止一切：固定框只读显示不需任何项。
type ViewOptions struct {
	// EnableZoom 添加放大缩小按钮。
	EnableZoom bool
	// EnablePan 允许指针拖拽画面，画布可用滚轮与触控板滚动。
	EnablePan bool
	// ShowFitButton 添加一次显示整屏的按钮。
	ShowFitButton bool
	// EnableHistory 添加前进后退（按钮与键）。本身不承诺：仅经 ResetHistory 或 Commit 的画面有可退状态。
	// 墙面画面未在编排，操作员无物可撤销。
	EnableHistory bool
	// EnableMinimap 在画布远离工具栏的角浮动整屏缩略图，点击可跳转。墙面已显全屏，不需此项。
	EnableMinimap bool
	// ShowPorts 为每条管线两端画方口，编排时显示引线插位。墙面隐藏：操作员读设备而非接线。
	ShowPorts bool
	// MinZoom、MaxZoom 限制缩放；ZoomStep 为按钮每按一次的倍率因子。默认 0.2、4、1.4。
	MinZoom  float32
	MaxZoom  float32
	ZoomStep float32
	// StaleAfter 为值可陈旧多久，超则显示为无而非旧值。
	StaleAfter time.Duration
}

func (o ViewOptions) min() float32 {
	if o.MinZoom > 0 {
		return o.MinZoom
	}
	return 0.2
}

func (o ViewOptions) max() float32 {
	if o.MaxZoom > 0 {
		return o.MaxZoom
	}
	return 4
}

func (o ViewOptions) step() float32 {
	if o.ZoomStep > 1 {
		return o.ZoomStep
	}
	return 1.4
}

// DiagramProps 是显示画面所需的全部：画什么、值从何来、操作员能做什么、应用要听什么。
type DiagramProps struct {
	// Doc 为画面。nil 显示空画布不 panic，加载前也有可构建视图。
	Doc *Doc
	// Palette 为颜色与度量；nil 用 theme。
	Palette *Palette
	// Resolver 在构建时为 tag 作答。Values 为应用推送并先于读取的快照；二者皆非 paint 内绘制。
	Resolver Resolver
	Values   Snapshot
	// View 保存 zoom、pan 与选择。应用持有；nil 则构建间无记忆。
	View *View
	// Options 为操作员可对画面做的。
	Options ViewOptions
	// OnNodeClick 为指针所选节点；OnNodeHover 为进入或离开者，经 over 区分。
	// 键盘选中节点同一调用：节点轮流聚焦，Enter 同按。
	OnNodeClick func(NodeRef)
	OnNodeHover func(NodeRef, bool)
	// OnLinkClick 为指针所选管线，管线是描边非站立，应用可打开线间对象。
	// 该处绘制的设备部件有自己点击；滑移释放是平移结束而非选择。无此项管线仅是图。
	OnLinkClick func(LinkRef)
	// Tooltip 为指针悬停时节点自述；nil 无提示。文案由应用翻译。
	Tooltip func(Node) string
	// Labels 为画面自读的词：状态、标记、工具栏。零值英文，全译应用可省略。
	Labels Labels
	// Change 在画面自行移动后运行，今指 undo/redo：文档属应用，故刷新画布旁面板。无此项仍重绘，仅旁面板可能过期。
	Change func()
}

// Diagram 以原生组件显示画面：应用视图中一次调用，填满布局所给空间。
//
//	flow.Diagram(c, flow.DiagramProps{ // 调用示例
//		Doc: a.transmitter, Resolver: a.tags.Value, View: &a.diagramView, // 数据与视图
//		Options: flow.ViewOptions{EnableZoom: true, EnablePan: true}, // 允许缩放平移
//	})
//
// 返回元素，应用不得持有：仅 Doc、View 与句柄存活于构建之后。
func Diagram(props DiagramProps) ui.Element {
	return newScreen(props).build()
}

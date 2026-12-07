package main

import (
	"reflect"

	"github.com/barryzxy/iotgo-mygo/flow"
	"github.com/barryzxy/iotgo-mygo/theme"
	s "github.com/egoist/mygo/style"
)

// flowDemoGraph 是一张手搭的样例画布：flow.FlowGraph 虽然字段全导出，但
// FlowNode 的 X/Y/W/H 名字太短，generic real() 认不出是几何，只会造出坐标重叠、
// 宽高近零的隐形方块，NodeEditor 卡片因而看着一片空白（"flow 画布没在示例里"）。
// 这里给四个有位移、有端口、有连线的真节点，示例页才看得出 React Flow 式画布。
var flowDemoGraph = newFlowDemoGraph()

// newFlowDemoGraph 摆一条「数据源 → 解析 → 入库 → 展示」的流水线：x 递增、
// y 错开一格，端口 In/Out 让 NodeEditor 画出左右把手，Edges 串起相邻节点。
func newFlowDemoGraph() *flow.FlowGraph {
	return &flow.FlowGraph{
		Nodes: []flow.FlowNode{
			// grp 是半透明的分组背景，盖住 parse+store 两节点，示范 NodeGroup 变体。
			{ID: "grp", Label: "处理阶段", Variant: flow.NodeGroup, X: 20, Y: 116, W: 420, H: 124},
			// 数据源只有一个输出，摆在右边；Success 状态点表已完成。
			{ID: "src", Label: "数据源", X: 32, Y: 24, W: 156, H: 56, Status: theme.StatusSuccess,
				Ports: []flow.Socket{{ID: "out", Kind: flow.PortOutput, Side: flow.SideRight}}},
			// parse 正在跑：左入右出，Info+Busy 让描边取状态色、角点带脉冲环。
			{ID: "parse", Label: "解析", X: 32, Y: 128, W: 156, H: 56, Status: theme.StatusInfo, Busy: true,
				Ports: []flow.Socket{
					{ID: "in", Kind: flow.PortInput, Side: flow.SideLeft},
					{ID: "out", Kind: flow.PortOutput, Side: flow.SideRight},
				}},
			// store 一进两出并带副标题、富字段、强调色底，示范 NodeField 行与 Accent 填充。
			{ID: "store", Label: "入库", Subtitle: "postgres", Accent: s.RGB(13, 148, 136),
				X: 268, Y: 128, W: 156, H: 104,
				Fields: []flow.NodeField{{Label: "rows", Value: "1280"}, {Label: "size", Value: "24 MB"}},
				Ports: []flow.Socket{
					{ID: "in", Kind: flow.PortInput, Side: flow.SideLeft},
					{ID: "outR", Kind: flow.PortOutput, Side: flow.SideRight},
					{ID: "outB", Kind: flow.PortOutput, Side: flow.SideBottom},
				}},
			// view 从顶端接收，示范非左右侧的端口位置。
			{ID: "view", Label: "展示", X: 268, Y: 24, W: 156, H: 56,
				Ports: []flow.Socket{{ID: "in", Kind: flow.PortInput, Side: flow.SideTop}}},
			// note 是无框无端口的批注，示范 NodeAnnotation 变体。
			{ID: "note", Label: "解析失败回落到数据源", Variant: flow.NodeAnnotation, X: 20, Y: 252, W: 260, H: 40},
		},
		Edges: []flow.FlowEdge{
			{From: "src", SourcePort: "out", To: "parse", TargetPort: "in", Label: "raw"},
			{From: "parse", SourcePort: "out", To: "store", TargetPort: "in", Label: "rows"},
			// json 边自带颜色、动画粒子并接 view 顶端端口：示范每边色 + 流动。
			{From: "store", SourcePort: "outR", To: "view", TargetPort: "in", Label: "json", Color: s.RGB(234, 88, 12), Animated: true},
		},
	}
}

// flowSample 在取到 flow 的宿主类型时接管造参：反射对这些结构只能给出退化值。
// 命中返回 (value,true)，否则 (零,false) 交回通用反射路径。
//
// FlowGraph 直接回同一张手搭真图：NodeEditor 编辑会就地改它，返回稳定指针正好让
// 改动跨帧留存，不需要 held 的每卡一份。
func flowSample(t reflect.Type) (reflect.Value, bool) {
	if t.Elem() == reflect.TypeOf(flow.FlowGraph{}) {
		return reflect.ValueOf(flowDemoGraph), true
	}
	return reflect.Value{}, false
}

// mermaidSource 是一段真能被 pele 解析的 flowchart：Mermaid 的 source 是普通
// string，通用 str() 只会给随机词，组件遂报 "No diagram type detected"。
// 与 diagram/mermaid_test.go 的 flow 常量同源，示例页才画得出真图。
const mermaidSource = "flowchart LR\n  accTitle: 下单流程\n  Cart[购物车] --> Pay{已付款?}\n" +
	"  Pay -- 是 --> Ship([发货])\n  Pay -- 否 --> Cart\n  style Ship fill:#0a7,stroke:#064,color:#fff"

// sampleSource 按「组件.参数」精确命中那些反射造不出合法文本的领域串。
// 命中返回 (text,true)，否则 ("",false) 交回通用 str() 规则。
//
// 只认 diagram.Mermaid 的 source：这是唯一被证明「随机词即报错」的字段，
// 不做泛化匹配，免得把别处的 source 也劫持成流程图。
func sampleSource(key, hint string) (string, bool) {
	if key == "diagram.Mermaid" && hint == "source" {
		return mermaidSource, true
	}
	return "", false
}

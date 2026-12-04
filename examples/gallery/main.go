// gallery 是最小原生宿主：go run ./examples/gallery。
// 它只用原生 MyGo 窗口与 theme/navigation/icons/components/date/chart，
// 不访问设备、网络、账户或数据库。用于逐族演示设计系统的组件契约。
package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/chart"
	"github.com/barryzxy/iotgo-mygo/components"
	"github.com/barryzxy/iotgo-mygo/date"
	"github.com/barryzxy/iotgo-mygo/icons/lucide"
	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/theme"
)

// model 只保存模型与跨帧状态，不持有 Context、Element 或 navigation.Result。
type model struct {
	selected int
	items    []navigation.Item
	sequence int
	kind     navigation.Type
	color    string
	accent   ui.Color
	dark     bool

	// 新基础件状态。
	comboValue  string
	comboValues []string
	maskValue   string
	pathValue   string
	pwValue     string
	cb1, cb2    bool
	auto        bool

	// 表单状态。
	form *components.FormState

	// 日期族状态。
	cal        time.Time
	calState   *date.CalendarState
	rangePair  [2]time.Time
	rangeState *date.CalendarState

	// 图表族状态。
	lineState *chart.State
	pieState  *chart.State
}

// newModel 让原生窗口和无窗口测试使用完全相同的示例状态。
func newModel() *model {
	zone := time.Now()
	return &model{
		items:       []navigation.Item{{Label: "概览", NoClose: true}, {Label: "主题", NoClose: true}, {Label: "可关闭页签"}},
		kind:        navigation.Card,
		color:       "蓝色",
		accent:      ui.RGB(22, 119, 255),
		comboValues: []string{"cpu"},
		auto:        true,
		form: components.NewFormState(
			components.Field{Name: "name", Type: components.FieldText, Label: "名称", Required: true, Placeholder: "设备名"},
			components.Field{Name: "temp", Type: components.FieldNumber, Label: "阈值", Min: -40, Max: 125, Step: 1},
			components.Field{Name: "mode", Type: components.FieldSelect, Label: "模式", Options: []components.ComboBoxOption{
				{Value: "auto", Label: "自动"}, {Value: "manual", Label: "手动"},
			}},
			components.Field{Name: "on", Type: components.FieldCheckbox, Label: "启用"},
		),
		cal:        zone,
		calState:   date.NewCalendarState(zone),
		rangePair:  [2]time.Time{zone.AddDate(0, 0, -3), zone},
		rangeState: date.NewCalendarState(zone),
		lineState:  chart.NewState(),
		pieState:   chart.NewState(),
	}
}

// main 只由宿主创建窗口并安装主题，组件包不控制应用生命周期。
func main() {
	mygo.App.WhenReady(func() {
		m := newModel()
		mygo.NewWindow(mygo.WindowOptions{
			Title: "IoTGo MyGo 组件库", Width: 960, Height: 720,
			Content: ui.View(m.view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// view 是根视图：每帧先安装主题（宿主职责），再绘制示例。不在绘制中做外部 I/O。
func (m *model) view(c *ui.Context) {
	c.SetTheme(theme.WithAccent(theme.Base(m.dark), m.accent))
	p := theme.Palette(c)
	t := c.Theme()
	ui.Column(c).Grow(1).MinHeight(0).Padding(t.Space(4)).Gap(t.Space(3)).Children(func() {
		ui.Row(c.Key("title")).Gap(t.Space(2)).AlignItems(ui.Center).Shrink(0).Children(func() {
			ui.Icon(c, lucide.Network()).TextColor(p.Accent)
			ui.Text(c, "IoTGo 原生组件库").Bold().FontSize(t.Rem(1.5))
		})
		ui.Row(c.Key("toolbar")).Gap(t.Space(2)).AlignItems(ui.Center).Shrink(0).Children(func() {
			for i, kind := range []navigation.Type{navigation.Line, navigation.Bar, navigation.Card, navigation.Segment, navigation.Highlight} {
				name := []string{"Line", "Bar", "Card", "Segment", "Highlight"}[i]
				if ui.Button(c, name).Clicked() {
					m.kind = kind
				}
			}
			if ui.Button(c, "明/暗").Clicked() {
				m.dark = !m.dark
			}
		})
		r := navigation.Tabs(c.Key("pages"), &m.selected, m.items, navigation.Options{
			Type: m.kind, Closable: true, Addable: true, KeepScrollbars: true,
			Words:  navigation.Words{Close: "关闭页签", Add: "新增页签", More: "更多页签"},
			Layout: func(e ui.Element) { e.FillWidth() },
		})
		if r.Closed >= 0 {
			m.items = slices.Delete(m.items, r.Closed, r.Closed+1)
			if r.Closed < m.selected {
				m.selected--
			}
			m.selected = min(m.selected, len(m.items)-1)
		}
		if r.Added {
			m.sequence++
			m.items = append(m.items, navigation.Item{Label: fmt.Sprintf("新页签 %d", m.sequence)})
			m.selected = len(m.items) - 1
		}
		// 可滚动的组件秀场。
		ui.Scroll(c.Key("showcase")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Gap(t.Space(4)).Children(func() {
				m.showcase(c, p)
			})
		})
	})
}

// showcase 逐族演示：状态徽标、新基础件、表单、日期、图表。
func (m *model) showcase(c *ui.Context, p theme.Colors) {
	// 状态语义色（颜色全部来自 theme.Palette）。
	m.section(c, "状态与图标", func() {
		ui.Row(c).Gap(theme.Space(c, 2)).AlignItems(ui.Center).Children(func() {
			m.statusPill(c, p, "运行", theme.StatusSuccess, lucide.Activity())
			m.statusPill(c, p, "注意", theme.StatusWarning, lucide.TriangleAlert())
			m.statusPill(c, p, "错误", theme.StatusDanger, lucide.CircleAlert())
			components.Kbd(c, components.KbdOptions{Keys: []string{"Ctrl", "K"}})
			components.Kbd(c, components.KbdOptions{Keys: []string{"⌘", "⇧", "S"}, Light: true})
		})
	})

	// 指标卡。
	m.section(c, "Statistic 指标卡", func() {
		ui.Row(c).Gap(theme.Space(c, 3)).Children(func() {
			components.Statistic(c, components.StatisticOptions{
				Label: "在线设备", Value: "1,284", Delta: "3.2%",
				Trend: components.TrendUp, DeltaStatus: theme.StatusSuccess,
				Content: func() { _, _ = chart.Sparkline(c, sparkData, chart.Options{Height: 40, Width: 160, Indicator: true}) },
			})
			components.Statistic(c, components.StatisticOptions{
				Label: "告警数", Value: "7", Delta: "2",
				Trend: components.TrendDown, DeltaStatus: theme.StatusDanger,
			})
		})
	})

	// 输入件。
	m.section(c, "输入件", func() {
		ui.Row(c).Gap(theme.Space(c, 3)).Children(func() {
			ui.Column(c).Gap(theme.Space(c, 2)).Children(func() {
				components.ComboBox(c, components.ComboBoxProps{
					Value: &m.comboValue, Placeholder: "选择协议",
					Options: []components.ComboBoxOption{
						{Value: "modbus", Label: "Modbus TCP"}, {Value: "mqtt", Label: "MQTT"},
						{Value: "opcua", Label: "OPC-UA"}, {Value: "bacnet", Label: "BACnet"},
					},
				})
				components.ComboBox(c, components.ComboBoxProps{
					Values: &m.comboValues, Multiple: true, Placeholder: "多选标签",
					Options: []components.ComboBoxOption{
						{Value: "cpu", Label: "CPU"}, {Value: "mem", Label: "内存"},
						{Value: "disk", Label: "磁盘"}, {Value: "net", Label: "网络"},
					},
				})
				components.MaskInput(c, &m.maskValue, components.MaskInputOptions{
					Mask: "9999-99-99", Label: "登记日期",
				})
				components.InputPassword(c, &m.pwValue, components.InputPasswordProps{Placeholder: "访问口令"})
				components.PathField(c, &m.pathValue, components.PathFieldProps{Label: "固件路径", Placeholder: "选择文件…"})
			})
			ui.Column(c).Gap(theme.Space(c, 2)).Children(func() {
				components.CheckboxCard(c, components.CheckboxCardProps{
					Checked: &m.cb1, Title: "启用采集", Description: "按周期拉取寄存器", Icon: lucide.Activity(),
				})
				components.CheckboxCard(c, components.CheckboxCardProps{
					Checked: &m.cb2, Title: "边缘告警", Description: "本地阈值判断", Icon: lucide.TriangleAlert(), Radio: m.auto,
				})
			})
		})
	})

	// 表单。
	m.section(c, "Form 表单", func() {
		components.FormView(c, m.form, components.FormViewProps{
			Label: "设备配置", Columns: 2, ShowSubmit: true, SubmitLabel: "保存",
		})
	})

	// 日期族。
	m.section(c, "Date 日期族", func() {
		ui.Row(c).Gap(theme.Space(c, 4)).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(theme.Space(c, 2)).Children(func() {
				date.Calendar(c.Key("cal"), date.Options{ShowOutside: true}, &m.cal, m.calState)
				ui.Row(c).Gap(theme.Space(c, 2)).Children(func() {
					date.DateField(c, &m.cal, date.FieldOptions{Label: "日期"})
					date.TimeField(c, &m.cal, date.FieldOptions{Label: "时间"})
				})
				date.DatePicker(c.Key("dp"), &m.cal, m.calState, date.PickerOptions{Label: "选日期", Placeholder: "选择日期"})
			})
			ui.Column(c).Gap(theme.Space(c, 2)).Children(func() {
				date.DateRangePicker(c.Key("drp"), &m.rangePair, m.rangeState, date.PickerOptions{Label: "选区间", Placeholder: "选择区间"})
				date.RangeCalendar(c.Key("rcal"), date.Options{}, &m.rangePair[0], &m.rangePair[1], m.rangeState)
			})
		})
	})

	// 图表族。
	m.section(c, "Chart 图表族", func() {
		ui.Row(c).Gap(theme.Space(c, 4)).AlignItems(ui.Start).Children(func() {
			ui.Column(c).Gap(theme.Space(c, 3)).Children(func() {
				m.block(c, "折线 + 面积", func() {
					_, _ = chart.Line(c, lineSeries, chart.Options{Height: 180, State: m.lineState, Indicator: true, ShowGrid: true, YNice: 4, AriaLabel: "设备吞吐折线图"})
				})
				m.block(c, "柱状", func() {
					_, _ = chart.Bar(c, barData, chart.Options{Height: 180, State: m.pieState, ShowGrid: true, YNice: 4, AriaLabel: "各区告警柱状图"})
				})
			})
			ui.Column(c).Gap(theme.Space(c, 3)).Children(func() {
				m.block(c, "环形 + 图例", func() {
					_, _ = chart.Ring(c, pieData, chart.Options{Height: 160, State: m.pieState, AriaLabel: "协议占比环形图"})
					chart.Legend(c, chart.LegendFor(c, legendSeries), m.lineState)
				})
				m.block(c, "仪表", func() { _, _ = chart.Gauge(c, 68, 0, 100, chart.Options{Height: 140, AriaLabel: "负载仪表 68%"}) })
			})
		})
		ui.Row(c).Gap(theme.Space(c, 4)).Children(func() {
			m.block(c, "雷达", func() {
				_, _ = chart.Radar(c, radarLabels, radarSeries, chart.Options{Height: 200, AriaLabel: "多维能力雷达图"})
			})
			m.block(c, "漏斗", func() { _, _ = chart.Funnel(c, funnelData, chart.Options{Height: 200, AriaLabel: "转化漏斗图"}) })
			m.block(c, "实时线", func() {
				_, _ = chart.LiveLine(c, chart.Options{Height: 80, Width: 260, State: m.lineState, AriaLabel: "实时采样线"})
			})
		})
	})
}

// section 画一个小节标题 + 内容。
func (m *model) section(c *ui.Context, title string, build func()) {
	t := c.Theme()
	pal := theme.Palette(c)
	ui.Column(c).Gap(theme.Space(c, 2)).Children(func() {
		ui.Text(c, title).Bold().FontSize(t.Rem(1.05)).TextColor(pal.MutedForeground)
		build()
		ui.Divider(c)
	})
}

// block 给图表套一个卡片底。
func (m *model) block(c *ui.Context, title string, build func()) {
	p := theme.Palette(c)
	ui.Column(c).Gap(theme.Space(c, 1)).Padding(theme.Space(c, 2)).
		Radius(theme.Radius(c, theme.RadiusMd)).Background(p.Card).Children(func() {
		ui.Text(c, title).FontSize(theme.FontSize(c, 0.8)).TextColor(p.MutedForeground)
		build()
	})
}

// statusPill 用状态语义色画一枚徽标：图标 + 文字，颜色全部来自 theme.Palette。
func (m *model) statusPill(c *ui.Context, p theme.Colors, text string, s theme.Status, icon *ui.SVG) {
	bg, fg := p.StatusColors(s)
	ui.Row(c).Gap(theme.Space(c, 1)).AlignItems(ui.Center).Padding(0, theme.Space(c, 2)).
		Radius(theme.Radius(c, theme.RadiusFull)).Background(bg).TextColor(fg).Children(func() {
		ui.Icon(c, icon)
		ui.Text(c, text)
	})
}

// --- 示例数据 ---

var sparkData = []float64{12, 18, 14, 22, 19, 27, 24, 31, 28, 36, 33, 42}

var lineSeries = []chart.Series{
	{Label: "吞吐", Ys: []float64{20, 32, 28, 45, 39, 55, 61}, Color: nil},
	{Label: "基线", Ys: []float64{18, 20, 22, 24, 26, 28, 30}, Kind: chart.KindArea},
}

var barData = []chart.Datum{
	{Label: "A区", Value: 12}, {Label: "B区", Value: 28}, {Label: "C区", Value: 19},
	{Label: "D区", Value: 34}, {Label: "E区", Value: 22},
}

var pieData = []chart.Datum{
	{Label: "Modbus", Value: 45}, {Label: "MQTT", Value: 30},
	{Label: "OPC-UA", Value: 15}, {Label: "其他", Value: 10},
}

var legendSeries = []chart.Series{
	{Label: "吞吐"}, {Label: "基线"},
}

var radarLabels = []string{"稳定性", "时延", "吞吐", "安全", "易用", "成本"}
var radarSeries = []chart.Series{
	{Label: "网关A", Ys: []float64{80, 60, 90, 70, 65, 50}},
	{Label: "网关B", Ys: []float64{60, 85, 55, 90, 75, 80}},
}

var funnelData = []chart.Datum{
	{Label: "接入", Value: 1000}, {Label: "在线", Value: 720},
	{Label: "上报", Value: 480}, {Label: "告警", Value: 120},
}

// Command genshots 是文档截图流水线：把代表性组件离屏渲染成 PNG，供
// docs/api 各页与 README 引用。
//
//	go run ./tools/genshots -out docs/shots
//
// 为什么用手写展示闭包而不是像 demo 那样反射全库：demo 要在交互里靠造参与
// 报错回-learning 逐件试渲染，产物是给「人」翻的活页面；文档截图要的是一组
// 稳定、可复现、每帧一致的样张，明确画出哪几个件即可，多而糊不如少而清。
//
// 渲染走 ui.Tester 的离屏软渲染（NewTester→Frame→Image），不占真实窗口，
// CI 无显示也能出图，每个件各出一张浅色与深色，顺带证明主题轴生效。
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/barryzxy/iotgo-mygo/chart"
	"github.com/barryzxy/iotgo-mygo/content"
	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/datetime"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/finance"
	"github.com/barryzxy/iotgo-mygo/health"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/project"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shot 是一张样张：文件名与把组件画进当前父节点的闭包。
type shot struct {
	name string
	draw func()
}

// shots 列出进文档的代表件。闭包只调本仓已验证存在的构造（与 demo 同源），
// 不脑补参数；需要状态绑定的（Pager）用一个捕获的局部变量喂进去。
func shots() []shot {
	return []shot{
		{"badge", func() {
			display.Badge("运行", display.BadgeOptions{Variant: display.BadgeSuccess})
			display.Badge("暂停", display.BadgeOptions{Variant: display.BadgeWarning})
			display.Badge("故障", display.BadgeOptions{Variant: display.BadgeDanger})
		}},
		{"tag", func() {
			display.Tag("modbus", display.TagOptions{})
			display.Tag("mqtt", display.TagOptions{})
		}},
		{"heading", func() {
			typography.Title("设备总览")
			typography.Caption("Caption 说明这一行的用途").Style(style.TextColor(style.Palette.TextMuted))
		}},
		{"pageheader", func() {
			layout.PageHeader("组件示例", layout.PageHeaderOptions{Subtitle: "一行标题加副标题"})
		}},
		{"pager", func() {
			page := 2
			navigation.Pager("分页", &page, 8, navigation.PagerOptions{})
		}},
		// 以下六件是反射造参满足不了领域不变量的高约束组件（demo 里只能显示
		// 占位卡），手写合法 fixture 补进样张，纳入 TestShotsRender 的视觉回归网。
		{"depth", func() {
			finance.Depth(
				[]finance.BookLevel{{Price: 100, Amount: 12}, {Price: 98, Amount: 20}},
				[]finance.BookLevel{{Price: 102, Amount: 15}, {Price: 105, Amount: 9}},
				"USDT", finance.DepthOptions{})
		}},
		{"allocation", func() {
			finance.Allocation("资产配置", []finance.AllocationPart{
				{Name: "股票", Share: 0.5}, {Name: "债券", Share: 0.3}, {Name: "现金", Share: 0.2},
			})
		}},
		{"zoomchart", func() {
			from, to := 1, 4
			chart.ZoomChart("周成交", []string{"一", "二", "三", "四", "五"},
				[]chart.Series{{Name: "量", Values: []float64{3, 5, 4, 7, 6}}}, &from, &to, chart.ZoomChartOptions{})
		}},
		{"weekdaybars", func() {
			at := 2
			chart.WeekdayBars("每日活跃", []chart.Series{
				{Name: "本周", Values: []float64{4, 6, 5, 8, 7, 3, 2}},
				{Name: "上周", Values: []float64{3, 5, 6, 7, 5, 4, 3}},
			}, &at, chart.WeekdayBarsOptions{})
		}},
		{"anomaly", func() {
			dashboard.Anomaly([]dashboard.Point{
				{Label: "00:00", Value: 10}, {Label: "01:00", Value: 12},
				{Label: "02:00", Value: 48}, {Label: "03:00", Value: 11},
			}, []int{2}, dashboard.AnomalyOptions{})
		}},
		{"apirow", func() {
			content.APIRow("GET", "/v1/devices", "列出全部设备", content.APIRowOptions{})
			content.APIRow("POST", "/v1/devices", "新建设备", content.APIRowOptions{Deprecated: true})
		}},
		{"cycle", func() {
			health.Cycle(8, 28, health.CycleOptions{})
		}},
		{"difftable", func() {
			data.DiffTable("点表变更", []data.Column{{Title: "字段"}, {Title: "值"}},
				[]data.DiffRow{
					{Change: data.ChangeSame, Cells: []string{"波特率", "9600"}},
					{Change: data.ChangeEdited, Cells: []string{"校验", "偶"}, Before: []string{"校验", "无"}},
					{Change: data.ChangeAdded, Cells: []string{"超时", "3s"}},
				}, data.DiffTableOptions{})
		}},
		{"timerangeslider", func() {
			from, to := 9*time.Hour, 17*time.Hour
			datetime.TimeRangeSlider("推送时段", &from, &to, datetime.TimeRangeSliderOptions{})
		}},
		{"timeline", func() {
			tasks := []project.TimelineTask{
				{Title: "设计", Start: 0, End: 0.35}, {Title: "开发", Start: 0.3, End: 0.8},
				{Title: "验收", Start: 0.75, End: 1},
			}
			project.Timeline(&tasks, project.TimelineOptions{Ticks: []string{"一", "二", "三", "四"}})
		}},
		{"stickynote", func() {
			content.StickyNote("记得复核寄存器映射", content.StickyNoteOptions{Tint: 0, Tilt: -3})
		}},
		{"devices", func() {
			dashboard.Devices([]dashboard.DeviceShare{
				{Kind: "桌面", Share: 0.55}, {Kind: "移动", Share: 0.30}, {Kind: "平板", Share: 0.15},
			}, dashboard.DevicesOptions{})
		}},
		{"creditscore", func() {
			finance.CreditScore(720, finance.CreditScoreOptions{})
		}},
	}
}

// frame 给一张样张套上主题与容器：先 Base 定明暗，再 Apply 派生 token，
// 与 demo 的安装点同一套调用，保证样张和活页面一致。
func frame(dark bool, s shot) func() {
	return func() {
		c := ui.Current()
		c.SetTheme(theme.Base(dark))
		theme.Apply(theme.Options{})
		t := c.Theme()
		// TODO(mygo 1.0): .Gap(t.Space(3)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Gap(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Padding(t.Space(4)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(style.Gap(t.Space(3)), style.Padding(t.Space(4)), style.Background(style.Palette.Background)).
			Children(func() { s.draw() })
	}
}

// render 离屏取最终画面：先跑一帧把入场动画登记上，再推进一秒把
// kit.Arrive 一类 200ms 的淡入跑完，否则 Badge/Tag 停在透明起点、拍出来是空白。
// 视图是 1.0 的 func()（跑一次），尺寸是 float32 的窗口逻辑单位。
func render(view func(), w, h float32) image.Image {
	tt := ui.NewTester(view, w, h)
	tt.Frame()
	tt.Advance(1500 * time.Millisecond)
	tt.Frame()
	return tt.Image()
}

func main() {
	out := flag.String("out", "docs/shots", "PNG 输出目录")
	flag.Parse()
	if err := os.MkdirAll(*out, 0o755); err != nil {
		log.Fatal(err)
	}
	n := 0
	for _, s := range shots() {
		for _, dark := range []bool{false, true} {
			name := s.name
			if dark {
				name += "-dark"
			}
			if err := save(filepath.Join(*out, name+".png"), render(frame(dark, s), 480, 180)); err != nil {
				log.Fatalf("genshots: %s: %v", name, err)
			}
			n++
		}
	}
	fmt.Printf("shots: %d png -> %s\n", n, *out)
}

// save 把画面编成 PNG 落盘，先建父目录。
func save(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

package block

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/chart"
	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/kit"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ServiceLatency 是一个服务的一段延迟画像：p50/p95 两个数、最近一串采样。
// Spark 可以短，画出来就短；Region 留空则该列显空。
type ServiceLatency struct {
	Name   string
	Region string
	P50    float64
	P95    float64
	Spark  []float64
}

// LatencyTableOptions 是文案与判慢的那条线。
type LatencyTableOptions struct {
	Title string
	// Slow 是 p95 的告警线：越过它的行才挂 Degraded 那枚徽章。零则不判。
	Slow float64
	// Columns 依次是服务、区域、趋势、p50、p95、状态那六列的标题。
	Columns [6]string
	// Degraded 是告警徽章上的那句。
	Degraded string
	// OnTime 是未越线那一行的平实读数。
	OnTime string
	// Unit 跟在毫秒数后面。
	Unit string
}

// LatencyTable 是一张服务延迟表：每行内嵌一条 sparkline、两个分位数、
// 越过告警线的挂一枚徽章。点一行就把那个服务的名字写回宿主的 selected。
// 新画法只有「表格单元里放件」这一处，其余都是现成件。
func LatencyTable(rows []ServiceLatency, selected *string, o LatencyTableOptions) ui.Element {
	c := ui.Current()
	if selected == nil {
		panic("block: LatencyTable needs a selection")
	}
	def(&o.Title, "Service latency")
	for i, name := range [...]string{"Service", "Region", "Trend", "p50", "p95", "State"} {
		def(&o.Columns[i], name)
	}
	def(&o.Degraded, "Degraded")
	def(&o.OnTime, "On time")
	def(&o.Unit, " ms")
	t := ui.Untrack(c.Theme)
	seen := map[string]bool{}
	for i, r := range rows {
		if r.Name == "" || seen[r.Name] {
			panic(fmt.Sprintf("block: LatencyTable row %d needs a name no other row has", i))
		}
		seen[r.Name] = true
	}
	// 选中行从宿主那个名字推回来：块不自己存下标，重装也不会张冠李戴。
	chosen := -1
	for i, r := range rows {
		if r.Name == *selected {
			chosen = i
		}
	}
	cols := []data.Column{
		{Title: o.Columns[0], Width: t.Space(24)},
		{Title: o.Columns[1], Width: t.Space(12)},
		{Title: o.Columns[2], Width: t.Space(20)},
		{Title: o.Columns[3], Width: t.Space(10), End: true},
		{Title: o.Columns[4], Width: t.Space(10), End: true},
		{Title: o.Columns[5], Width: t.Space(16), Sortable: noSort()},
	}
	return data.Table(o.Title, cols, len(rows), nil, func(row, col int) {
		r := rows[row]
		slow := o.Slow > 0 && r.P95 > o.Slow
		switch col {
		case 0:
			ui.Text(r.Name).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.85)), s.SingleLine(true))
		case 1:
			kit.Muted(r.Region).Style(s.FontSize(t.Rem(0.8)), s.SingleLine(true))
		case 2:
			chart.Sparkline(r.Name, r.Spark, chart.SparklineOptions{
				Width: t.Space(18), Height: t.Space(4), Format: "%.1f",
			})
		case 3:
			kit.Numeric(fmt.Sprintf("%.0f%s", r.P50, o.Unit))
		case 4:
			// 越线那一格的数字转 Danger：徽章已经说了事，数字只说大小。
			num := kit.Numeric(fmt.Sprintf("%.0f%s", r.P95, o.Unit))
			if slow {
				num.Style(s.TextColor(s.Palette.Danger))
			}
		case 5:
			if slow {
				display.Badge(o.Degraded, display.BadgeOptions{Variant: display.BadgeWarning, Icon: "triangle-alert"})
				return
			}
			kit.Muted(o.OnTime).Style(s.FontSize(t.Rem(0.75)))
		}
	}, data.TableOptions{
		Chosen: &chosen,
		Picked: func(i int) { *selected = rows[i].Name },
	})
}

// noSort 递一枚「这列不可点」的旗子：徽章那列没有可比的大小。
func noSort() *bool {
	off := false
	return &off
}

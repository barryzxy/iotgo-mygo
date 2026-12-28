package screen

import (
	"fmt"

	"github.com/barryzxy/iotgo-mygo/dashboard"
	"github.com/barryzxy/iotgo-mygo/data"
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/barryzxy/iotgo-mygo/layout"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// WallPanel 是大屏上的一格：标题、占几列、以及画它的那只手。Draw 画进当前父节点，
// 里面塞 block.* 还是 dashboard.* 的成品都随宿主——页只负责给它一块定高的地方。
type WallPanel struct {
	Title string
	// Cols 是这一格占几列，0 按一格算；超过整排列数就夹到整排。
	Cols int
	Draw func()
}

// MonitorWallOptions 是文案与网格形状。Columns 是一排几列，Cell 是一格的定高
// （主题空间单位），Body 是那一屏的高度（0 沿用 data.VirtualList 那一档默认）。
type MonitorWallOptions struct {
	Title string
	// Brand 是顶栏左边的品牌位。
	Brand string
	// Live 是顶栏那颗实时计数：宿主自己往里写，页每帧现问，nil 就不画。
	Live *int
	// Alive 与 Note 是那颗计数的名字与下面那句注。
	Alive string
	Note  string
	// Empty 是一格都没有时的文案。
	Empty   string
	Columns int
	Cell    float32
	Body    float32
	Panels  []WallPanel
}

// MonitorWall 是一面 SCADA 风大屏：顶栏留品牌与实时计数，下面按行分格，
// 只建视口里那几行。列宽与格子内容都由宿主喂，页自己不造数据。
func MonitorWall(o MonitorWallOptions) ui.Element {
	c := ui.Current()
	def(&o.Title, "Monitor wall")
	def(&o.Brand, "Operations")
	def(&o.Alive, "Requests per minute")
	def(&o.Empty, "No panels on this wall")
	for i, p := range o.Panels {
		if p.Title == "" || p.Draw == nil {
			panic(fmt.Sprintf("screen: MonitorWall panel %d needs a title and a drawer", i))
		}
	}
	o.Columns = pos(o.Columns, 3)
	if o.Cell <= 0 {
		o.Cell = 34
	}
	t := ui.Untrack(c.Theme)
	rows := bands(o.Panels, o.Columns)
	root := ui.Column().Style(s.Width(s.Fill), s.Gap(t.Space(2))).Role(ui.RoleGroup).Label(o.Title)
	root.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(t.Space(2)), s.Align(s.Center)).Children(func() {
			ui.Text(o.Brand).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(1.1)), s.SingleLine(true))
			ui.Box().Style(s.Grow(1), s.MinWidth(0))
			if o.Live != nil {
				liveCount(o)
			}
		})
		if len(rows) == 0 {
			kit.Muted(o.Empty).Style(s.FontSize(t.Rem(0.85)))
			return
		}
		// 定高虚拟化：一整排是一个虚拟行，视口外那几排根本不建元素，几十上百格也扛得住。
		// 这里不再套 layout.ScrollArea——外层再滚一遍，列表自己那份持位就作废了：
		// data.VirtualList 用 Key + KeepOffset 记住滚到哪，宿主推 rev 重装也不回头。
		data.VirtualList(o.Title, len(rows), nil, func(i int, _ ui.ListRow) {
			wallRow(rows[i], o)
		}, data.VirtualListOptions{Height: o.Body}).Style(s.Width(s.Fill))
	})
	return root
}

// liveCount 画顶栏那颗会跳的计数。镜像宿主指针而不是抄一份：宿主写了新数，
// 下一帧这里就跟到，页里不留第二个真相。
func liveCount(o MonitorWallOptions) {
	n := kit.MirrorPtr(o.Live)
	// DynamicOn 只追这支读数：Realtime 自己还要读量尺与光标，一并追上去就重做个不停。
	ui.DynamicOn(n.Get, func(v int) {
		dashboard.Realtime(v, dashboard.RealtimeOptions{Label: o.Alive, Note: o.Note})
	})
}

// bands 把格子按列数折成一排一排：一格跨几列就占几列，放不下的挪到下一排。
// 只跨得下整排的格子才排得进来——Cols 大于列数在这里夹成整排，不另开例外。
func bands(panels []WallPanel, columns int) [][]WallPanel {
	rows := [][]WallPanel{}
	var row []WallPanel
	used := 0
	for _, p := range panels {
		span := pos(p.Cols, 1)
		if span > columns {
			span = columns
		}
		if used+span > columns && used > 0 {
			rows = append(rows, row)
			row, used = nil, 0
		}
		row = append(row, p)
		used += span
	}
	if len(row) > 0 {
		rows = append(rows, row)
	}
	return rows
}

// wallRow 画一排：格宽按各自跨的列数分，整排定高，滚动时一排就是一个虚拟行。
func wallRow(row []WallPanel, o MonitorWallOptions) {
	t := ui.Untrack(ui.Current().Theme)
	weights := make([]float32, len(row))
	items := make([]func(), len(row))
	for i, p := range row {
		span := pos(p.Cols, 1)
		if span > o.Columns {
			span = o.Columns
		}
		weights[i], items[i] = float32(span), func() { wallPanel(p) }
	}
	layout.Ratio(weights, items).Style(s.Width(s.Fill), s.Height(t.Space(o.Cell)))
}

// wallPanel 画一格：卡面与抬升都是 layout.Card 现成的，页只补标题与那块能让内容
// 撑满的地方。内容画进 Grow(1) 那个盒子，所以宿主递进来的成品件不必自己算高度。
func wallPanel(p WallPanel) {
	t := ui.Untrack(ui.Current().Theme)
	layout.Card(func() {
		ui.Text(p.Title).Style(s.FontWeight(s.Bold), s.FontSize(t.Rem(0.8)), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Box().Style(s.Grow(1), s.MinHeight(0), s.Width(s.Fill)).Children(p.Draw)
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0)).Role(ui.RoleGroup).Label(p.Title)
}

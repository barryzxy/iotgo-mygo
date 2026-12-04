package components

// data_test.go 只验外壳自己承诺的那几件事：没有行时屏幕上说什么、宿主设过的
// 行高有没有被盖掉、行回调送进来的条目是不是这一行的、以及包了这层 Column
// 之后表头还点不点得动。行高是多少、空态长什么样一概不断言。

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
)

func tableColumns() []ui.TableColumn {
	return []ui.TableColumn{
		{Title: "设备名称", ID: "name", Sortable: true},
		{Title: "地址", ID: "addr", Width: 90, Sortable: true},
	}
}

// drawNameCell 是宿主最常写的那种 cell：第一列画名字。
func drawNameCell(c *ui.Context) func(row, col int, item sortRow) {
	return func(row, col int, item sortRow) {
		if col == 0 {
			ui.Text(c, item.name)
		}
	}
}

func TestTablePassesItemOfItsRow(t *testing.T) {
	// 行号换成条目是外壳做的，送错了行就是列串行——两列数据互换最难在眼里发现。
	seen := map[int]string{}
	rows := []sortRow{{id: "1", name: "闸机一"}, {id: "2", name: "闸机二"}}
	tt := newTester(t, column(func(c *ui.Context) {
		Table(c, &ui.ListState{}, tableColumns(), rows, func(row, col int, item sortRow) {
			seen[row] = item.name
			if col == 0 {
				ui.Text(c, item.name)
			}
		}, TableProps{})
	}))
	if seen[0] != "闸机一" || seen[1] != "闸机二" {
		t.Fatalf("行回调拿到的条目不对: %v", seen)
	}
	if !tt.HasText("闸机二") {
		t.Fatal("第二行没画出来")
	}
}

func TestTableKeepsHeaderWhenEmpty(t *testing.T) {
	// 空态填在表头下面：列宽、排序箭头、可拖的边都得还在原地，
	// 否则数据一到，用户看到的表格换了样子。
	tt := newTester(t, column(func(c *ui.Context) {
		Table(c, &ui.ListState{}, tableColumns(), []sortRow{}, drawNameCell(c),
			TableProps{Empty: EmptyProps{Title: "还没有设备"}})
	}))
	if !tt.HasText("设备名称") {
		t.Fatal("空态把表头一起顶掉了")
	}
	if !tt.HasText("还没有设备") {
		t.Fatal("没有行时屏幕上没说为什么是空的")
	}
}

func TestTableLoadingDoesNotClaimNoData(t *testing.T) {
	// 数据在路上时说「暂无数据」是谎话，用户会以为自己筛错了。
	tt := newTester(t, column(func(c *ui.Context) {
		Table(c, &ui.ListState{}, tableColumns(), []sortRow{}, drawNameCell(c),
			TableProps{Loading: true, Empty: EmptyProps{Title: "还没有设备"}})
	}))
	if tt.HasText("还没有设备") {
		t.Fatal("加载中还是画了空态")
	}
}

func TestTableRowHeightYieldsToHost(t *testing.T) {
	// Dense 只补没设过的行高：宿主按内容算过（缩进、两行标题）不能被每帧盖掉。
	dense, kept := &ui.ListState{}, &ui.ListState{RowHeight: 40}
	plain := &ui.ListState{}
	rows := []sortRow{{id: "1", name: "闸机一"}}
	newTester(t, column(func(c *ui.Context) {
		Table(c, dense, tableColumns(), rows, drawNameCell(c), TableProps{Dense: true})
		Table(c, kept, tableColumns(), rows, drawNameCell(c), TableProps{Dense: true})
		Table(c, plain, tableColumns(), rows, drawNameCell(c), TableProps{})
	}))
	if dense.RowHeight <= 0 {
		t.Fatal("Dense 没给出行高")
	}
	if kept.RowHeight != 40 {
		t.Fatalf("盖掉了宿主算好的行高: %v", kept.RowHeight)
	}
	if plain.RowHeight != 0 {
		t.Fatalf("没开 Dense 也改了行高: %v", plain.RowHeight)
	}
}

func TestTableRowClickChoosesIt(t *testing.T) {
	// 外壳在表格外面包了一层 Column，不能把点击吃掉或让行高塌掉。
	selected := -1
	s := &ui.ListState{Selected: &selected}
	rows := []sortRow{{id: "1", name: "闸机一"}, {id: "2", name: "闸机二"}}
	tt := newTester(t, column(func(c *ui.Context) {
		Table(c, s, tableColumns(), rows, drawNameCell(c), TableProps{})
	}))
	click(t, tt, "闸机二")
	if selected != 1 {
		t.Fatalf("点第二行没选中它，Selected = %d", selected)
	}
}

func TestTableHeaderClickDrivesSort(t *testing.T) {
	// 表头点得动才有排序可跟：外壳不许挡住表头的命中区。
	sort := ui.SortOrder{}
	s := &ui.ListState{Sort: &sort}
	rows := []sortRow{{id: "1", name: "闸机一"}}
	tt := newTester(t, column(func(c *ui.Context) {
		Table(c, s, tableColumns(), rows, drawNameCell(c), TableProps{})
	}))
	click(t, tt, "设备名称")
	if sort.Column != "name" || sort.Descending {
		t.Fatalf("点表头没按这列升序排: %+v", sort)
	}
	click(t, tt, "设备名称")
	if !sort.Descending {
		t.Fatalf("再点一次该反过来: %+v", sort)
	}
	if !slices.Equal(EffectiveSort(s), []ui.SortOrder{{Column: "name", Descending: true}}) {
		t.Fatal("SortWatcher 读不到表头点出来的排序")
	}
}

func TestListShowsItemsOrEmptyState(t *testing.T) {
	rows := []sortRow{{id: "1", name: "闸机一"}}
	cases := map[string]struct {
		items  []sortRow
		p      ListProps
		want   string
		absent string
	}{
		"有行":  {items: rows, want: "闸机一"},
		"空态":  {p: ListProps{Empty: EmptyProps{Title: "还没有设备"}}, want: "还没有设备", absent: "闸机一"},
		"加载中": {p: ListProps{Loading: true, Empty: EmptyProps{Title: "还没有设备"}}, absent: "还没有设备"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var s ui.ListState
			tt := newTester(t, column(func(c *ui.Context) {
				List(c, &s, tc.items, func(index int, item sortRow) {
					ui.Text(c, item.name)
				}, tc.p)
			}))
			if tc.want != "" && !tt.HasText(tc.want) {
				t.Fatalf("没画出 %q，这一帧显示的是 %v", tc.want, tt.Texts())
			}
			if tc.absent != "" && tt.HasText(tc.absent) {
				t.Fatalf("不该出现 %q", tc.absent)
			}
		})
	}
}

func TestTreeDrawsRootsAndRows(t *testing.T) {
	// 一行由 TreeRow 摆：名字与右侧次要文字都要在，只有图标不够认。
	var st ui.OutlineState[string]
	kids := map[string][]string{"网关": {"通道一"}}
	st.Open.Add("网关")
	tt := newTester(t, column(func(c *ui.Context) {
		Tree(c, &st, []string{"网关"}, func(k string) []string { return kids[k] },
			func(k string) {
				TreeRow(c, k, TreeRowProps{Trailing: "在线"})
			}, TreeProps{})
	}))
	if !tt.HasText("网关") {
		t.Fatalf("根节点没画出来: %v", tt.Texts())
	}
	if !tt.HasText("通道一") {
		t.Fatal("展开的节点没画出子项")
	}
	if !tt.HasText("在线") {
		t.Fatal("右侧次要文字没画出来")
	}
}

func TestTreeEmptyState(t *testing.T) {
	var st ui.OutlineState[string]
	tt := newTester(t, column(func(c *ui.Context) {
		Tree(c, &st, []string{}, func(string) []string { return nil }, func(string) {},
			TreeProps{Empty: EmptyProps{Title: "还没有扫描到设备"}})
	}))
	if !tt.HasText("还没有扫描到设备") {
		t.Fatalf("一棵空树没告诉用户为什么空: %v", tt.Texts())
	}
}

package components

// selection.go 是「多行选中」在宿主侧的那一半。
//
// ui.Selection 负责记住哪些行被选了（鼠标、Cmd/Shift、Cmd+A 都由
// ListState.Selection 接住），但它存的是一堆没有顺序的键。而宿主拿到
// 选中项要做的事——导出、删除、批量下发 Modbus 写指令——都必须按表里
// 看到的行序来，删完行还得把已经不存在的键请出去。这几件事都在这里，
// 全是纯函数，不碰 UI。

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// SelectedKeys 按 rows 的顺序取出被选中的键，每个键只出现一次。
//
// Selection.All() 的顺序是 map 的遍历序，同一份选择两次导出可能得到
// 两个先后不同的文件；这里以行序为准。rows 里同一个键出现两次时（分组表
// 把组头也占了一行、或两份数据共用一个设备 ID）只取第一次，因为这里是
// 「键的集合」，调用方常拿 len 去显示「已选 N 项」。
func SelectedKeys[K comparable](sel *ui.Selection[K], rows []K) []K {
	if sel == nil || sel.Len() == 0 {
		return nil
	}
	out := make([]K, 0, sel.Len())
	var seen map[K]struct{}
	for _, k := range rows {
		if !sel.Has(k) {
			continue
		}
		if _, dup := seen[k]; dup {
			continue
		}
		if seen == nil {
			seen = make(map[K]struct{}, sel.Len())
		}
		seen[k] = struct{}{}
		out = append(out, k)
	}
	return out
}

// SelectedItems 按行序取出被选中的条目，key 给出每行的键。
//
// 键由宿主提供（设备序列号、寄存器地址、文件路径），所以被删掉的行
// 只要不在 rows 里就不会出现在结果里——不需要先手工清理一次选择。
// 与 SelectedKeys 相反，这里不去重：同一个键渲染了两行时两行都被选中，
// 而调用方要的是条目本身。
func SelectedItems[K comparable, T any](sel *ui.Selection[K], rows []T, key func(T) K) []T {
	if sel == nil || key == nil || sel.Len() == 0 {
		return nil
	}
	out := make([]T, 0, sel.Len())
	for _, it := range rows {
		if sel.Has(key(it)) {
			out = append(out, it)
		}
	}
	return out
}

// PruneSelection 把不在 live 里的键请出去，返回清理掉的个数。
//
// MyGo 明说「已消失条目的键会一直留在选择里」：删了十台设备后按下
// 「批量重启」，那十个早没了的键还在，条数与实际不符。删完行就调它。
// 在 All() 的遍历序里删自已是安全的——Selection 内部就是一张 map。
func PruneSelection[K comparable](sel *ui.Selection[K], live []K) int {
	if sel == nil || sel.Len() == 0 {
		return 0
	}
	var dropped int
	for k := range sel.All() {
		if !slices.Contains(live, k) {
			sel.Remove(k)
			dropped++
		}
	}
	return dropped
}

// ToggleKey 选中就取消、没选中就加上，返回切换后是否处于选中。
//
// 表头的「全选」勾选框要按当前状态决定动作，所以要把结果报回去。
func ToggleKey[K comparable](sel *ui.Selection[K], k K) bool {
	if sel == nil {
		return false
	}
	if sel.Has(k) {
		sel.Remove(k)
		return false
	}
	sel.Add(k)
	return true
}

// SelectKeys 丢掉现有选择，改为正好选中 keys。
//
// 比「Add 一遍再指望旧的还在」清楚：搜索框过滤后按 Cmd+A，选中的应当
// 只有看得见的那些，前一次的结果不该残留。
func SelectKeys[K comparable](sel *ui.Selection[K], keys []K) {
	if sel == nil {
		return
	}
	sel.Clear()
	for _, k := range keys {
		sel.Add(k)
	}
}

// AllSelected 报告 rows 是否全被选中（表头勾选框画不画对勾）。
//
// rows 为空时返回 false：没有行可全选，勾选框该显示为「未选中」而不是
// 一个骗人的对勾。
func AllSelected[K comparable](sel *ui.Selection[K], rows []K) bool {
	if sel == nil || len(rows) == 0 {
		return false
	}
	for _, k := range rows {
		if !sel.Has(k) {
			return false
		}
	}
	return true
}

// SomeSelected 报告 rows 里是否只选中了一部分（勾选框画横杠）。
func SomeSelected[K comparable](sel *ui.Selection[K], rows []K) bool {
	if sel == nil || len(rows) == 0 {
		return false
	}
	var hit int
	for _, k := range rows {
		if sel.Has(k) {
			hit++
		}
	}
	return hit > 0 && hit < len(rows)
}

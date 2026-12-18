package notebook

// 状态分两层：库与草稿是一进程一份，视图是一扇窗口一份。
//
// 为什么分成两处而不是全塞进窗口：正文与撤销历史属于一篇笔记——笔记本与以后那一扇
// 抽屉看同一篇时必须共用一份，否则谁后画谁就把前者的正文盖掉，而 Ctrl+Z 撤掉的是
// 另一个 surface 里打的字。反过来「看哪一篇、展开哪些文件夹、哪一种三态」属于那一扇
// 窗口：把它写进库里，库就成了视图，所以它由宿主存进自己的设置（Options.LoadView /
// SaveView），本包只负责读回来时把缺的那一格补上。

import (
	"slices"
	"time"

	"github.com/barryzxy/iotgo-mygo/notes"
)

const (
	// noteDebounce 是最后一次打字之后等多久落盘。500ms 是弹窗那一段时间的数，收到
	// 300ms 是为了让「切走时 flush」与「打字时自动存」这两条路给人的感觉一致。
	noteDebounce = 300 * time.Millisecond

	// 三态：只编辑、编辑与预览并排、只预览。
	noteModeEdit    = 0
	noteModeSplit   = 1
	noteModePreview = 2

	// 范围的两种：全部，还是只看这台机器（靠 host 标签筛，判词在 notes.HostKeep，
	// 什么时候真按它筛在 Book.scopeOn——宿主没接 Host 钩子时这一格是死字）。导出是因为
	// 从台账某一行点开笔记本的宿主要把那一挡直接设成「这台机器」（Book.ShowScope），而它
	// 得说得清自己设的是哪一格；值一个都没动，老配置里那一条照读。
	ScopeAll  = ""
	ScopeHost = "host"
)

// View 是笔记本那一扇窗口的样子。分割线、展开的文件夹、搜索串、范围、当前文件夹与
// 选中篇都归宿主存——它们是「怎么看」，不是「写了什么」。
//
// 它是本包唯一改过名字的类型（宿主那边叫 noteView）：宿主要在自己的设置结构体里
// 摆一个它，而 settings 的字段类型写成 notebook.noteView 是不可能的。字段名与 JSON
// 标签一个都没动，所以老配置文件读回来还是原来那一份。
//
// 窗口开没开不在这里：那一档归平台自己（关掉就没了，下次从顶栏那颗图标再开），
// 存两份就会在下次打开时各说各话。
type View struct {
	Percent  float32  `json:"percent"` // 编辑与预览那条分割线，0~100
	Expanded []string `json:"expanded,omitempty"`
	// Parts 是「已经见过的哪几档分区」。分区那一档的开合与目录同一讲究，认的就是
	// Expanded 里那个 @名 键，可老设置里从没写过这种键——不加这一条，升级后第一次
	// 打开就是整棵全塌着，人只当笔记被删了。这一份记着见过谁，seedParts 才只给真没见过
	// 的那一档补一笔展开，第二回不再替人把他折掉的那一档顶开。
	Parts []string `json:"parts,omitempty"`
	Query string   `json:"query,omitempty"`
	// Scope 是「全部笔记」还是「只看这台机器」（ScopeHost）。它跟着 settings 走而不是
	// 跟着机器走：人从某一行开了一次、切回全部，那一选择下次开窗口还在。宿主要让它生效得
	// 接上 Options.Host——没接或认不出机器时它一律按「全部」处理（Book.scopeOn），所以老
	// 配置里残留的那一条不会把人锁在一棵空树里。
	Scope string `json:"scope,omitempty"`
	// Source（「只看哪个 app 写的」）随左栏那个下拉一起撤了：分区那一层把「谁写的」
	// 摊在树顶，再来一挡筛选只是把同一件事问两遍。老配置里那一条读回来自然被
	// 忽略，不碍事。
	Folder   string `json:"folder,omitempty"`
	Selected string `json:"selected,omitempty"`
	Mode     int    `json:"mode"`
	// NoOutline 是「不要右边那一列大纲」。存反了一格是故意的：大纲默认开，而老数据
	// 里根本没这个字段、读回来就是零值，零值必须正好是「要看见大纲」那一个答案。
	NoOutline bool `json:"noOutline,omitempty"`
	// NoTree 是「不要左边那一列目录」，与上面那一条同一个讲究：默认看得见。折掉它是为了
	// 把宽度还给正文（那里那一排按钮合并之后比一列树更需要地方），而不是为了多看一眼正文：
	// 折起来时那一列整个撤掉，人从顶栏重新打开窗口还是能看见它。
	NoTree bool `json:"noTree,omitempty"`
	// Focus 是专注模式：只把光标所在那一块照常画，其余压暗。默认关——它改变的是
	// 「看见整篇」这件事，得人自己选。
	Focus bool `json:"focus,omitempty"`
	// FontDelta 是正文比默认字号大几档（-2..4，一档 1 DIP）：存增量而不是存绝对值，
	// 主题换了基准字号时这一挡仍然是「比我习惯的大一点」。
	FontDelta int `json:"fontDelta,omitempty"`
	// Width 是行宽（多少个字符），0 是不限：长行在一扇宽窗口里读不住行，而把它限死
	// 会让人在小窗口里横向滚动——所以是一挡可调而不是一条规矩。
	Width int `json:"width,omitempty"`
	// PDF 导出页式：纸张、横竖、页边距（毫米）、字号（磅）。空/零走 notes.DefaultPDFFormat。
	PDFPaper     string  `json:"pdfPaper,omitempty"`
	PDFLandscape bool    `json:"pdfLandscape,omitempty"`
	PDFMarginMM  float64 `json:"pdfMarginMm,omitempty"`
	PDFFontSize  float64 `json:"pdfFontSize,omitempty"`
}

// pdfFormat 把 View 里记住的页式收成 notes.PDFFormat。
func (v View) pdfFormat() notes.PDFFormat {
	f := notes.DefaultPDFFormat()
	if v.PDFPaper != "" {
		f.Paper = v.PDFPaper
	}
	f.Landscape = v.PDFLandscape
	if v.PDFMarginMM > 0 {
		f.MarginMM = v.PDFMarginMM
	}
	if v.PDFFontSize > 0 {
		f.FontSize = v.PDFFontSize
	}
	return f
}

// outline 说这一列大纲要不要画。
func (v View) outline() bool { return !v.NoOutline }

// aside 说左边那一列目录要不要画。
func (v View) aside() bool { return !v.NoTree }

// expanded 问一层展开没展开。名单是切片而不是 map：它要进设置的 JSON。
func (v *View) expanded(id string) bool { return slices.Contains(v.Expanded, id) }

// setExpanded 把一层的开合当场写进名单。走 noteExpand 而不是就地 append：settings 里那一份
// 与 view 这一份共过底层数组，就地改会隔着窗口动到对方（noteExpand 对「没变化」返回的
// 就是原来那一份，所以宿主原先那一句提前返回不必留着）。
func (v *View) setExpanded(key string, on bool) {
	v.Expanded = noteExpand(v.Expanded, key, on)
}

// defaultView 补上没写过的那一格：分割线只能落在 0 与 100 之间，否则那一刀切在边界
// 上，两块面板会塌成一条缝。别的都零值即用——Mode 的零值就是编辑态，两列的默认是
// 看得见，这与上面那两条「存反了一格是故意的」是同一件事的两面。
func defaultView(v View) View {
	if v.Percent <= 0 || v.Percent >= 100 {
		v.Percent = 50
	}
	return v
}

// noteExpand 把某一层的展开状态写成 want，返回新的名单。名单是切片而不是 map，
// 因为它要进设置的 JSON。
//
// 两个分支都先复制一份再改：append 可能就地复用底层数组，而这一份名单同时住在
// View.Expanded（要落盘）与这一次画出来的树里，就地改会让「取消」也生效。
func noteExpand(ids []string, id string, want bool) []string {
	i := slices.Index(ids, id)
	if want && i < 0 {
		return append(append([]string(nil), ids...), id)
	}
	if !want && i >= 0 {
		return slices.Delete(append([]string(nil), ids...), i, i+1)
	}
	return ids
}

// noteExpandedSet 把名单摊成树那边要的 map。每帧建一个 map 的代价是几十次插入，
// 换掉一次 JSON 数组的解析是划算的。
func noteExpandedSet(ids []string) map[string]bool {
	set := make(map[string]bool, len(ids))
	for _, id := range ids {
		set[id] = true
	}
	return set
}

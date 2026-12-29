package form

import "github.com/egoist/mygo/ui"

// 设置页的滚动位与搜索词得活得比一次装配久。宿主推自己那一格代数信号就会把整页重装配
// 一轮（切语言、换数据库文件、清缓存那几类都得重装，否则字与数字停在开机那一刻），而
// MyGo 1.0 没有跨装配的元素身份——Key 只管无障碍命名——所以 ScrollArea 就地新建的那份
// 偏移会随旧节点一起被拆：正看着的那一行每次改完设置就弹回顶上。库替它记着，口径同
// choice/keep.go：按 {窗口, 这一页} 建表，配 epoch 与 ui.OnCleanup 回收。

// settingsIdent 认得「哪一扇窗里的哪一页设置」。身份取宿主那根选择指针：同一扇窗里
// 两页设置各有一根，宿主把结构体重建了也就换了一页，旧的那档随后被清掉。
type settingsIdent struct {
	c   *ui.Context
	sel *string
}

// 两档不属于任何分类的滚动位。以 NUL 开头，分类 id 取不出这种名字，撞不上。
const (
	railPane   = "\x00rail"
	searchPane = "\x00search"
)

// settingsKeep 是一页设置在装配这一轮之外留下的东西：每一档的偏移、搜索框那一根信
// 号，以及 epoch——本趟装配领到的号。
type settingsKeep struct {
	panes map[string]*ui.ScrollState
	query *ui.Signal[string]
	epoch int
}

var (
	// settingsKeeps 存着正开着的那些设置页的记忆。MyGo 重装配是先建新作用域、后拆
	// 旧的（ui/flow.go 的 dynamic.run），所以新趟总能读到上一趟留下的那一份。
	settingsKeeps = map[settingsIdent]*settingsKeep{}
	// settingsSeq 是发号的计数器，凭它分得清「同一页重画了一遍」和「那页真走了」。
	settingsSeq int
)

// keepSettings takes this build's record of one settings page. 必须在装配体里调：
// 要 ui.OnCleanup。同一页在重装配里再调一次也安全——号被新趟领走，旧的就不清了。
func keepSettings(sel *string) *settingsKeep {
	id := settingsIdent{c: ui.Current(), sel: sel}
	kept := settingsKeeps[id]
	if kept == nil {
		kept = &settingsKeep{panes: map[string]*ui.ScrollState{}}
		settingsKeeps[id] = kept
	}
	settingsSeq++
	kept.epoch = settingsSeq
	my := kept.epoch
	ui.OnCleanup(func() {
		// 号还在自己手里，才说明没人接手——窗真关了、页真换走了，下一趟进来该从头
		// 开始，而不是停在上次离开的那一行。
		if kept.epoch == my {
			delete(settingsKeeps, id)
		}
	})
	return kept
}

// pane returns the scroll record of one slot, making it on first ask.
func (k *settingsKeep) pane(slot string) *ui.ScrollState {
	st := k.panes[slot]
	if st == nil {
		st = ui.NewScrollState()
		k.panes[slot] = st
	}
	return st
}

// querySignal 是这一趟的搜索框，初值取上一趟留下的字，同 choice.querySignal 那条理
// 由：不把旧那根递过去，因为旧层拆掉时会往共用信号写回。靠拆掉时留个档也不成——重装
// 配是先建新作用域、后拆旧作用域，等旧那趟把字写下，新趟早已按空字建完了。
func (k *settingsKeep) querySignal() *ui.Signal[string] {
	was := ""
	if k.query != nil {
		was = k.query.Peek()
	}
	query := ui.NewSignal(was)
	k.query = query
	return query
}

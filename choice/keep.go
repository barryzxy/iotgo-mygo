package choice

import (
	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
)

// popIdent 认得「哪一扇窗里的哪一个下拉」：c 是那扇窗（每窗口只有一个稳定的
// *ui.Context），id 是宿主给控件的身份。MyGo 1.0 没有跨装配的元素身份——Key 只
// 管无障碍命名，重装配后是全新的一批节点——所以「这还是刚才那个下拉吗」只能由
// 宿主回答，库替它记住开合与过滤词。
type popIdent struct {
	c  *ui.Context
	id string
}

// popKeep 是一个下拉在本趟装配之外还留下的东西：弹层开着没有、过滤框里敲了哪几个字，
// 以及 epoch——本趟装配领到的号。
type popKeep struct {
	id    popIdent
	epoch int
	open  *ui.Signal[bool]
	query *ui.Signal[string]
}

var (
	// pops 存着「正显示着的那些下拉」的记忆。MyGo 重装配是先建新作用域、后拆旧的
	// （ui/flow.go 的 dynamic.run），所以新趟总能读到上一趟留下的那一份。
	pops = map[popIdent]*popKeep{}
	// popSeq 是发号的计数器，每趟装配领一个，凭它分得清「同一个下拉重画了一遍」和
	// 「那个下拉真的走了」。
	popSeq int
)

// keepPopup takes the record of the select named ident, or nil when there is
// nothing for the library to remember: the select brought no ident, or the
// host holds the open state itself (SelectOptions.Open), which is already a
// promise that it survives rebuilds.
func keepPopup(ident string, host *ui.Signal[bool]) *popKeep {
	if ident == "" || host != nil {
		return nil
	}
	id := popIdent{c: ui.Current(), id: ident}
	kept := pops[id]
	if kept == nil {
		kept = &popKeep{id: id}
		pops[id] = kept
	}
	popSeq++
	kept.epoch = popSeq
	my := kept.epoch
	ui.OnCleanup(func() {
		// 号还在自己手里，才说明没人接手——页面真换走了、窗口真关了，弹层不该在下
		// 一次进来时自己打开。重装配那一趟已经先把号领走，这里就不清。
		if kept.epoch != my {
			return
		}
		delete(pops, id)
	})
	return kept
}

// popupSignal is where this build's popup open state lives: the host's while
// it holds one, otherwise a fresh signal that starts out as open as the
// select was a moment ago.
//
// 每趟新建而不是把上一趟那根信号递过去，是因为 MyGo 的弹层在自己的层被关掉时会往
// 它拿到的那根信号里写 false（ui/bases_popup.go 的 newPopup）。旧层的这一笔来得比
// 新层建起更晚，共用一根信号的话，刚睁开的弹层就被自己上一世的死讯合上了。
func popupSignal(host *ui.Signal[bool], keep *popKeep) *ui.Signal[bool] {
	if host != nil {
		// 宿主自己的开合也要进 Busy，Hold 才能在弹层开着时挡住 DynamicOn。
		kit.TrackOpen(host)
		return host
	}
	// 仍每趟新建信号（旧层 dismiss 往共用那根写 false 会把新层合上）；
	// 初值直接带上「上一趟开着」，不在装配体里 Set——那一笔会被测成「无主写信号」。
	open := ui.NewSignal(keep.wasOpen())
	if keep != nil {
		keep.open = open
	}
	kit.TrackOpen(open)
	return open
}

// wasOpen reports whether the popup was open when this build's turn came. A
// keep with no memory of it never asked to be remembered, so the select
// starts closed exactly as it always did.
func (k *popKeep) wasOpen() bool {
	return k != nil && k.open != nil && k.open.Peek()
}

// querySignal is this build's filter box, starting with the words typed into
// the last one. 重装配把「已经打了两个字的过滤框」洗成空的，列表跟着变回全部，
// 操作员正要点的那一项就又从长列表里消失了。
func (k *popKeep) querySignal() *ui.Signal[string] {
	query := ui.NewSignal(k.wasQuery())
	if k != nil {
		k.query = query
	}
	return query
}

// wasQuery reports what the filter held, empty for a select with no memory.
func (k *popKeep) wasQuery() string {
	if k == nil || k.query == nil {
		return ""
	}
	return k.query.Peek()
}

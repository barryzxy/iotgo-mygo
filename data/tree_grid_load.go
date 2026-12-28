package data

import (
	"context"
	"slices"
)

// 这一族是模型里唯一跨 goroutine 的部分：摊平与勾选是纯算式，取子要出门、要排队、
// 要把答案送回主线程再认身份。风险不同就分开放，改行区的时候不至于顺手动到线程边界。
// 账本字段（state / cancel / req / queue / going）仍记在 tree_grid_model.go 上。

// treeGridFetch 记一个分支的懒加载走到了哪一步。零值即「还没取过」，
// 所以 map 里查不到的项天然就是要去取的那些。
type treeGridFetch uint8

const (
	treeGridToFetch treeGridFetch = iota
	treeGridFetching
	treeGridFetched
	treeGridFailed
)

// treeGridLoads 是一同时能跑几趟取子。展开整棵树会一次点着十几个分支，不限就
// 等于让宿主的面板替他把连接池占满；排队的行照旧显「正在取」，只是晚一点起跑。
const treeGridLoads = 4

// request 为一个展开的分支记上「在途」并排队。它在行 memo 里也可能被调到，所以先把
// 状态钉成「在途」再排队：同一轮里第二次走到这里就不该再取一遍。
func (m *treeGridModel[Item, Key]) request(k Key) {
	if m.o.Load == nil || m.state[k] != treeGridToFetch {
		return
	}
	m.state[k] = treeGridFetching
	m.queue = append(m.queue, k)
	m.pump()
}

// pump 把排上了队的分支放出去，同时在跑的只有 treeGridLoads 趟。它只在主线程
// 被叫到（起跑、答案落回、折叠），所以 going 与 queue 不需要锁。
func (m *treeGridModel[Item, Key]) pump() {
	for m.going < treeGridLoads && len(m.queue) > 0 {
		k := m.queue[0]
		m.queue = m.queue[1:]
		m.start(k)
	}
}

// start 真的把一趟取子丢到别的 goroutine 里。答案落回时先认身份：组件已经走了、
// 或者这一枝重新起过一趟，那份旧答案就不能再写进账。
func (m *treeGridModel[Item, Key]) start(k Key) {
	m.seq++
	m.req[k] = m.seq
	want := m.seq
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel[k] = cancel
	m.going++
	c := m.c
	go func() {
		kids, err := m.o.Load(ctx, k)
		c.Post(func() {
			m.going--
			defer m.pump()
			if !m.alive || m.req[k] != want {
				return
			}
			delete(m.req, k)
			if cf := m.cancel[k]; cf != nil {
				cf()
				delete(m.cancel, k)
			}
			if err != nil {
				m.state[k] = treeGridFailed
			} else {
				m.state[k] = treeGridFetched
				m.kids[k] = kids
			}
			m.ver.Set(m.ver.Peek() + 1)
			if m.o.Loaded != nil {
				m.o.Loaded(k, err)
			}
		})
	}()
}

// unqueue 把还没起跑的那一枝从队里摘掉：折叠已经把它撤了，再放出去就是一趟
// 没人要的取子。已经在跑的那几趟由 fold 走 cancel，不归这里管。
func (m *treeGridModel[Item, Key]) unqueue(k Key) {
	if i := slices.Index(m.queue, k); i >= 0 {
		m.queue = append(m.queue[:i], m.queue[i+1:]...)
	}
}

// retry 把失败那一枝退回「还没取过」，让 walk 再跑一次 request。
func (m *treeGridModel[Item, Key]) retry(k Key) {
	if m.state[k] != treeGridFailed {
		return
	}
	delete(m.state, k)
	delete(m.kids, k)
	m.ver.Set(m.ver.Peek() + 1)
}

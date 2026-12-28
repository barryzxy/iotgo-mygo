package data

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/barryzxy/iotgo-mygo/uitest"
	"github.com/egoist/mygo/ui"
)

// gridSource 是一张掐着时间回答的取子后端：每一趟上路时先喊一声自己的号，
// 再等测试把属于它的那个口子关掉才答。取子跑在别的 goroutine 里，不这样捏着，
// 「在途」「迟到」「落定」三张脸就没法按顺序看一遍。
type gridSource struct {
	trip    atomic.Int32
	live    atomic.Int32
	peak    atomic.Int32
	entered chan int
	gate    []chan struct{}
	kids    [][]gNode
	errs    []error
}

func newSource() *gridSource {
	return &gridSource{entered: make(chan int, 8)}
}

// answer 排好下一趟的答复：kids 是它交回的孩子，err 非 nil 即这一趟取失败了。
func (s *gridSource) answer(kids []gNode, err error) {
	s.gate = append(s.gate, make(chan struct{}))
	s.kids = append(s.kids, kids)
	s.errs = append(s.errs, err)
}

// let 放第 n 趟出去答题。
func (s *gridSource) let(n int) { close(s.gate[n-1]) }

// Load 交回本趟的答复。它不听 ctx 的取消：这正是要试的那种宿主——折叠了还在
// 往下跑，答案照样送回来，件得自己认得出这是被顶掉的那一趟。live 数同时堵住
// 在口子上的那几趟，峰值留给测试断并发上限：一个号说不了「同时跑了几趟」。
func (s *gridSource) Load(_ context.Context, _ string) ([]gNode, error) {
	n := int(s.trip.Add(1))
	on := int(s.live.Add(1))
	for {
		held := int(s.peak.Load())
		if on <= held || s.peak.CompareAndSwap(int32(held), int32(on)) {
			break
		}
	}
	s.entered <- n
	<-s.gate[n-1]
	s.live.Add(-1)
	return s.kids[n-1], s.errs[n-1]
}

// began 等第 want 趟真的上路。不等就往下点，两趟的先后就成了运气。
func began(t *testing.T, s *gridSource, want int) {
	t.Helper()
	for range 2000 {
		select {
		case n := <-s.entered:
			if n != want {
				t.Fatalf("trip %d got in first, want %d", n, want)
			}
			return
		default:
			time.Sleep(time.Millisecond)
		}
	}
	t.Fatalf("trip %d never started", want)
}

// lands 一遍遍让画面转起来，直到后台的答案真的落到行上。有上限：等不到就报，
// 不拿整个包陪一条永远不来的答案。
func lands(t *testing.T, tt *ui.Tester, cond func() bool) {
	t.Helper()
	for range 200 {
		if cond() {
			return
		}
		tt.Advance(5 * time.Millisecond)
		tt.Frame()
	}
	t.Fatalf("the answer never landed: %q", tt.Texts())
}

// TestTreeGridLoadsChildren 检查懒加载的三张脸：在途转圈、落定出行、失败给重试，
// 而折叠着没摊开的枝不许被抢着去取。
func TestTreeGridLoadsChildren(t *testing.T) {
	s := newSource()
	s.answer([]gNode{{id: "502", size: 11}}, nil)
	s.answer(nil, errors.New("off the bus"))
	s.answer([]gNode{{id: "C:", size: 40}}, nil)
	var heard []string
	nodes := []gNode{{id: "Ports", size: 2, more: true}, {id: "Drives", size: 1, more: true}}
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			HasKids:  func(n gNode) bool { return n.more },
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Load:     s.Load,
			Loaded:   func(k string, err error) { heard = append(heard, fmt.Sprintf("%s=%t", k, err == nil)) },
		})
	}, 500, 400)
	// 两枝都只写着「还能展开」：没摊开就不该去问，问一趟是一条网络请求。
	if s.trip.Load() != 0 {
		t.Fatalf("shut branches got fetched %d times", s.trip.Load())
	}
	click(t, tt, "Expand Ports")
	began(t, s, 1)
	if !tt.HasText("Loading") {
		t.Errorf("an in-flight branch shows no spinner: %q", tt.Texts())
	}
	if len(heard) != 0 {
		t.Errorf("a branch still fetching reported %v", heard)
	}
	s.let(1)
	lands(t, tt, func() bool { return tt.HasText("502") })
	if tt.HasText("Loading") {
		t.Errorf("the spinner outlived the answer: %q", tt.Texts())
	}
	if !slices.Contains(heard, "Ports=true") {
		t.Errorf("a landed branch reported %v", heard)
	}
	// 取失败要说出来，还要留一条再试的路：把枝悄悄抹掉等于让人以为它本来就没孩子。
	click(t, tt, "Expand Drives")
	began(t, s, 2)
	s.let(2)
	lands(t, tt, func() bool { return tt.HasText("Could not load children") })
	if !slices.Contains(heard, "Drives=false") {
		t.Errorf("a failed branch reported %v", heard)
	}
	before := baseline()
	click(t, tt, "Retry")
	began(t, s, 3)
	if !tt.HasText("Loading") || tt.HasText("Could not load children") {
		t.Errorf("retrying left the old failure on screen: %q", tt.Texts())
	}
	cues(t, before, sound.Tick)
	s.let(3)
	lands(t, tt, func() bool { return tt.HasText("C:") })
	if s.trip.Load() != 3 {
		t.Errorf("the table asked %d times, want exactly the three we released", s.trip.Load())
	}
	quiet(t, tt)
}

// TestTreeGridCapsConcurrentLoads 检查一次摊开整张表时取子不同时跑过四趟：
// 多的那些排着队照旧显「正在取」，等前面的落定才起跑，不是一起扑上去。
func TestTreeGridCapsConcurrentLoads(t *testing.T) {
	s := newSource()
	var nodes []gNode
	for i := range 6 {
		nodes = append(nodes, gNode{id: fmt.Sprintf("b%d", i), size: i, more: true})
		s.answer([]gNode{{id: fmt.Sprintf("k%d", i), size: i}}, nil)
	}
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			HasKids:  func(n gNode) bool { return n.more },
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Load:     s.Load,
		})
	}, 500, 400)
	// 表头那颗一次把每一枝都摊开：六枝排队，只有四枝起跑。
	click(t, tt, "Expand or collapse all rows")
	for i := 1; i <= treeGridLoads; i++ {
		began(t, s, i)
	}
	if got := int(s.peak.Load()); got != treeGridLoads {
		t.Errorf("the first burst ran %d loads, want %d", got, treeGridLoads)
	}
	if got := int(s.trip.Load()); got != treeGridLoads {
		t.Errorf("%d trips got in, want the four running ones", got)
	}
	// 腾出一个位子，队里的下一趟才起跑。
	s.let(1)
	lands(t, tt, func() bool { return int(s.trip.Load()) == treeGridLoads+1 })
	if got := int(s.peak.Load()); got > treeGridLoads {
		t.Errorf("peak concurrency %d over the cap", got)
	}
	for i := 2; i <= 6; i++ {
		s.let(i)
	}
	lands(t, tt, func() bool {
		for _, n := range nodes {
			if !tt.HasText(strings.Replace(n.id, "b", "k", 1)) {
				return false
			}
		}
		return true
	})
	if got := int(s.peak.Load()); got > treeGridLoads {
		t.Errorf("peak concurrency %d over the cap once everything landed", got)
	}
	if s.trip.Load() != 6 {
		t.Errorf("the table asked %d times, want the six branches once each", s.trip.Load())
	}
	quiet(t, tt)
}

// TestTreeGridDropsStaleAnswers 检查被折叠取消的那一趟：宿主不认取消、答案照送回来时，
// 件得把它挡在门外——它不能顶掉重新展开后正在跑的那一趟，也不能把旧孩子画上屏。
func TestTreeGridDropsStaleAnswers(t *testing.T) {
	s := newSource()
	s.answer([]gNode{{id: "late", size: 9}}, nil)
	s.answer([]gNode{{id: "now", size: 1}}, nil)
	nodes := []gNode{{id: "Ports", size: 2, more: true}}
	open := ui.NewSet[string]()
	tt := uitest.Open(t, func() {
		TreeGrid("Devs", nodes, gKey, gridKids, gridCols, gridCell, TreeGridOptions[gNode, string]{
			Expanded: open,
			HasKids:  func(n gNode) bool { return n.more },
			RowLabel: func(n gNode) string { return n.id },
			Compare:  gridWeigh,
			Load:     s.Load,
		})
	}, 500, 400)
	click(t, tt, "Expand Ports")
	began(t, s, 1)
	click(t, tt, "Collapse Ports")
	if tt.HasText("Loading") {
		t.Errorf("a shut branch still shows a spinner: %q", tt.Texts())
	}
	click(t, tt, "Expand Ports")
	began(t, s, 2)
	// 先只放被取消的那一趟回来：它这一答正好落在新请求在途的时候。
	s.let(1)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if tt.HasText("late") {
		t.Errorf("the cancelled trip drew its children over the running one: %q", tt.Texts())
	}
	if !tt.HasText("Loading") {
		t.Errorf("the stale answer took the running trip's face: %q", tt.Texts())
	}
	s.let(2)
	lands(t, tt, func() bool { return tt.HasText("now") })
	if tt.HasText("late") {
		t.Errorf("the dropped answer showed up later: %q", tt.Texts())
	}
	quiet(t, tt)
}

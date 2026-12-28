package code

import (
	"strconv"
	"testing"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const (
	diffBefore = "package main\n\nfunc main() {\n\tprintln(\"one\")\n}\n"
	diffAfter  = "package main\n\nfunc main() {\n\tprintln(\"two\")\n\tprintln(\"three\")\n}\n"
)

// 两段文本直接进来就有 diff：栏上那两条统计是这一份状态报的增删行数，文件名也在栏上。
func TestDiffTextShowsStats(t *testing.T) {
	want := &editor.DiffState{Old: editor.NewBuffer(diffBefore), New: editor.NewBuffer(diffAfter)}
	added, deleted := want.Stats()
	tt := ui.NewTester(padded(func() {
		DiffText("main.go", diffBefore, diffAfter, DiffTextOptions{})
	}), 620, 320)
	if added == 0 || deleted == 0 {
		t.Fatalf("样例文本没有增删：+%d −%d", added, deleted)
	}
	if !tt.HasExactText("+"+strconv.Itoa(added)) || !tt.HasExactText("−"+strconv.Itoa(deleted)) {
		t.Errorf("统计没上栏：+%d −%d，texts %q", added, deleted, tt.Texts())
	}
	if !tt.HasExactText("main.go") {
		t.Errorf("文件名没上栏：%q", tt.Texts())
	}
	settles(t, tt, "DiffText")
}

// 栏尾那颗按钮抄的是同一份 DiffPatch 算出来的补丁；两段一样时没有补丁可抄，就不摆它。
func TestDiffTextCopyButton(t *testing.T) {
	tt := ui.NewTester(padded(func() {
		DiffText("main.go", diffBefore, diffAfter, DiffTextOptions{})
	}), 620, 320)
	if !tt.HasExactText("Copy patch") {
		t.Errorf("没有复制补丁那颗按钮：%q", tt.Texts())
	}
	rebuilt(tt)
	if !tt.HasExactText("Copy patch") {
		t.Errorf("重装之后按钮没了：%q", tt.Texts())
	}
	tt = ui.NewTester(padded(func() {
		DiffText("same.go", diffAfter, diffAfter, DiffTextOptions{})
	}), 620, 320)
	if tt.HasExactText("Copy patch") {
		t.Error("两段一样也摆了那颗按钮")
	}
}

// 宿主存一份 State 传进来，件就复用而非另造：缓冲还是那两块，宿主留在状态里的
// 东西（分栏宽度、展开的行）于是跨得过每一次重新装配。
func TestDiffTextKeepsHostState(t *testing.T) {
	st := &editor.DiffState{}
	tt := ui.NewTester(padded(func() {
		DiffText("main.go", diffBefore, diffAfter, DiffTextOptions{State: st})
	}), 620, 320)
	old, neu := st.Old, st.New
	if old == nil || neu == nil {
		t.Fatal("件没把两段文本装进宿主的状态")
	}
	// 分栏宽度是宿主与用户之间的那个数，件一个字都不写：它还在，说明用的是同一份状态。
	st.SplitPercent = 40
	rebuilt(tt)
	if st.Old != old || st.New != neu {
		t.Error("重装换了缓冲，展开与滚动就随旧的丢了")
	}
	if st.SplitPercent != 40 {
		t.Errorf("SplitPercent = %v，状态被件顶掉了", st.SplitPercent)
	}
	settles(t, tt, "DiffText state")
}

// 布局标志没宿主可住，就住在件自己身上：点开关换的是这一份状态的 Layout，并出一声。
func TestDiffTextSwitchesLayout(t *testing.T) {
	st := &editor.DiffState{}
	tt := ui.NewTester(padded(func() {
		DiffText("main.go", diffBefore, diffAfter, DiffTextOptions{State: st})
	}), 620, 320)
	if st.Layout != editor.DiffSplit {
		t.Errorf("默认该是分栏，却是 %v", st.Layout)
	}
	before := baseline()
	click(t, tt, "Unified")
	if st.Layout != editor.DiffUnified {
		t.Errorf("点完并排 Layout = %v", st.Layout)
	}
	cues(t, before, sound.Select)
	settles(t, tt, "DiffText unified")
}

// NoSplit 存的是「不要分栏」：零值落在分栏那一面，而从这里起步是并排。
func TestDiffTextNoSplit(t *testing.T) {
	st := &editor.DiffState{}
	tt := ui.NewTester(padded(func() {
		DiffText("main.go", diffBefore, diffAfter, DiffTextOptions{State: st, NoSplit: true})
	}), 620, 320)
	if st.Layout != editor.DiffUnified {
		t.Errorf("NoSplit 下 Layout = %v，想要并排", st.Layout)
	}
	settles(t, tt, "DiffText NoSplit")
}

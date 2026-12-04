package main

import (
	"os"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestGapReport 汇总「为什么这条没渲染出来」：按原因归类，再按包点出数量。
// 只在 DEMO_GAPS 置起时跑——它断言的是现状而非目标，把它变成硬闸门只会逼人
// 把卡片藏起来；它的价值是让补齐缺口有一张可对照的清单。
func TestGapReport(t *testing.T) {
	if os.Getenv("DEMO_GAPS") == "" {
		t.Skip("设 DEMO_GAPS=1 才出报告")
	}
	a := newApp()
	tt := ui.NewTester(a.view, 1400, 900)
	tt.Frame()
	// 逐页走完，让每一张卡片都真的进过一次 stage：broken 是渲染时才登记的。
	// 每页跑几帧是因为造参会自学：一张卡片可能先报错、下一帧才用学来的参数重画。
	pages := (len(a.items) + pageSize - 1) / pageSize
	for page := 1; page <= pages; page++ {
		a.page = page
		a.tab = 0
		for settle := 0; settle < 6; settle++ {
			tt.Frame()
		}
	}

	// 不可调用（callable 就没放行）的那些，按“卡住的类型”归类。
	typeCensus := map[string]int{}
	for _, w := range comps {
		if callable(w) {
			continue
		}
		typeCensus[blocker(w.fn)]++
	}
	var keys []string
	for k := range typeCensus {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return typeCensus[keys[i]] > typeCensus[keys[j]] })
	t.Logf("注册表 %d 条，可自动渲染 %d 条，被排除 %d 条", len(comps), len(a.items), len(comps)-len(a.items))
	t.Logf("  实际画出 %d 条，占位 %d 条；造参自学到图标位的 %d 件",
		len(a.items)-len(a.broken), len(a.broken), len(a.iconed))
	for _, k := range keys {
		t.Logf("  排除 %-46s %d", k, typeCensus[k])
	}

	// 帧内炸掉的，按 panic 文本的首句归类；同因的组件列出来好逐个修。
	reasons := map[string][]string{}
	for key, why := range a.broken {
		reasons[firstLine(why)] = append(reasons[firstLine(why)], key)
	}
	var rs []string
	for k := range reasons {
		rs = append(rs, k)
	}
	sort.Slice(rs, func(i, j int) bool { return len(reasons[rs[i]]) > len(reasons[rs[j]]) })
	t.Logf("渲染未成功的 %d 条，分 %d 类原因", len(a.broken), len(rs))
	for _, r := range rs {
		list := reasons[r]
		sort.Strings(list)
		t.Logf("  [%d] %s", len(list), r)
		if len(list) <= 12 {
			t.Logf("      %s", strings.Join(list, ", "))
		}
	}
}

// blocker 说明一个组件为什么过不了 callable：返回第一个造不出来的类型，
// 全都能造出来则说明它本身不是组件（无 *ui.Context 首参或不返回 Element）。
func blocker(fn any) string {
	v := reflect.ValueOf(fn)
	if v.Kind() != reflect.Func {
		return "不是函数"
	}
	t := v.Type()
	if t.IsVariadic() {
		return "变参函数"
	}
	if t.NumIn() < 1 || t.In(0) != typeContext {
		return "首参不是 *ui.Context"
	}
	if t.NumOut() < 1 || t.Out(0) != typeElement {
		return "不返回 ui.Element"
	}
	s := &seeder{app: &App{holds: map[string]any{}}}
	for i := 1; i < t.NumIn(); i++ {
		if !s.ok(t.In(i), s.argAt(i)) {
			return "参数类型 " + t.In(i).String()
		}
	}
	return "其他"
}

// firstLine 取 panic 文本的首行，再把引号里的样例文字和数字抹掉：同一个
// 校验在不同 label、不同包上反复出现，不归一化就分不出真正的几类原因。
func firstLine(why string) string {
	if i := strings.IndexByte(why, '\n'); i >= 0 {
		why = why[:i]
	}
	why = strings.TrimSpace(why)
	why = quoted.ReplaceAllString(why, "\"\"")
	return digits.ReplaceAllString(why, "N")
}

var (
	quoted = regexp.MustCompile(`"[^"]*"`)
	digits = regexp.MustCompile(`-?\d+`)
)

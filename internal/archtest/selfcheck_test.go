package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// 闸门的闸门。守卫自己不会失效报警：checkX 被改名、从 TestGoRules 摘下来、或者
// 改成永远返回 nil，TestGoRules 照样绿——扫不出东西和没在扫，在结果上是同一个样子。
// 下面三件事就是为了让这三种失效都会红：guards 把每条守卫与它的用例、调用点对账；
// TestRulesCatch 末尾数一遍每条守卫到底点红过没有；TestRunPatternBites 重跑自己，
// 证明 -run 拼错时子进程是失败的而不是「no tests to run」加一个 0 退码。
//
// 这份清单同时是索引：想知道某条规矩由谁守、防的是什么，读 guards 一处就够。

// guard 是一条守卫的自述：它在 TestGoRules 里叫什么、在 catchCases 里靠哪个适配器
// 点红、以及它在防什么。三处名字都得对上，由 TestGuardsAreListed 核对。
type guard struct {
	check string // 守卫函数名（rules_test.go、guard10_test.go、setchanged_test.go）
	alias string // catchCases 那条用例调的适配器名（arch_test.go 底部）
	bites bool   // 是否要求至少一条 want>0 的用例；已停用的只钉住「不再误伤」
	what  string // 它在防什么
}

var guards = []guard{
	{"checkImports", "imports", true,
		"跨层向上或平级 import、没登记进 tiers 的包，以及把 testing 带进生产（uitest 只许测试文件 import）"},
	{"checkComments", "comments", true,
		"注释超词数与跨行块注释——长注释该拆进 README，文档里挤一坨对宿主没用"},
	{"checkImportComments", "importComments", true,
		"说明掉进 import 块：编得过、docs/api 与 godoc 收不到，等于那句话没写过"},
	{"checkComponents", "components", true,
		"一文件一导出件与签名契约：不收 *ui.Context、返回 ui.Element、Options 在最后"},
	{"checkNamed", "named", true,
		"导出顶层函数没在同包测试里被点到名字（namedDebt 逐条挂账，只减不增）"},
	// keying 随 1.0 翻规：元素建好之后再 .Key() 正是标准写法，其余交给编译器。
	// 留一条空守卫与一条 want==0 的用例，是为了把「翻过规」这件事钉在测试里，
	// 而不是让它变成一段没人再回头看过的注释。
	{"checkKeying", "keying", false,
		"（已停用）旧的「key 必须在最外层」；现在的正确写法是装配后再 .Key()"},
	{"checkLegacyPoll", "poll", true,
		"元素上的旧轮询读法（Clicked、Hovered 那批过去式），1.0 只有 On* 事件"},
	{"checkGoneAPIs", "gone", true,
		"1.0 删掉的包级 API，以及把窗口上下文当实参递进 ui.* 的旧形状"},
	{"checkSilent", "silent", true,
		"编得过但画面错的写法：颜色字面量、拿 style.Palette 混色、Matrix 零值、Stroke 旧参序"},
	{"checkCueWatch", "cueWatch", true,
		"一次性音效写在 ui.Watch 的 apply 直接体里，宿主每重装配一轮就补一声"},
	{"checkAxes", "axes", true,
		"一个组件开第二根外观轴（变体之外又造尺寸），Options 面一旦分叉就收不回来"},
	{"checkThemeInstall", "themeInstall", true,
		"视图里装主题：下一帧 shell 会盖回来，症状是偶发的颜色不对"},
	{"checkSetChangedSnapshot", "setChanged", true,
		"把字段值快照进视图再 SetChanged：通知发出去了，绑的仍是旧数"},
}

// TestGuardsAreListed 把清单与代码对齐：本包每一条 func check* 都得登记，登记的
// 每一条都得还存在着、被 TestGoRules 真的调用、且适配器确实指向它。
func TestGuardsAreListed(t *testing.T) {
	fset := token.NewFileSet()
	funcs := map[string]*ast.FuncDecl{}
	found := map[string]bool{}
	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			funcs[fd.Name.Name] = fd
			if fd.Recv == nil && strings.HasPrefix(fd.Name.Name, "check") {
				found[fd.Name.Name] = true
			}
		}
	}
	listed := map[string]bool{}
	for _, g := range guards {
		if !found[g.check] {
			t.Errorf("guard %q is not a top-level func check* in this package", g.check)
		}
		listed[g.check] = true
	}
	// 新加守卫却不登记，就会在这里红：它扫得再准也没人知道它存在、也没人给它写用例。
	for name := range found {
		if !listed[name] {
			t.Errorf("%s is a guard but is not listed in guards", name)
		}
	}
	rules := funcs["TestGoRules"]
	if rules == nil {
		t.Fatal("TestGoRules is gone")
	}
	for _, g := range guards {
		// 摘掉调用点不会让别的用例变红：TestGoRules 只是在盘上少扫一条规矩。
		if !callsFunc(rules, g.check) {
			t.Errorf("TestGoRules does not call %s", g.check)
		}
		// 适配器换了指向，catchCases 里那一批用例考的就是别的守卫了。
		alias := funcs[g.alias]
		if alias == nil {
			t.Errorf("%s (adapter for %s) is not a top-level func", g.alias, g.check)
		} else if !callsFunc(alias, g.check) {
			t.Errorf("%s does not call %s", g.alias, g.check)
		}
	}
}

// callsFunc reports whether the function's body calls the named function directly.
func callsFunc(fn *ast.FuncDecl, name string) bool {
	if fn.Body == nil {
		return false
	}
	hit := false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		// 先断定是 CallExpr 再读 Fun：n 是别的节点时 call 为空，取 call.Fun 就 panic。
		if call, ok := n.(*ast.CallExpr); ok {
			if ident, isID := call.Fun.(*ast.Ident); isID && ident.Name == name {
				hit = true
			}
		}
		return true
	})
	return hit
}

// ruleName 从用例里的函数指针反推适配器名，免得给一百多条用例各加一个字符串字段：
// 顶层函数给的是 archtest.comments，imports(dir) 那种闭包给的是 archtest.imports.func1，
// 都要截到末段那个名字。方法值会带 -fm 后缀，本表的 rule 全是函数，留着只为不误导。
func ruleName(fn any) string {
	name := runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name()
	name = strings.TrimSuffix(name, "-fm")
	if i := strings.Index(name, ".func"); i >= 0 {
		name = name[:i]
	}
	return name[strings.LastIndex(name, ".")+1:]
}

// TestRunPatternBites 证明筛选条件拼错时是红的：go test 遇到「一条用例都没跑上」只
// 打印一句 warning，退码仍是 0，于是 -run=^TestRulesCatch$/^拼错的名字$ 看着像通过。
// 表里的用例都走 t.Run 并数着跑了几条，所以不存在的名字会让子进程失败在这里。
func TestRunPatternBites(t *testing.T) {
	for _, tc := range []struct {
		pick, want string
		fails      bool
	}{
		{"^TestRulesCatch$/^same_tier$", "--- PASS: TestRulesCatch/same_tier", false},
		{"^TestRulesCatch$/^uitest_from_a_test$", "--- PASS: TestRulesCatch/uitest_from_a_test", false},
		{"^TestRulesCatch$/^no_such_case$", "ran no case", true},
		{"^TestSetChangedSnapshot$/^counter$", "--- PASS: TestSetChangedSnapshot/counter", false},
		{"^TestSetChangedSnapshot$/^no_such_case$", "ran no case", true},
		// 整条测试的名字拼错时子进程仍是 0 退码——go test 只印一句 warning。这正是
		// 上面两条要靠表自己数 ran 的原因，钉在这里是免得下一个人以为筛选是安全的。
		{"^TestNoSuchTest$/", "no tests to run", false},
	} {
		out, err := exec.Command(os.Args[0], "-test.v", "-test.run="+tc.pick).CombinedOutput()
		got := string(out)
		if (err != nil) != tc.fails || !strings.Contains(got, tc.want) {
			t.Errorf("-run %s: err %v, want %q in:\n%s", tc.pick, err, tc.want, got)
		}
	}
}

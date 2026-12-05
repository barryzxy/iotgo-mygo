package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// faceWiring 是「工具条脸等高」契约的几个已知消费点：它们把纵向内衬交给
// theme.ControlPadY（Space 倍数），而非各写各的裸数。faces_test 只能验「结果等高」，
// 验不了「用的是不是同一个源」——有人把某件换回 t.Space(1.5)（值恰好相等）仍会绿，
// 但单一权威就此断掉。这条正向扫描守接线本身：这几个文件一旦不再引用 ControlPadY，
// 直接失败并指名道姓。
var faceWiring = []string{
	"button/helpers.go",   // 文字脸基底
	"input/text_input.go", // 输入框触发脸
	"choice/popup.go",     // 下拉触发脸
}

func TestFaceConsumersUseControlPadToken(t *testing.T) {
	for _, rel := range faceWiring {
		data, err := os.ReadFile(filepath.ToSlash(root + "/" + rel))
		if err != nil {
			t.Errorf("read %s: %v", rel, err)
			continue
		}
		if !strings.Contains(string(data), "theme.ControlPadY") {
			t.Errorf("%s 不再引用 theme.ControlPadY：工具条脸的纵向内衬须走 token，勿换回裸 t.Space", rel)
		}
	}
}

// faceOnlyPkgs 是「只有工具条脸、没有下拉/列表 option 行」的纯控件包：这些包里
// .Padding 的纵向值若手抄成 ControlPadY 的档值 t.Space(1.5)，几乎只可能是把某个
// 脸的内衬写死了。故可安全地做全量负向扫描——新写个脸手抄 1.5 也会被抓。
//
// choice 包不在此列（实测有 12 处 .Padding(t.Space(1.5),…)）：它们是下拉里的
// option 行，1.5 是列表行密度而非脸高，tie 到 ControlPadY 是错误耦合；choice 的
// 触发脸改由上面的正向按文件守卫 + faces_test 跨密度等高兜住。
var faceOnlyPkgs = map[string]bool{"button": true, "input": true, "components": true}

// TestFacePackagesNoRetypedPadYStep 负向守卫：纯控件包里不得把纵向内衬手抄成
// theme.ControlPadY 的档值 t.Space(1.5)，须直接调用 theme.ControlPadY(c)。
// ControlPadY 若换档（如改成 2），手抄点会静默脱钩，正是「多处各写各的」漂移源。
func TestFacePackagesNoRetypedPadYStep(t *testing.T) {
	fset := token.NewFileSet()
	walk(t, func(rel string, src []byte) {
		dir := filepath.ToSlash(filepath.Dir(rel))
		if !faceOnlyPkgs[dir] || !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return
		}
		f, err := parser.ParseFile(fset, rel, src, 0)
		if err != nil {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Padding" {
				return true
			}
			if isPadYStepLiteral(call.Args[0]) {
				pos := fset.Position(call.Pos())
				t.Errorf("%s:%d .Padding 纵向首参手抄成 Space(1.5)，应改用 theme.ControlPadY(c)", rel, pos.Line)
			}
			return true
		})
	})
}

// isPadYStepLiteral 判断表达式是否把 ControlPadY 的档值写死：即对名为 Space 的
// 方法的调用，且实参里出现浮点字面量 1.5。这样 t.Space(1.5)（单参）与
// theme.Space(c, 1.5)（c + 档值）两种前缀都能覆盖，因为它们都调 Space、都带 1.5。
// theme.ControlPadY(c) 的被调名是 ControlPadY 而非 Space，不匹配，故走 token 的
// 写法不会被误判。
func isPadYStepLiteral(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || fn.Sel.Name != "Space" {
		return false
	}
	for _, a := range call.Args {
		if lit, ok := a.(*ast.BasicLit); ok && lit.Value == "1.5" {
			return true
		}
	}
	return false
}

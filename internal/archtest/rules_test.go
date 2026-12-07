// Package archtest checks the project's import and file rules.
package archtest

import (
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"
	"unicode"
)

const module = "github.com/barryzxy/iotgo-mygo"

var tiers = map[string]int{"sound": 0, "icon": 0, "brand": 0, "flag": 0, "kit": 1, "series": 1, "ansi": 1, "flow": 1, "tonal": 1, "fuzzy": 1, "formula": 1, "mdstream": 1, "tileproj": 1, "hotkey": 1, "packager": 1, "gallery": 6, "cmd/gallery": 7}

// ours 是本仓自研、不是从 CrychicUI 搬来的目录：theme 是它没有的强调色引擎，
// icons/lucide 是内置图标数据，examples 是 demo 宿主，tools/demogen 是给它生成
// 数据的工具，internal/archtest 是校验器自身。components 收留上游没有对应物的
// 二维码与快捷键件，也承载宿主聚合件（下拉的宽度档、两次点击的高危确认），
// 所以它在 tiers 里是第 5 层而不是第 2 层——需要向下 import 各叶子类目。
// 这些目录沿用本仓的注释与文件组织习惯，不受它的注释与签名规则
// 约束，仍然要满足分层要求。
// smithchart 同例：它是本仓自研的仪表件，CrychicUI 没有对应物，公开面是阻抗
// 几何而非组件——FromZ、RimTicks、FormatZ 这些顶层函数返回的是 Gamma、[]RimMark
// 和字符串，按签名规则必判红；圈层数学按 grid.go、rim.go 这样一族一文件组织，
// 也不是一文件一导出件。
var ours = map[string]bool{".": true, "theme": true, "icons": true, "icons/lucide": true,
	"internal": true, "internal/archtest": true, "components": true, "examples": true,
	"examples/demo": true, "tools/demogen": true, "tools/genshots": true, "packager": true,
	"shell": true, "smithchart": true}

func init() {
	for p, t := range map[string]int{".": 0, "theme": 0, "icons": 0, "icons/lucide": 0,
		// components 是宿主聚合层：它要把 choice.Select、navigation.TabBar、
		// overlay.Modal 这些类目件组合成应用顺手的样子，所以必须在它们之下。
		// examples 是演示宿主：它要能调库内任何一层（包括 shell），所以站在 7。
		"components": 5, "examples": 7, "examples/demo": 7, "tools": 6, "tools/demogen": 6, "tools/genshots": 6,
		// shell 是一扇窗口的壳：它要装主题、摆 header、画窗口按钮、放 toast，
		// 所以站在类目包之上，向下 import 任何类目包；examples 宿主在它之上。
		"shell": 6} {
		tiers[p] = t
	}
	for t, pkgs := range map[int]string{
		2: "layout typography button display",
		3: "input choice feedback motion fx",
		4: "form datetime color navigation overlay data chart media diagram smithchart",
		5: "chat agent code files shop finance dashboard schedule project mail social account devtools game " +
			"learn health home marketing content desktop geo",
	} {
		for _, p := range strings.Fields(pkgs) {
			tiers[p] = t
		}
	}
}

func isCategory(dir string) bool { t, ok := tiers[dir]; return ok && t >= 2 && t <= 5 }

// checkImports enforces downward imports between module packages.
func checkImports(dir string, f *ast.File) []string {
	from, ok := tiers[dir]
	if !ok {
		return []string{fmt.Sprintf("%s: package not in a tier", dir)}
	}
	var bad []string
	for _, im := range f.Imports {
		p, _ := strconv.Unquote(im.Path.Value)
		if p == "github.com/egoist/mygo/audio" && dir != "sound" {
			bad = append(bad, fmt.Sprintf("%s imports audio; play through sound", dir))
		}
		rel, ok := strings.CutPrefix(p, module+"/")
		if !ok {
			continue
		}
		to, known := tiers[rel]
		if !known || to >= from {
			bad = append(bad, fmt.Sprintf("%s (tier %d) imports %s", dir, from, rel))
		}
	}
	return bad
}

// checkComments keeps migrated-component comments readable: each // line
// holds at most fifteen words, and a doc comment may wrap across several such
// lines. Only // line comments are allowed, so a block /* */ that spans
// physical lines is rejected (Go doc comments must be // anyway).
func checkComments(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	for _, g := range f.Comments {
		for _, c := range g.List {
			if strings.HasPrefix(c.Text, "//go:") {
				continue
			}
			at := fset.Position(c.Pos())
			body := strings.TrimPrefix(strings.TrimPrefix(c.Text, "//"), "/*")
			if strings.Contains(c.Text, "\n") {
				bad = append(bad, fmt.Sprintf("%s: use // lines, not a block comment", at))
			}
			// 缩进行是文档注释里的代码块（`Usage:` 段就长这样）：代码不是散文，十五个
			// 词的上限对它没有意义，一行参数列表就能数出二十个 token。
			if strings.HasPrefix(body, "\t") {
				continue
			}
			if n := len(strings.Fields(strings.TrimSuffix(body, "*/"))); n > 15 {
				bad = append(bad, fmt.Sprintf("%s: comment has %d words", at, n))
			}
		}
	}
	return bad
}

// checkKeying 守住 v0.11.1 的身份规矩：key 在构造之前用 Context.Key 绑定，
// 而不是构造之后再调 Element.Key。原生注释写明后置那次晚于控件读自己的状态，
// 在应用里记警告、在 Tester 里 panic，所以旧写法是会坏的，不是风格问题。
// 判定只看接收者：c.Key(...) 的接收者是 Context，而任何 X(...)...Key(...) 的
// 接收者总是一次调用的结果，也就是已经建好的元素。链式再多层也落回同一个根。
func checkKeying(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Key" {
			return true
		}
		if _, built := sel.X.(*ast.CallExpr); built {
			bad = append(bad, fmt.Sprintf("%s: key set after construction, pass c.Key(...) to the constructor",
				fset.Position(call.Pos())))
		}
		return true
	})
	return bad
}

// checkAxes 守住「一个组件只有一根外观轴」：一个文件里最多一个导出的
// XxxVariant / XxxSize 枚举。尺寸本来由 theme 缩放（Space / Rem / ControlPad），
// 组件再造一根 Size 轴，宿主要就得同时回答「按钮多大」和「主题多密」两个问题，
// 而这两个答案会打架——工具条里的按钮于是永远对不齐。
//
// 后缀只认这两个，不是嫌多：本库里的 Kind / Mode / Level 是领域数据（AuditKind、
// LogLevel、SensorKind），不是外观轴。换个名字再开一根外观轴也绕过了这里，但评审
// 看得见——规矩是把默认做法钉住，不是把人心算尽。
func checkAxes(fset *token.FileSet, f *ast.File) []string {
	var axes []string
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, s := range gen.Specs {
			ts, ok := s.(*ast.TypeSpec)
			if !ok || !ts.Name.IsExported() || ts.Assign.IsValid() {
				continue
			}
			if n := ts.Name.Name; !strings.HasSuffix(n, "Variant") && !strings.HasSuffix(n, "Size") {
				continue
			}
			axes = append(axes, fmt.Sprintf("%s (%s)", ts.Name.Name, fset.Position(ts.Name.Pos())))
		}
	}
	if len(axes) <= 1 {
		return nil
	}
	return []string{fmt.Sprintf("one appearance axis per component, found %s", strings.Join(axes, ", "))}
}

// checkThemeInstall 守住「视图不装主题」：类目包里不许调 SetTheme。装主题是宿主
// （shell 的窗口框 / 应用根视图）每帧开头干的事，组件调一次就会把用户选的强调色与
// 明暗盖掉，而且盖得很安静：画面照常出，下一帧又被 shell 改回来，症状是「偶发的颜色不对」。
func checkThemeInstall(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "SetTheme" {
			bad = append(bad, fmt.Sprintf("%s: views must not install a theme, the host does it per frame",
				fset.Position(call.Pos())))
		}
		return true
	})
	return bad
}

// checkComponents enforces one component per file and its signature.
func checkComponents(file string, f *ast.File) []string {
	var bad []string
	var names []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !fn.Name.IsExported() {
			continue
		}
		names = append(names, fn.Name.Name)
		if err := signature(fn); err != "" {
			bad = append(bad, fmt.Sprintf("%s: %s %s", file, fn.Name.Name, err))
		}
	}
	switch {
	case len(names) > 1:
		bad = append(bad, fmt.Sprintf("%s: %d components %v", file, len(names), names))
	case len(names) == 1 && path.Base(file) != snake(names[0])+".go":
		bad = append(bad, fmt.Sprintf("%s: holds %s, want %s.go", file, names[0], snake(names[0])))
	}
	return bad
}

func signature(fn *ast.FuncDecl) string {
	name, ps := fn.Name.Name, fn.Type.Params.List
	if len(ps) == 0 || typeString(ps[0].Type) != "*ui.Context" || len(ps[0].Names) != 1 ||
		ps[0].Names[0].Name != "c" {
		return "must take c *ui.Context first"
	}
	last := ps[len(ps)-1]
	contentLast := typeString(last.Type) == "func()" && len(last.Names) == 1
	for i, p := range ps {
		ts := typeString(p.Type)
		if _, ok := p.Type.(*ast.Ellipsis); ok {
			return "must not be variadic"
		}
		if strings.HasSuffix(ts, "Options") && (ts != name+"Options" || i != len(ps)-1 && !(i == len(ps)-2 && contentLast) ||
			len(p.Names) > 1) {
			return "options must be a final " + name + "Options"
		}
	}
	rs := fn.Type.Results
	if rs == nil || rs.NumFields() == 0 {
		return "must return ui.Element"
	}
	for _, r := range rs.List {
		if typeString(r.Type) != "ui.Element" {
			return "must return only ui.Element results"
		}
	}
	if rs.NumFields() > 1 && (len(rs.List[0].Names) == 0 || rs.List[0].Names[0].Name != "root") {
		return "several results must be named, root first"
	}
	return ""
}

func typeString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.FuncType:
		if t.Params.NumFields() == 0 && t.Results.NumFields() == 0 {
			return "func()"
		}
	}
	return fmt.Sprintf("%T", e)
}

// snake turns KPIGrid into kpi_grid.
func snake(s string) string {
	r := []rune(s)
	var b strings.Builder
	for i, c := range r {
		if i > 0 && unicode.IsUpper(c) {
			prev := r[i-1]
			endsAcronym := unicode.IsUpper(prev) && i+1 < len(r) && unicode.IsLower(r[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || endsAcronym {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return b.String()
}

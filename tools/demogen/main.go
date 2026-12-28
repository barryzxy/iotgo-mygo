// Command demogen 扫描本仓的组件包，产出 examples/demo 用的两份数据。
//
//	# 目录文件（签名与说明，供「目录」页搜索与展示）
//	go run ./tools/demogen -catalog examples/demo/catalog.txt
//	# 注册表（可反射调用的组件表，供「示例」页自动渲染）
//	go run ./tools/demogen -registry examples/demo/registry_gen.go
//	# 对外 API 文档（每包一个 markdown，供 docs/api 站点）
//	go run ./tools/demogen -api docs/api
//
// 为什么要生成而不是手写：库里有一千五百多个导出组件，手写示例卡片既写不完也
// 维护不住。demo 于是分成两层——注册表让任意组件都能被自动调用渲染，目录文件让
// 任意组件的签名与文档都能被查出来，两边都跟着源码走，漏不掉。
//
// catalog.txt 用制表符分隔，一行一条：
//
//	C	包	组件名	参数	说明	除 c 之外第一个参数的类型
//	F	包	函数名	参数→结果	说明	结果类型
//	T	包	类型名	字段	说明
//	K	包	常量名	类型	说明
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// module 是本仓模块路径，生成注册表时用来拼 import。
const module = "github.com/barryzxy/iotgo-mygo"

// skip 是不进目录的顶层目录：校验器、示例自身与生成器。
// uitest 也在其列：它是测试助手而不是组件——catalog 与 registry 会被 examples/demo
// 的**非测试**文件 import（registry_gen.go 逐包拼 import），把一个拖着 testing 的包
// 塞进去，等于让 demo 二进制依赖 testing，demo 也会给它渲染出一张点开没反应的卡片。
// 它的接口面由 go doc 与包注释讲，宿主从源码读。
var skip = map[string]bool{
	"internal": true, "examples": true, "tools": true, "uitest": true,
	"node_modules": true, "dist": true, "build": true, "tmp": true,
}

// sym 是一条导出符号；params 与 ret 只给注册表用，catalog 里合成在 detail。
// usage 也只给 -api 用：目录文件一行一条，塞不进多行示例。
// tps 是泛型件的类型参数表（带方括号，非泛型为空），detail 与 API 签名都要拼上它，
// 否则读者看到的参数表里全是认不出从哪来的 Item、V。generic 只为注册表而记：
// 反射拿不到泛型函数的值，那一批得另列一张表。
type sym struct {
	kind, pkg, name, detail, doc, tail, params, ret, usage, tps string
	generic                                                     bool
}

func main() {
	catalog := flag.String("catalog", "", "写出目录文件（制表符分隔）")
	registry := flag.String("registry", "", "写出组件注册表 Go 文件")
	flag.Parse()
	if *catalog == "" && *registry == "" && *apiDir == "" {
		log.Fatal("demogen: 需要 -catalog、-registry 或 -api")
	}
	syms := collect()
	if *catalog != "" {
		writeCatalog(*catalog, syms)
	}
	if *registry != "" {
		writeRegistry(*registry, syms)
	}
	if *apiDir != "" {
		writeAPI(*apiDir, syms)
	}
}

// collect 遍历各包源文件，抽出导出符号。
func collect() []sym {
	var syms []sym
	err := filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(".", p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			name := d.Name()
			if rel != "." && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || skip[name]) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		syms = append(syms, scan(rel)...)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	sort.Slice(syms, func(i, j int) bool {
		a, b := syms[i], syms[j]
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		if a.pkg != b.pkg {
			return a.pkg < b.pkg
		}
		return a.name < b.name
	})
	return syms
}

// scan 解析一个源文件，返回它贡献的符号。
func scan(rel string) []sym {
	src, err := os.ReadFile(rel)
	if err != nil {
		log.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
	if err != nil {
		log.Printf("demogen: %s: %v", rel, err)
		return nil
	}
	pkg := filepath.ToSlash(filepath.Dir(rel))
	if pkg == "." {
		pkg = f.Name.Name
	}
	var syms []sym
	for _, d := range f.Decls {
		switch decl := d.(type) {
		case *ast.FuncDecl:
			if decl.Recv != nil || !decl.Name.IsExported() {
				continue
			}
			ps, ret := paramsOf(decl)
			s := sym{
				kind: funcKind(decl), pkg: pkg, name: decl.Name.Name,
				params: strings.Join(ps, "; "), ret: ret, doc: docOf(decl.Doc),
				// 泛型件照收：目录页与 docs/api 要说清它的签名，缺了这一段等于文档里没有这件。
				// 它进不了注册表，切分在 registrySyms。
				tps:     typeParamsOf(decl),
				generic: decl.Type.TypeParams != nil,
			}
			s.usage = noteUsage(decl.Doc, rel, decl.Name.Name)
			s.detail, s.tail = s.params, firstParam(decl)
			if s.kind == "F" {
				s.detail, s.tail = strings.Join(append(ps, "→ "+ret), "; "), ret
			}
			if s.tps != "" {
				s.detail = s.tps + " " + s.detail
			}
			syms = append(syms, s)
		case *ast.GenDecl:
			syms = append(syms, genSyms(decl, pkg, rel)...)
		}
	}
	return syms
}

// typeParamsOf 渲染泛型件的类型参数表（`[Item any, Key comparable]`，不带尾随空格）。
// 目录页与 API 文档要靠这一段说清「这条得实例化才能调」；非泛型回空串，
// 于是拼出来的签名与从前逐字节相同，不会为一次性多出一整篇 diff。
func typeParamsOf(fn *ast.FuncDecl) string {
	tp := fn.Type.TypeParams
	if tp == nil || len(tp.List) == 0 {
		return ""
	}
	var out []string
	for _, p := range tp.List {
		names := make([]string, len(p.Names))
		for i, n := range p.Names {
			names[i] = n.Name
		}
		out = append(out, strings.Join(names, " ")+" "+typeString(p.Type))
	}
	return "[" + strings.Join(out, ", ") + "]"
}

// funcKind 区分组件与普通的导出函数。1.0 的组件不再收窗口上下文，认不出「首参 c」
// 了；它的身份改为返回值：跑一次、交回一个元素（原生件也交出 *ui.SplitElement 这样
// 的具体元素句柄）。返回别的都算普通函数，demo 用不同的造参与调用策略对待两者。
func funcKind(fn *ast.FuncDecl) string {
	if rs := fn.Type.Results; rs != nil && rs.NumFields() > 0 {
		for _, r := range rs.List {
			if !isElementType(typeString(r.Type)) {
				return "F"
			}
		}
		return "C"
	}
	return "F"
}

// isElementType 认 ui.Element 接口与 *ui.XxxElement 这类原生元素句柄。
func isElementType(ts string) bool {
	return ts == "ui.Element" || strings.HasPrefix(ts, "*ui.") && strings.HasSuffix(ts, "Element")
}

// firstParam 是组件的第一个参数类型，demo 据此判断能否零状态调用。
func firstParam(fn *ast.FuncDecl) string {
	ps := fn.Type.Params.List
	if len(ps) == 0 {
		return ""
	}
	return typeString(ps[0].Type)
}

// paramsOf 渲染参数表（名字 + 类型）与结果类型，供注册表与目录共用。
//
// 一个参数一行，不把同类型的相邻参数合成「label, iconName string」：demo 的反射
// 造参按参数下标取提示词，合成写法会让下标与名字错位，图标名被当成标题用。
func paramsOf(fn *ast.FuncDecl) (ps []string, ret string) {
	for _, p := range fn.Type.Params.List {
		if len(p.Names) == 0 {
			// 无名字参数（少见）也要占一行，否则后面的下标全偏。
			ps = append(ps, "arg "+typeString(p.Type))
			continue
		}
		for _, n := range p.Names {
			ps = append(ps, n.Name+" "+typeString(p.Type))
		}
	}
	if rs := fn.Type.Results; rs != nil {
		var out []string
		for _, r := range rs.List {
			out = append(out, typeString(r.Type))
		}
		ret = strings.Join(out, ", ")
	}
	return ps, ret
}

// genSyms 收录导出的类型与常量，让 demo 能解释参数类型从哪来。
func genSyms(decl *ast.GenDecl, pkg, rel string) []sym {
	var syms []sym
	for _, sp := range decl.Specs {
		switch s := sp.(type) {
		case *ast.TypeSpec:
			if !s.Name.IsExported() {
				continue
			}
			usage := noteUsage(s.Doc, rel, s.Name.Name)
			st, ok := s.Type.(*ast.StructType)
			if !ok {
				syms = append(syms, sym{kind: "T", pkg: pkg, name: s.Name.Name,
					detail: typeString(s.Type), doc: docOf(s.Doc), usage: usage})
				continue
			}
			var fields []string
			for _, fl := range st.Fields.List {
				names := make([]string, len(fl.Names))
				for i, n := range fl.Names {
					names[i] = n.Name
				}
				// 字段注释是 Options 唯一说清默认值的地方，一并进目录。
				field := strings.Join(names, ", ") + " " + typeString(fl.Type)
				if d := docOf(fl.Doc); d != "" {
					field += " (" + d + ")"
				}
				fields = append(fields, field)
			}
			syms = append(syms, sym{kind: "T", pkg: pkg, name: s.Name.Name,
				detail: strings.Join(fields, "; "), doc: docOf(s.Doc), usage: usage})
		case *ast.ValueSpec:
			if decl.Tok != token.CONST {
				continue
			}
			typ := ""
			if s.Type != nil {
				typ = typeString(s.Type)
			}
			for _, n := range s.Names {
				if !n.IsExported() {
					continue
				}
				syms = append(syms, sym{kind: "K", pkg: pkg, name: n.Name,
					detail: typ, doc: docOf(s.Doc)})
			}
		}
	}
	return syms
}

// writeCatalog 输出制表符分隔的目录文件。
func writeCatalog(path string, syms []sym) {
	f := create(path)
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	n := 0
	for _, s := range syms {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", s.kind, s.pkg, s.name, flat(s.detail), flat(s.doc), flat(s.tail))
		n++
	}
	fmt.Printf("catalog: %d rows -> %s\n", n, path)
}

func create(path string) *os.File {
	if dir := filepath.Dir(path); dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			log.Fatal(err)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	return f
}

// typeString 把类型表达式压成一行可读文本，覆盖组件签名里出现的形态。
func typeString(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.ArrayType:
		if t.Len == nil {
			return "[]" + typeString(t.Elt)
		}
		return "[" + typeString(t.Len) + "]" + typeString(t.Elt)
	case *ast.MapType:
		return "map[" + typeString(t.Key) + "]" + typeString(t.Value)
	case *ast.Ellipsis:
		return "..." + typeString(t.Elt)
	case *ast.InterfaceType:
		return "interface{}"
	case *ast.StructType:
		return "struct{}"
	case *ast.ChanType:
		return "chan " + typeString(t.Value)
	case *ast.IndexExpr:
		return typeString(t.X) + "[" + typeString(t.Index) + "]"
	case *ast.IndexListExpr:
		var args []string
		for _, a := range t.Indices {
			args = append(args, typeString(a))
		}
		return typeString(t.X) + "[" + strings.Join(args, ", ") + "]"
	case *ast.FuncType:
		var ps []string
		if t.Params != nil {
			for _, p := range t.Params.List {
				names := make([]string, len(p.Names))
				for i, n := range p.Names {
					names[i] = n.Name
				}
				ps = append(ps, strings.Join(names, " ")+" "+typeString(p.Type))
			}
		}
		var rs []string
		if t.Results != nil {
			for _, r := range t.Results.List {
				rs = append(rs, typeString(r.Type))
			}
		}
		out := "func(" + strings.Join(ps, ", ") + ")"
		if len(rs) == 1 {
			out += " " + rs[0]
		} else if len(rs) > 1 {
			out += " (" + strings.Join(rs, ", ") + ")"
		}
		return out
	case *ast.BasicLit:
		return t.Value
	}
	return "?"
}

// docOf 取文档注释第一行；无注释回空串。
func docOf(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	for _, line := range strings.Split(doc.Text(), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "go:") {
			return line
		}
	}
	return ""
}

// flat 去掉制表符与换行，保证一行一条。
func flat(s string) string {
	return strings.NewReplacer("\t", " ", "\n", " ", "\r", " ").Replace(s)
}

// usageMark 是文档注释里示例段的标题行。选这个词而不是 Go 惯例的「Example:」，因为
// go vet 认为 Example: 后面该是一整段可编译的测试代码，而这里只是一段用法片段。
const usageMark = "Usage:"

// noteUsage 取文档注释里 `Usage:` 之后那段 tab 缩进的代码，去缩进后交给 -api 渲染成
// 围栏。缩进是 Go 文档注释里标代码块的原生写法，`go doc` 与生成页看到的是同一段。
// 常量不配示例（它的用法就是它的值），所以只有件与类型调这里。
//
// 写了 `Usage:` 却没跟缩进行是会被静默吐掉的，那等于文档少一段而没人知道，所以这种
// 写法在这里喊一声。返回空串且无声，就是「根本没写 Usage 段」，生成结果与从前一致。
func noteUsage(doc *ast.CommentGroup, rel, name string) string {
	if doc == nil {
		return ""
	}
	var out []string
	in, marked := false, false
	for _, cm := range doc.List {
		body := strings.TrimPrefix(cm.Text, "//")
		switch {
		case !in:
			if strings.TrimSpace(body) == usageMark {
				in, marked = true, true
			}
		case strings.HasPrefix(body, "\t"):
			out = append(out, strings.TrimPrefix(body, "\t"))
		case len(out) > 0:
			// 示例之后不管是空行还是正文，段就到此为止。
			return strings.Join(out, "\n")
		case strings.TrimSpace(body) == "":
			// `Usage:` 与代码之间那个空行，不是段的结束。
		default:
			in = false // 正文抢先了：继续找下一个 `Usage:`，别把散文当代码收。
		}
	}
	if len(out) > 0 {
		return strings.Join(out, "\n")
	}
	if marked {
		log.Printf("demogen: %s: %s 写了 %s 却没有缩进代码，生成页不会出示例", rel, name, usageMark)
	}
	return ""
}

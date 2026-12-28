package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"
)

// parseFuncs 把一段源码里的函数声明按名字收起来，供下面两条测试直接拿到 *ast.FuncDecl。
func parseFuncs(t *testing.T, src string) map[string]*ast.FuncDecl {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*ast.FuncDecl{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok {
			out[fn.Name.Name] = fn
		}
	}
	return out
}

// TestTypeParamsOf 断言泛型件的类型参数被渲成一串方括号、非泛型回空串：少了这一段，
// 目录页与 docs/api 里的签名会剩下一堆认不出从哪来的 Item、V，读者照抄还编译不过。
func TestTypeParamsOf(t *testing.T) {
	const src = "package data\n" +
		"func Plain(label string) {}\n" +
		"func Tree[Item any, Key comparable, V ui.ListValue[Item]](label string, roots V) {}\n"
	fns := parseFuncs(t, src)
	if got := typeParamsOf(fns["Plain"]); got != "" {
		t.Errorf("非泛型回了指类型参数：%q", got)
	}
	want := "[Item any, Key comparable, V ui.ListValue[Item]]"
	if got := typeParamsOf(fns["Tree"]); got != want {
		t.Errorf("类型参数=%q，想要 %q", got, want)
	}
}

// TestRegistrySymsSplitsGenerics 断言注册表那份切分：泛型件进 generics 而不进 comps，
// 因为生成不出函数引用（写进 comps 会让 registry_gen.go 编译不过）；而它必须在
// generics 里挂号，否则 demo 的 inRegistry 会把它的手写示例判成拼错的键。
// 类型与常量两边都不该出现——它们不是可调用件。
func TestRegistrySymsSplitsGenerics(t *testing.T) {
	fns, gens := registrySyms([]sym{
		{kind: "C", pkg: "button", name: "Button"},
		{kind: "C", pkg: "data", name: "TreeGrid", generic: true},
		{kind: "F", pkg: "kit", name: "MirrorPtr", generic: true},
		{kind: "T", pkg: "data", name: "TreeGridOptions"},
		{kind: "K", pkg: "data", name: "TreeGridLoads"},
	})
	if len(fns) != 1 || fns[0].name != "Button" {
		t.Errorf("comps 收成了 %v", names(fns))
	}
	if len(gens) != 2 || gens[0].name != "TreeGrid" || gens[1].name != "MirrorPtr" {
		t.Errorf("generics 收成了 %v", names(gens))
	}
}

// names 把符号表里的键挨个列出来，红了直接看得到是哪几条进错了堆。
func names(syms []sym) []string {
	var out []string
	for _, s := range syms {
		out = append(out, s.pkg+"."+s.name)
	}
	return out
}

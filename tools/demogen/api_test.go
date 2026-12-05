package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
	"strings"
	"testing"
)

// TestAPIMarkdownStable 断言同一批符号渲染逐字节稳定，且分节按 组件/函数/类型/常量 走。
func TestAPIMarkdownStable(t *testing.T) {
	syms := []sym{
		{kind: "T", pkg: "form", name: "FieldOptions", detail: "Label string", doc: "字段配置"},
		{kind: "C", pkg: "form", name: "Field", params: "label string", doc: "画一个字段"},
		{kind: "F", pkg: "form", name: "Parse", params: "s string", ret: "error"},
		{kind: "K", pkg: "form", name: "Max", detail: "int"},
	}
	a := apiMarkdown("form", syms)
	b := apiMarkdown("form", syms)
	if a != b {
		t.Fatal("渲染不稳定")
	}
	order := []string{"## 组件", "## 函数", "## 类型", "## 常量"}
	last := -1
	for _, h := range order {
		i := strings.Index(a, h)
		if i < last {
			t.Fatalf("分节顺序错：%s 出现在上一节之前", h)
		}
		last = i
	}
	if !strings.Contains(a, "Field(c *ui.Context, label string)") {
		t.Errorf("组件签名缺 c 首参：%s", a)
	}
	if !strings.Contains(a, "Parse(s string) error") {
		t.Errorf("函数签名缺返回值：%s", a)
	}
	if !strings.Contains(a, "画一个字段") {
		t.Error("组件说明未渲染")
	}
}

// TestAPIMarkdownOmitsEmpty 断言没有的类别不留空标题。
func TestAPIMarkdownOmitsEmpty(t *testing.T) {
	only := []sym{{kind: "C", pkg: "x", name: "Button", params: "label string"}}
	got := apiMarkdown("x", only)
	if strings.Contains(got, "## 函数") || strings.Contains(got, "## 常量") {
		t.Errorf("出现了空分节：%s", got)
	}
}

// TestSlug 断言包路径变成扁平文件名。
func TestSlug(t *testing.T) {
	if got := slug("internal/app/ui"); got != "internal_app_ui" {
		t.Errorf("slug=%s", got)
	}
}

// TestNoteUsage 断言三件事：`Usage:` 后面的 tab 缩进行被抽出并去了缩进，没写该段的
// 件安静地回空串，写了标记却没跟代码的要吼一声——后者静默吐掉等于文档少一段而没人知道。
func TestNoteUsage(t *testing.T) {
	const src = "package button\n" +
		"// A 摘要。\n//\n// Usage:\n//\n//\tx := A(c)\n//\ty := 2\n//\n// 收尾说明。\nfunc A() {}\n\n" +
		"// B 没有示例。\nfunc B() {}\n\n" +
		"// C 写了标记却没缩进。\n//\n// Usage:\n//\n// 这是正文不是代码。\nfunc C() {}\n"
	f, err := parser.ParseFile(token.NewFileSet(), "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	logs := bytes.Buffer{}
	log.SetOutput(&logs)
	// SetOutput(nil) 会 panic（标准库把它当成调用方错），所以要显式还原成 os.Stderr。
	defer log.SetOutput(os.Stderr)
	got := map[string]string{}
	for _, d := range f.Decls {
		fn := d.(*ast.FuncDecl)
		got[fn.Name.Name] = noteUsage(fn.Doc, "x.go", fn.Name.Name)
	}
	if got["A"] != "x := A(c)\ny := 2" {
		t.Errorf("A 的示例=%q", got["A"])
	}
	if got["B"] != "" {
		t.Errorf("B 没写 Usage 却抽出=%q", got["B"])
	}
	if got["C"] != "" {
		t.Errorf("C 的正文被当成示例=%q", got["C"])
	}
	if out := logs.String(); !strings.Contains(out, "C") || strings.Contains(out, "A ") || strings.Contains(out, "B ") {
		t.Errorf("该吼的没吼或不该吼的吼了：%s", out)
	}
}

// TestAPIUsageFence 断言示例渲染成 ```go 围栏，没写示例的件不多一个围栏。
func TestAPIUsageFence(t *testing.T) {
	with := apiMarkdown("button", []sym{{kind: "C", pkg: "button", name: "Button",
		params: "label string", doc: "画按钮", usage: "button.Button(c, \"Save\")"}})
	if !strings.Contains(with, "```go\nbutton.Button(c, \"Save\")\n```\n") {
		t.Errorf("示例没渲染成围栏：%s", with)
	}
	if !strings.Contains(with, "画按钮") {
		t.Error("有示例时说明被顶掉了")
	}
	if without := apiMarkdown("button", []sym{{kind: "C", pkg: "button", name: "Button"}}); strings.Contains(without, "```") {
		t.Errorf("没写示例的件长出了围栏：%s", without)
	}
}

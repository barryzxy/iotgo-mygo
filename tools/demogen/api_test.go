package main

import (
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

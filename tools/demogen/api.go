package main

// api.go 给 demogen 加第三个输出口 -api：把同一份扫描结果渲染成对外 API
// 文档（每包一个 markdown）。之所以不另起一个扫描器——库里上千导出件，两处
// 解析早晚漂移，正是「文档和源码脱节」的老毛病；一个 scanner 三种出口，
// catalog/registry/文档永远同步。

import (
	"bufio"
	"flag"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// apiDir 是 -api 指定的输出目录；在 init 前注册，main 的 flag.Parse 才认它。
var apiDir = flag.String("api", "", "写出对外 API 文档目录（每包一个 markdown）")

// writeAPI 按包切分符号，逐包写 docs/api/<包>.md，并生成索引 README。
func writeAPI(dir string, syms []sym) {
	byPkg := map[string][]sym{}
	for _, s := range syms {
		byPkg[s.pkg] = append(byPkg[s.pkg], s)
	}
	pkgs := make([]string, 0, len(byPkg))
	for p := range byPkg {
		pkgs = append(pkgs, p)
	}
	sort.Strings(pkgs)
	var index []string
	for _, p := range pkgs {
		file := filepath.Join(dir, slug(p)+".md")
		f := create(file)
		w := bufio.NewWriter(f)
		fmt.Fprint(w, apiMarkdown(p, byPkg[p]))
		w.Flush()
		f.Close()
		index = append(index, fmt.Sprintf("- [%s](%s.md) · %d 个导出件", p, slug(p), len(byPkg[p])))
	}
	writeAPIIndex(dir, len(syms), index)
	fmt.Printf("api: %d packages, %d symbols -> %s\n", len(pkgs), len(syms), dir)
}

// apiMarkdown 把一个包的符号渲染成 markdown。分节顺序固定（组件/函数/类型/常量），
// 同节内按符号名排，生成结果对同一份源码逐字节稳定，diff 才干净。
func apiMarkdown(pkg string, syms []sym) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", pkg)
	b.WriteString("> 由 `go run ./tools/demogen -api docs/api` 生成，请勿手改。\n\n")
	for _, sec := range []struct{ kind, title string }{
		{"C", "组件"}, {"F", "函数"}, {"T", "类型"}, {"K", "常量"},
	} {
		group := filterKind(syms, sec.kind)
		if len(group) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", sec.title)
		for _, s := range group {
			fmt.Fprintf(&b, "### `%s`\n\n", apiSignature(sec.kind, s))
			if s.doc != "" {
				fmt.Fprintf(&b, "%s\n\n", s.doc)
			}
			// 示例取自源码注释里的 `Usage:` 段，所以文档与件永远同一次生成；没有写的
			// 件不占一行，生成页不会长出一堆空围栏。
			if s.usage != "" {
				fmt.Fprintf(&b, "```go\n%s\n```\n\n", s.usage)
			}
		}
	}
	return b.String()
}

// apiSignature 按符号种类拼一行签名：组件/函数带参数，类型带字段，常量带类型。
func apiSignature(kind string, s sym) string {
	switch kind {
	case "F", "C":
		// 1.0 之后组件与函数在文档里同形：都不收窗口上下文，签名就是「name(参数) 返回」。
		// 两种 kind 照旧分开收录，因为页面分节与 demo 的造参策略不同。
		// 泛型件把类型参数插在括号前，读起来就是它能编译的那一句；非泛型 tps 为空，签名不变。
		return s.name + s.tps + "(" + s.params + ") " + s.ret
	case "T":
		if s.detail == "" {
			return "type " + s.name
		}
		return "type " + s.name + " { " + s.detail + " }"
	default:
		return s.name + " " + s.detail
	}
}

// filterKind 取某一类符号，并按名字排序，保证渲染稳定。
func filterKind(syms []sym, kind string) []sym {
	var out []sym
	for _, s := range syms {
		if s.kind == kind {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out
}

// writeAPIIndex 写索引 README：一句说明加包列表。
func writeAPIIndex(dir string, total int, lines []string) {
	f := create(filepath.Join(dir, "README.md"))
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()
	fmt.Fprintf(w, "# API 文档\n\n> 共 %d 个导出件，按包分文件。生成命令见各页顶部。\n\n", total)
	for _, l := range lines {
		fmt.Fprintln(w, l)
	}
}

// slug 把包路径变成文件名：斜杠转下划线，避免 docs/api 里再套目录。
func slug(pkg string) string {
	return strings.ReplaceAll(pkg, "/", "_")
}

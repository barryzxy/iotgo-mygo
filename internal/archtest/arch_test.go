package archtest

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

const root = "../.."

// icon/svg、brand/svg、flag/svg 是内嵌素材目录（SVG 原样资产，非手写源码），
// 与生成物一样不受行数规则评判，故整棵跳过。
var skipDirs = map[string]bool{".git": true, "node_modules": true, "dist": true, "icon/svg": true,
	"brand/svg": true, "flag/svg": true, "tmp": true}

// exempt 是行数规则白名单：许可证文件装的是法律全文，六百多行是正常形态（本仓
// 当前没带 LICENSE，但补回来时不该被这条规则拦住）；icons_gen.go 由脚本
// 从 Lucide SVG 表生成，展开后必然超长（生成的锁文件同理）；demo 的两份数据同样是
// 生成物——一个符号一行，四十四包的导出件摊开就是几千行。
var exempt = map[string]bool{"go.sum": true, "package-lock.json": true, "LICENSE": true, "icons_gen.go": true,
	"registry_gen.go": true, "catalog.txt": true,
	// cn_names.go 同属 demo 的数据表：一个导出件一行，摊开就是上千行。
	"cn_names.go": true,
	// wasm_exec.js 由 web/build.mjs 从 GOROOT 原样拷来，同生成物，不受行数规则评判。
	"wasm_exec.js": true}

// walk 遍历本仓源文件；以 . 或 _ 开头的目录整棵跳过（.tmp 下的第三方参考副本不受本仓规则评判）。
func walk(t *testing.T, visit func(rel string, src []byte)) {
	t.Helper()
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if n := d.Name(); rel != "." && (strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_")) {
				return filepath.SkipDir
			}
			if skipDirs[rel] || skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		visit(rel, src)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestFileLength(t *testing.T) {
	walk(t, func(rel string, src []byte) {
		if exempt[filepath.Base(rel)] || !utf8.Valid(src) || bytes.IndexByte(src, 0) >= 0 {
			return
		}
		n := bytes.Count(src, []byte("\n"))
		if len(src) > 0 && src[len(src)-1] != '\n' {
			n++
		}
		if n >= 500 {
			t.Errorf("%s: %d lines, want under 500", rel, n)
		}
	})
}

func TestGoRules(t *testing.T) {
	fset, files := token.NewFileSet(), 0
	walk(t, func(rel string, src []byte) {
		if filepath.Ext(rel) != ".go" {
			return
		}
		files++
		f, err := parser.ParseFile(fset, rel, src, parser.ParseComments)
		if err != nil {
			t.Error(err)
			return
		}
		dir := filepath.ToSlash(filepath.Dir(rel))
		var bad []string
		// 注释风格与「一文件一组件」签名是 CrychicUI 自己的房内规矩，只约束搬来的
		// 包；本仓自研的 theme、icons、components 与 examples 见 archtest.ours。
		if !ours[dir] {
			bad = append(bad, checkComments(fset, f)...)
		}
		if dir != "internal/archtest" {
			bad = append(bad, checkImports(dir, f)...)
			// keying 是 MyGo 的规矩而非 Crychic 的房内规矩，所以不受 ours 豁免：
			// theme、shell、examples 这些自研目录一样会把元素建好之后再 .Key()。
			bad = append(bad, checkKeying(fset, f)...)
			if isCategory(dir) && !ours[dir] && !strings.HasSuffix(rel, "_test.go") {
				bad = append(bad, checkComponents(rel, f)...)
				// 外观轴与「视图不装主题」跟 keying 一样是库的立场，不是 Crychic 的房内
				// 规矩；它们同样只管类目包——theme 与 shell 本来就是装主题的地方，
				// 而 tier 1 之下没有外观件可管。
				bad = append(bad, checkAxes(fset, f)...)
				bad = append(bad, checkThemeInstall(fset, f)...)
				// 放置：探测器只管交到宿主手里那个根，历史债务由 gatePlacement 挡着，
				// 还清一处就得从册上划掉。
				bad = append(bad, gatePlacement(rel, checkPlacement(fset, f))...)
			}
		}
		for _, b := range bad {
			t.Error(b)
		}
	})
	if files == 0 {
		t.Fatal("no Go files found")
	}
}

func parse(t *testing.T, src string) (*token.FileSet, *ast.File) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	return fset, f
}

func TestRulesCatch(t *testing.T) {
	const head = "package button\nimport \"github.com/egoist/mygo/ui\"\n"
	cases := []struct {
		name, file, src string
		rule            func(*token.FileSet, *ast.File, string) []string
		want            int
	}{
		{"same tier", "", "package button\nimport _ \"" + module + "/display\"\n", imports("button"), 1},
		{"upward", "", "package button\nimport _ \"" + module + "/form\"\n", imports("button"), 1},
		{"unknown pkg", "", "package x\n", imports("x"), 1},
		{"downward", "", "package button\nimport _ \"" + module + "/kit\"\n", imports("button"), 0},
		{"audio outside sound", "", "package media\nimport _ \"github.com/egoist/mygo/audio\"\n", imports("media"), 1},
		{"audio in sound", "", "package sound\nimport _ \"github.com/egoist/mygo/audio\"\n", imports("sound"), 0},
		{"long comment", "", "package x\n// one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen\n", comments, 1},
		{"two lines ok", "", "package x\n// one\n// two\n", comments, 0},
		{"block", "", "package x\n/* one\ntwo */\n", comments, 1},
		{"directive", "", "package x\n// Files.\n//go:generate echo\n", comments, 0},
		// 代码块不计词数：Usage 段里一行长调用不能被当成啰嗦注释。
		{"indented code", "", "package x\n// Summary.\n//\n// Usage:\n//\n//\tone two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen\n", comments, 0},
		{"good", "button/icon_button.go", head + "func IconButton(c *ui.Context, o IconButtonOptions) ui.Element\n" +
			"type IconButtonOptions struct{}\n", components, 0},
		{"parts", "button/split.go", head + "func Split(c *ui.Context) (root, menu ui.Element)\n", components, 0},
		{"struct result", "button/split.go", head + "func Split(c *ui.Context) SplitResult\ntype SplitResult struct{}\n",
			components, 1},
		{"unnamed parts", "button/split.go", head + "func Split(c *ui.Context) (ui.Element, ui.Element)\n",
			components, 1},
		{"root not first", "button/split.go", head + "func Split(c *ui.Context) (menu, root ui.Element)\n",
			components, 1},
		{"two", "button/a.go", head + "func A(c *ui.Context) ui.Element\nfunc B(c *ui.Context) ui.Element\n",
			components, 1},
		{"file name", "button/b.go", head + "func KPIGrid(c *ui.Context) ui.Element\n", components, 1},
		{"no context", "button/a.go", head + "func A() ui.Element\n", components, 1},
		{"variadic", "button/a.go", head + "func A(c *ui.Context, o ...AOptions) ui.Element\n", components, 1},
		{"options not last", "button/a.go", head + "func A(c *ui.Context, o AOptions, n int) ui.Element\n",
			components, 1},
		{"returns", "button/a.go", head + "func A(c *ui.Context) int\n", components, 1},
		{"ctx name", "button/a.go", head + "func A(ctx *ui.Context) ui.Element\n", components, 1},
		{"content after options", "button/a.go", head + "func A(c *ui.Context, o AOptions, content func()) ui.Element\n",
			components, 0},
		{"two after options", "button/a.go", head + "func A(c *ui.Context, o AOptions, a, b func()) ui.Element\n",
			components, 1},
		{"grouped options", "button/a.go", head + "func A(c *ui.Context, x, y AOptions) ui.Element\n",
			components, 1},
		// 宿主聚合层在第 5 层：它能组合类目件，但不能与领域件平级互引。
		{"host downward", "", "package components\nimport _ \"" + module + "/form\"\n", imports("components"), 0},
		{"host same tier", "", "package components\nimport _ \"" + module + "/chat\"\n", imports("components"), 1},
		{"host upward", "", "package components\nimport _ \"" + module + "/desktop\"\n", imports("components"), 1},
		// smithchart 在 ours 里只免签名与注释规矩，分层照样要守：它是第 4 层的
		// 一个类目包，与 chart 平级、在领域件之下。
		{"smithchart downward", "", "package smithchart\nimport _ \"" + module + "/kit\"\n", imports("smithchart"), 0},
		{"smithchart same tier", "", "package smithchart\nimport _ \"" + module + "/chart\"\n", imports("smithchart"), 1},
		{"smithchart upward", "", "package smithchart\nimport _ \"" + module + "/chat\"\n", imports("smithchart"), 1},
		// keying：元素建好之后再 .Key() 是旧写法，控件已经读过自己的状态了。
		{"late key", "", head + "func A(c *ui.Context) ui.Element { return ui.Row(c).Key(1) }\n", keying, 1},
		{"late key after chain", "", head + "func A(c *ui.Context) ui.Element { return ui.Row(c).Gap(6).Key(1) }\n", keying, 1},
		{"early key", "", head + "func A(c *ui.Context) ui.Element { return ui.Row(c.Key(1)).Gap(6) }\n", keying, 0},
		// Tester 的 tt.Key 是发按键，不是身份绑定，接收者是 Ident 不是元素。
		{"tester key", "", head + "func A(tt *ui.Tester) { tt.Key(0, ui.KeyA) }\n", keying, 0},
		// 外观轴：一根可以，第二根（变体之外又造尺寸）不行；转口别名不算自己开了轴。
		{"one axis", "", head + "type ButtonVariant uint8\n", axes, 0},
		{"second axis", "", head + "type ButtonVariant uint8\ntype ButtonSize uint8\n", axes, 1},
		{"alias not an axis", "", head + "type HotkeyVariant = hotkey.Variant\n", axes, 0},
		{"domain kind", "", head + "type LogLevel uint8\n", axes, 0},
		// 视图装主题：类目包里不许，下一帧 shell 会盖回来，症状是偶发的颜色不对。
		{"view sets theme", "", head + "func A(c *ui.Context) { c.SetTheme(nil) }\n", themeInstall, 1},
		{"view reads theme", "", head + "func A(c *ui.Context) ui.Element { return ui.Box(c).Background(c.Theme().Surface) }\n", themeInstall, 0},
		// 放置：件根只许自报 Start（我是脸），Center/End 是替宿主定的版式。
		{"root claims center", "button/a.go", head + "func A(c *ui.Context) ui.Element { return ui.Row(c).AlignSelf(ui.Center) }\n", placement, 1},
		{"root claims end", "button/a.go", head + "func A(c *ui.Context) ui.Element { r := ui.Row(c).AlignSelf(ui.End); return r }\n", placement, 1},
		{"root claims after build", "button/a.go", head + "func A(c *ui.Context) ui.Element { r := ui.Row(c); r.AlignSelf(ui.End); return r }\n", placement, 1},
		{"root claims start", "button/a.go", head + "func A(c *ui.Context) ui.Element { return ui.Row(c).AlignSelf(ui.Start) }\n", placement, 0},
		// 件在自己的 Children 里居中是内部版式，不是抢宿主的放置权。
		{"inner claims center", "button/a.go", head + "func A(c *ui.Context) ui.Element { return ui.Row(c).Children(func() { ui.Box(c).AlignSelf(ui.Center) }) }\n", placement, 0},
		{"other element claims", "button/a.go", head + "func A(c *ui.Context) ui.Element { ui.Row(c).AlignSelf(ui.Center); return ui.Box(c) }\n", placement, 0},
	}
	for _, tc := range cases {
		fset, f := parse(t, tc.src)
		if got := tc.rule(fset, f, tc.file); len(got) != tc.want {
			t.Errorf("%s: %d findings %q, want %d", tc.name, len(got), got, tc.want)
		}
	}
}

func imports(dir string) func(*token.FileSet, *ast.File, string) []string {
	return func(_ *token.FileSet, f *ast.File, _ string) []string { return checkImports(dir, f) }
}

func comments(fset *token.FileSet, f *ast.File, _ string) []string { return checkComments(fset, f) }

func components(_ *token.FileSet, f *ast.File, file string) []string { return checkComponents(file, f) }

func keying(fset *token.FileSet, f *ast.File, _ string) []string { return checkKeying(fset, f) }

func axes(fset *token.FileSet, f *ast.File, _ string) []string { return checkAxes(fset, f) }

func themeInstall(fset *token.FileSet, f *ast.File, _ string) []string {
	return checkThemeInstall(fset, f)
}

func placement(fset *token.FileSet, f *ast.File, _ string) []string { return checkPlacement(fset, f) }

func TestSnake(t *testing.T) {
	for in, want := range map[string]string{"Stack": "stack", "KPIGrid": "kpi_grid", "Base64Tool": "base64_tool",
		"VDivider": "v_divider", "IDCard": "id_card", "PiPBox": "pi_p_box", "KPI": "kpi"} {
		if got := snake(in); got != want {
			t.Errorf("snake(%s) = %s, want %s", in, got, want)
		}
	}
}

package archtest

import (
	"bytes"
	"go/ast"
	"go/format"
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
// 当前没带 LICENSE，但补回来时不该被这条规则拦住）；demo 的两份数据同样是
// 生成物——一个符号一行，四十四包的导出件摊开就是几千行。
var exempt = map[string]bool{"go.sum": true, "package-lock.json": true, "LICENSE": true,
	"registry_gen.go": true, "catalog.txt": true,
	// cn_names.go 同属 demo 的数据表：一个导出件一行，摊开就是上千行。
	"cn_names.go": true,
	// CHANGELOG.md 是一条变更一行的台账，长度只随登记次数增长，与写法好坏无关。
	// 压在 500 行内的代价已经在历史上出现过：`62b9136d` 把它顶到 504 行让守卫红了一轮，
	// `61d618e5` 为了加四条把六段无关的老条目并成单行来腾地方——这条规则在这里既拦不
	// 住坏写法也护不住任何东西，只会逼人重排别人写过的段落。按基名放行不算漏：仓里再
	// 出现一个 CHANGELOG.md，它也只会是同一类台账。
	"CHANGELOG.md": true,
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

// sourceExt 是「算作仓库源文件」的扩展名集合。没有扩展名的文件（feedback/dummy
// 那样随手写下却没改名的 Go 草稿）与 .tmp-* 那样按 .gitignore 就该扔的探针输出，
// 都不受行数规则评判——规矩管的是要长期维护的代码，不是本地废料。
var sourceExt = map[string]bool{".go": true, ".md": true, ".js": true, ".mjs": true, ".ts": true,
	".css": true, ".html": true, ".json": true, ".txt": true, ".mod": true, ".sum": true,
	".yml": true, ".yaml": true, ".toml": true, ".sh": true, ".ps1": true, ".bat": true,
	".svg": true, ".sql": true, ".templ": true}

func isSource(rel string) bool {
	return !strings.HasPrefix(filepath.Base(rel), ".tmp-") &&
		(sourceExt[filepath.Ext(rel)] || exempt[filepath.Base(rel)])
}

// lengthDebt 是「已经超长、但超长与本次 1.0 迁移无关」的文件，逐个点名挂账。
// 它们都是在 1.0 之前就越过 500 行的既有技术债：smithchart 的三件按圈层数学一族
// 一文件组织（本就在 ours 里豁免签名规矩），seedtext 是 demo 的文案数据表。
// 记在这里而不是塞进 exempt：exempt 按文件基名放行，会顺手放过将来同名的新件；
// 欠的每一笔都要能被 grep 到、还完就能删一行。
var lengthDebt = map[string]bool{"smithchart/chart.go": true, "smithchart/draw.go": true,
	"smithchart/match.go": true, "examples/demo/seedtext.go": true,
	// mdpdf 是一个 PDF 写出器的完整正文：页面对象、字体、内容流都挤在一族里，
	// 拆开会为了「文件短」而把一段协议写在两个地方。超长与 1.0 迁移无关。
	"notes/mdpdf.go": true,
}

// generatedDirs 是「整个目录都是工具输出」的位置。docs/api 的每包一份 markdown 由
// tools/demogen 按导出件逐件写出（文件头就印着「请勿手改」），长度只随公开面增长：
// notes 有 162 个导出件，第一份越过 500 行的生成物就是它。行数规则在这里既拦不住
// 坏写法也护不住任何东西，重跑 make gen 就是唯一正确的「改法」。
// 记目录前缀而不是把 notes.md 塞进 exempt 或 lengthDebt：前者按基名放行会顺手放过将来
// 别处同名的手写文档，后者是一笔挂账的债——生成物超长不是债。
var generatedDirs = []string{"docs/api/"}

func TestFileLength(t *testing.T) {
	walk(t, func(rel string, src []byte) {
		for _, dir := range generatedDirs {
			if strings.HasPrefix(rel, dir) {
				return
			}
		}
		if lengthDebt[rel] || !isSource(rel) || exempt[filepath.Base(rel)] || !utf8.Valid(src) || bytes.IndexByte(src, 0) >= 0 {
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

// TestGoFormat 守「仓里每个 .go 都过 gofmt」。它不是凑数：一批工具写成 CRLF 的文件
// 在 Windows 上编译照过、go vet 照绿，只有 gofmt 认，而它恰好是 diff 里最脏的那种
// 改动（整文件换行重写，把真实修改埋在几百行假 diff 里）。上一轮 migrate-ui 机改就留了
// 四十多个这样的文件，另加三个丢了末尾换行、一个注释里缺了个空格，当时无人拦住。
//
// 走 go/format 而不是 exec gofmt：测试要在任何平台、有没有 make 都能跑，不该绑一个
// 外部可执行文件。用 walk 而不是 Makefile 的 GODIRS：后者漏一个目录就静默不查
// （它就漏过 appkit 与 smithchart，还留着早已不存在的 components），而 walk 连未
// 提交的新文件一起看。
func TestGoFormat(t *testing.T) {
	walk(t, func(rel string, src []byte) {
		if filepath.Ext(rel) != ".go" {
			return
		}
		out, err := format.Source(src)
		if err != nil {
			// 解析不过的文件编译器已经报红了，不在这里重复一句。
			return
		}
		if !bytes.Equal(out, src) {
			t.Errorf("%s: not gofmt'd, run make fmt", rel)
		}
	})
}

func TestGoRules(t *testing.T) {
	fset, files := token.NewFileSet(), 0
	// 点名信息天生跨文件（button/x_test.go 点的是 button/y.go 里的函数），而 walk 一次
	// 只递一个文件，所以先单独走一轮把每个目录 _test.go 里的标识符收齐。
	tested := namedRefs(t)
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
		// 注释风格与「一文件一组件」签名约束类目包；
		// 本仓自研的 theme、appkit 与 examples 见 ours。
		if !ours[dir] {
			bad = append(bad, checkComments(fset, f)...)
		}
		if dir != "internal/archtest" {
			bad = append(bad, checkImports(dir, rel, f)...)
			// 掉进 import 块的说明既编得过又跑得对，但对宿主不可见，所以对全部目录生效
			// （ours 也不例外：它同样在 docs/api 之外靠 godoc 讲自己）。
			bad = append(bad, checkImportComments(fset, f)...)
			// keying 在 1.0 已经翻规（元素建好之后再 .Key() 是正确写法），停用中。
			bad = append(bad, checkKeying(fset, f)...)
			if isCategory(dir) && !ours[dir] && !strings.HasSuffix(rel, "_test.go") {
				bad = append(bad, checkComponents(rel, f)...)
				// 外观轴与「视图不装主题」跟 keying 一样是库的立场，
				// 它们同样只管类目包——theme 与 shell 本来就是装主题的地方，
				// 而 tier 1 之下没有外观件可管。
				bad = append(bad, checkAxes(fset, f)...)
				bad = append(bad, checkThemeInstall(fset, f)...)
			}
			// 1.0 专属守卫只对已经收口的包启用，见 rules_test.go 的 migrated1_0。
			if migrated1_0[dir] && !strings.HasSuffix(rel, "_test.go") {
				bad = append(bad, checkLegacyPoll(fset, f)...)
				bad = append(bad, checkGoneAPIs(fset, f)...)
				bad = append(bad, checkSilent(fset, f)...)
				bad = append(bad, checkCueWatch(fset, f)...)
				bad = append(bad, checkSetChangedSnapshot(fset, f)...)
			}
			// 导出件点名管的是登记过分层的每个包（校验器自己除外）：它不问签名，只问
			// 「这件公开出去的东西，本包有没有一条测试点过它的名字」。
			if _, ok := tiers[dir]; ok {
				bad = append(bad, checkNamed(dir, rel, tested[dir], f)...)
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
	const styleHead = "package button\nimport \"github.com/egoist/mygo/style\"\n"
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
		// uitest 只对测试开放，但不受分层评判：包内测试（package button）也得用得上助手。
		{"uitest from a test", "button/a_test.go", "package button\nimport _ \"" + module + "/uitest\"\n", imports("button"), 0},
		{"uitest from source", "button/a.go", "package button\nimport _ \"" + module + "/uitest\"\n", imports("button"), 1},
		// 同层的 kit 也能在测试里 import 它：走的是 uitest 那条口子，不是分层放行。
		{"uitest same tier", "kit/kit_test.go", "package kit\nimport _ \"" + module + "/uitest\"\n", imports("kit"), 0},
		{"long comment", "", "package x\n// one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen\n", comments, 1},
		{"two lines ok", "", "package x\n// one\n// two\n", comments, 0},
		{"block", "", "package x\n/* one\ntwo */\n", comments, 1},
		{"directive", "", "package x\n// Files.\n//go:generate echo\n", comments, 0},
		// 代码块不计词数：Usage 段里一行长调用不能被当成啰嗦注释。
		{"indented code", "", "package x\n// Summary.\n//\n// Usage:\n//\n//\tone two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen\n", comments, 0},
		// migrate-ui 留下的待办是一句话写清「原来是什么、1.0 改成什么」的机器记号，
		// 删掉它就删掉了分类信息，所以跟 //go: 一样豁免词数上限。
		{"todo mygo 1.0", "", "package x\n// TODO(mygo 1.0): one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen seventeen\n", comments, 0},
		{"prose still counted", "", "package x\n// todo mygo one two three four five six seven eight nine ten eleven twelve thirteen fourteen fifteen sixteen\n", comments, 1},
		// 1.0 的签名契约：不收窗口上下文，只返回 ui.Element。
		{"good", "button/icon_button.go", head + "func IconButton(o IconButtonOptions) ui.Element\n" +
			"type IconButtonOptions struct{}\n", components, 0},
		{"parts", "button/split.go", head + "func Split() (root, menu ui.Element)\n", components, 0},
		{"struct result", "button/split.go", head + "func Split() SplitResult\ntype SplitResult struct{}\n",
			components, 1},
		{"unnamed parts", "button/split.go", head + "func Split() (ui.Element, ui.Element)\n",
			components, 1},
		{"root not first", "button/split.go", head + "func Split() (menu, root ui.Element)\n",
			components, 1},
		{"two", "button/a.go", head + "func A() ui.Element\nfunc B() ui.Element\n",
			components, 1},
		{"file name", "button/b.go", head + "func KPIGrid() ui.Element\n", components, 1},
		{"no params ok", "button/a.go", head + "func A() ui.Element\n", components, 0},
		{"still takes context", "button/a.go", head + "func A(c *ui.Context) ui.Element\n", components, 1},
		{"context not first", "button/a.go", head + "func A(n int, ctx *ui.Context) ui.Element\n", components, 1},
		{"variadic", "button/a.go", head + "func A(o ...AOptions) ui.Element\n", components, 1},
		{"options not last", "button/a.go", head + "func A(o AOptions, n int) ui.Element\n",
			components, 1},
		{"returns", "button/a.go", head + "func A() int\n", components, 1},
		{"content after options", "button/a.go", head + "func A(o AOptions, content func()) ui.Element\n",
			components, 0},
		{"two after options", "button/a.go", head + "func A(o AOptions, a, b func()) ui.Element\n",
			components, 1},
		{"grouped options", "button/a.go", head + "func A(x, y AOptions) ui.Element\n",
			components, 1},
		// 宿主聚合层在第 5 层：它能组合类目件，但不能与领域件平级互引。
		{"host downward", "", "package appkit\nimport _ \"" + module + "/form\"\n", imports("appkit"), 0},
		{"host same tier", "", "package appkit\nimport _ \"" + module + "/chat\"\n", imports("appkit"), 1},
		{"host upward", "", "package appkit\nimport _ \"" + module + "/desktop\"\n", imports("appkit"), 1},
		// smithchart 在 ours 里只免签名与注释规矩，分层照样要守：它是第 4 层的
		// 一个类目包，与 chart 平级、在领域件之下。
		{"smithchart downward", "", "package smithchart\nimport _ \"" + module + "/kit\"\n", imports("smithchart"), 0},
		{"smithchart same tier", "", "package smithchart\nimport _ \"" + module + "/chart\"\n", imports("smithchart"), 1},
		{"smithchart upward", "", "package smithchart\nimport _ \"" + module + "/chat\"\n", imports("smithchart"), 1},
		// keying 随 1.0 停用：元素建好之后再 .Key() 正是标准写法，编译器接管其余。
		{"late key", "", head + "func A() ui.Element { return ui.Row().Gap(6).Key(1) }\n", keying, 0},
		// 轮询读法：元素上已经没有这些零参方法，答案要在 handler 或外观属性里拿。
		{"poll clicked", "", head + "func A() bool { return ui.Button(\"x\").Clicked() }\n", poll, 1},
		{"poll hovered", "", head + "func A() { if ui.Row().Hovered() { } }\n", poll, 1},
		{"poll handler ok", "", head + "func A() ui.Element { return ui.Button(\"x\").OnClick(func() { }) }\n", poll, 0},
		{"poll own method", "", head + "type E struct{}\n\nfunc (E) Pressed() bool { return false }\n", poll, 0},
		// 1.0 删掉的包级 API，以及把窗口上下文当实参递进 ui.* 的旧形状。
		{"gone local", "", head + "func A() { ui.Local(nil, \"k\", 0) }\n", gone, 1},
		{"gone grid ctx", "", head + "func A(c *ui.Context) ui.Element { return ui.Grid(c) }\n", gone, 1},
		{"gone scroll ctx", "", head + "func A(c *ui.Context) ui.Element { return ui.ScrollHorizontal(c) }\n", gone, 1},
		{"gone invalidate", "", head + "func A(c *ui.Context) { c.Invalidate() }\n", gone, 1},
		// 窗口上的 Invalidate 在 1.0 还在，它是宿主「换了主题请整扇窗口重画」的唯一入口，
		// 所以按接收者名字放行；下面那条是钉住「只比后缀」—— drawing 里虽然含着 win，却不是一张窗口。
		{"window invalidate ok", "", head + "func (b Book) A() { b.noteWin.win.Invalidate() }\n", gone, 0},
		{"quick win invalidate ok", "", head + "func A(w Win) { w.quickWin.Invalidate() }\n", gone, 0},
		{"measure on drawing", "", head + "func A(d D) { d.drawing.MeasureText(\"x\") }\n", gone, 1},
		{"gone drop", "", head + "func A(h ui.Handler[[]string]) { ui.Drop[[]string](h) }\n", gone, 1},
		{"grid without ctx", "", head + "func A() ui.Element { return ui.Grid() }\n", gone, 0},
		{"handle type ok", "", head + "func A(e ui.Element) bool { return e.Valid() }\n", gone, 0},
		// 静默变化：编得过，画面错。
		{"silent color literal", "", styleHead + "func A() style.Attr { return style.Background(style.Color{R: 1, A: 1}) }\n", silent, 1},
		{"silent color zero ok", "", styleHead + "func A(o style.Color) bool { return o == style.Color{} }\n", silent, 0},
		{"silent rgb ok", "", styleHead + "func A() style.Attr { return style.Background(style.Hex(\"#fff\")) }\n", silent, 0},
		{"silent palette mix", "", styleHead + "func A() style.Color { return style.Palette.Accent.Mix(style.Palette.Surface, 0.2) }\n", silent, 1},
		// 同一个错换一只手拿：先赋给变量再去混，语法树上看不见 Palette 了，混出来依旧黑。
		{"silent palette mix via var", "", styleHead + "func A() style.Color { c := style.Palette.Accent; return c.Mix(style.Palette.Surface, 0.2) }\n", silent, 1},
		{"silent palette mix after alpha", "", styleHead + "func A(t *ui.Theme) style.Color { c := style.Palette.Border.Alpha(0.5); return c.Mix(t.Text, 0.3) }\n", silent, 1},
		{"silent theme mix ok", "", styleHead + "func A(t *ui.Theme) style.Color { c := t.Background; return c.Mix(t.Text, 0.04) }\n", silent, 0},
		// 中途改拿主题色就不算了，别把 tone(t, i) 这类写法一并抓走。
		{"silent palette mix reassigned", "", styleHead + "func A(t *ui.Theme) style.Color { c := style.Palette.Accent; c = t.Text; return c.Mix(t.Surface, 0.2) }\n", silent, 0},
		{"silent palette alpha", "", styleHead + "func A() style.Color { return style.Palette.Accent.Alpha(0.2) }\n", silent, 0},
		{"silent matrix", "", head + "func A() ui.Matrix { return ui.Matrix{} }\n", silent, 1},
		{"silent stroke", "", head + "func A(p ui.Painter) { p.Stroke(ui.Rect{}, ui.Black, 4, 1) }\n", silent, 1},
		{"painter fill ok", "", head + "func A(p ui.Painter) { p.FillRect(ui.Rect{}, ui.Black) }\n", silent, 0},
		// 一次性音效写在 ui.Watch 的 apply 直接体里：登记那一趟就响，宿主每重装配一轮补一声。
		{"cue in watch", "", head + "func A() { ui.Watch(sel.Get, func(v, _ int) { sound.Play(sound.Select) }) }\n", cueWatch, 1},
		{"cue in watch branch", "", head + "func A() { ui.Watch(open.Get, func(v, _ bool) { if v { sound.Play(sound.Open) } else { sound.Play(sound.Close) } }) }\n", cueWatch, 1},
		// 嵌套 FuncLit 是另一个执行时机（定时器、点击回调），在那里出声合法。
		{"cue in timer closure", "", head + "func A() { ui.Watch(due.Get, func(v, _ ui.Time) { fire := func() { sound.Play(sound.Success) }; c.After(0, fire) }) }\n", cueWatch, 0},
		{"cue in WhenMoved ok", "", head + "func A() { kit.WhenMoved(sel.Get, func(v, _ int) { sound.Play(sound.Select) }) }\n", cueWatch, 0},
		{"watch without cue", "", head + "func A() { ui.Watch(sel.Get, func(v, _ int) { left.Set(v) }) }\n", cueWatch, 0},
		// 外观轴：一根可以，第二根（变体之外又造尺寸）不行；转口别名不算自己开了轴。
		{"one axis", "", head + "type ButtonVariant uint8\n", axes, 0},
		{"second axis", "", head + "type ButtonVariant uint8\ntype ButtonSize uint8\n", axes, 1},
		{"alias not an axis", "", head + "type HotkeyVariant = hotkey.Variant\n", axes, 0},
		{"domain kind", "", head + "type LogLevel uint8\n", axes, 0},
		// 视图装主题：类目包里不许，下一帧 shell 会盖回来，症状是偶发的颜色不对。
		{"view sets theme", "", head + "func A(c *ui.Context) { c.SetTheme(nil) }\n", themeInstall, 1},
		{"view reads theme", "", head + "func A(c *ui.Context) ui.Element { return ui.Box(c).Background(c.Theme().Surface) }\n", themeInstall, 0},
		// 说明掉进 import 块：godoc 收不到，docs/api 就是空白一段。
		{"comment in import block", "", "package x\nimport (\n\t// Foo 是一件。\n\t\"fmt\"\n)\n", importComments, 1},
		{"doc above import ok", "", "package x\n// Foo 是一件。\nimport (\n\t\"fmt\"\n)\nfunc Foo() {}\n", importComments, 0},
		// 块后紧跟的 // 属于下一个声明，不算掉进 import 块。
		{"comment after import ok", "", "package x\nimport (\n\t\"fmt\"\n)\n// Foo 是一件。\nfunc Foo() { _ = fmt.Sprint }\n", importComments, 0},
		// 同行尾注是空导入的常规说明写法（notes 的图像解码器就靠它），不能抓。
		{"suffix on import ok", "", "package x\nimport (\n\t_ \"image/png\" // 注册解码器\n)\n", importComments, 0},
		// 快照了字段值再 SetChanged：通知发出去了，画面上仍是旧数。setchanged_test.go
		// 那张表管「抓得准不准」，这两条只保证守卫本身还有牙齿。
		{"snapshot then notify", "", head + "func A(p *int) { root := ui.Row(); root.Children(func() { kit.Numeric(strconv.Itoa(*p)) }); root.OnClick(func() { (*p)++; root.SetChanged() }) }",
			setChanged, 1},
		{"bound then notify", "", head + "func A(p *int) { root := ui.Row(); sig := kit.MirrorPtr(p); root.Children(func() { kit.Numeric(func() string { return strconv.Itoa(sig.Get()) }) }); root.OnClick(func() { *p = 1; sig.Set(*p); root.SetChanged() }) }",
			setChanged, 0},
		// 点名：导出顶层函数没被同包测试点到名字就红，namedDebt 里挂着的行才放行。
		{"named unlisted", "button/unnamed.go", head + "func Unnamed() ui.Element\n", named, 1},
		{"named ok", "button/named.go", head + "func Named() ui.Element\n", named, 0},
	}
	seen, fired, calm, ran := map[string]bool{}, map[string]bool{}, map[string]bool{}, 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			// 记的是「这条守卫有过 want>0 / want==0 的用例」，不是这一条的成败：
			// 断言错了红在本条，守卫失去牙齿红在下面那段对账。
			g := ruleName(tc.rule)
			seen[g] = true
			if tc.want > 0 {
				fired[g] = true
			} else {
				calm[g] = true
			}
			fset, f := parse(t, tc.src)
			if got := tc.rule(fset, f, tc.file); len(got) != tc.want {
				t.Errorf("%s: %d findings %q, want %d", tc.name, len(got), got, tc.want)
			}
		})
	}
	// 一条都没跑上是 -run 把名字拼错了；只跑上一部分时覆盖对账不成立，得让路。
	if ran == 0 {
		t.Fatal("ran no case")
	}
	if ran < len(cases) {
		return
	}
	for _, g := range guards {
		if g.bites && !fired[g.alias] {
			t.Errorf("%s (%s) has no failing case: it may have lost its bite", g.alias, g.check)
		}
		// 只有 fire 用例的守卫同样危险：它可能把正常写法一并抓走。
		if !calm[g.alias] {
			t.Errorf("%s (%s) has no passing case: it may over-fire", g.alias, g.check)
		}
	}
	listed := map[string]bool{}
	for _, g := range guards {
		listed[g.alias] = true
	}
	for alias := range seen {
		if !listed[alias] {
			t.Errorf("cases run %s, which is not in guards", alias)
		}
	}
}

func imports(dir string) func(*token.FileSet, *ast.File, string) []string {
	return func(_ *token.FileSet, f *ast.File, file string) []string { return checkImports(dir, file, f) }
}

func comments(fset *token.FileSet, f *ast.File, _ string) []string { return checkComments(fset, f) }

func importComments(fset *token.FileSet, f *ast.File, _ string) []string {
	return checkImportComments(fset, f)
}

func components(_ *token.FileSet, f *ast.File, file string) []string { return checkComponents(file, f) }

func keying(fset *token.FileSet, f *ast.File, _ string) []string { return checkKeying(fset, f) }

func poll(fset *token.FileSet, f *ast.File, _ string) []string { return checkLegacyPoll(fset, f) }

func gone(fset *token.FileSet, f *ast.File, _ string) []string { return checkGoneAPIs(fset, f) }

func silent(fset *token.FileSet, f *ast.File, _ string) []string { return checkSilent(fset, f) }

func cueWatch(fset *token.FileSet, f *ast.File, _ string) []string { return checkCueWatch(fset, f) }

func axes(fset *token.FileSet, f *ast.File, _ string) []string { return checkAxes(fset, f) }

func themeInstall(fset *token.FileSet, f *ast.File, _ string) []string {
	return checkThemeInstall(fset, f)
}

func setChanged(fset *token.FileSet, f *ast.File, _ string) []string {
	return checkSetChangedSnapshot(fset, f)
}

// named 是 checkNamed 的适配器。点名信息来自同包其它文件，catchCases 只喂得出一个 AST，
// 所以这里直接给一张写死的引用表：两条用例考的是「点过名就放行、没点名就报」这个判定，
// 与盘上此刻有哪些测试文件无关。
func named(_ *token.FileSet, f *ast.File, file string) []string {
	return checkNamed("button", file, map[string]bool{"Named": true}, f)
}

func TestSnake(t *testing.T) {
	for in, want := range map[string]string{"Stack": "stack", "KPIGrid": "kpi_grid", "Base64Tool": "base64_tool",
		"VDivider": "v_divider", "IDCard": "id_card", "PiPBox": "pi_p_box", "KPI": "kpi"} {
		if got := snake(in); got != want {
			t.Errorf("snake(%s) = %s, want %s", in, got, want)
		}
	}
}

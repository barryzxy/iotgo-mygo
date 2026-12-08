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

// migrated1_0 是已经按 1.0 范式收口（build / go vet / mygo vet / test 全绿）的包。
// 1.0 专属守卫（legacyPoll、goneAPIs、silent）只对这些包启用：它们是「完成即纳入
// 持续保护」的闸门，不是迁移进度表——进行中的包必然还留着旧写法，全量启用会把门禁
// 变成逼着人改回旧写作的噪声源。每扫平一个包就把它加进来。
var migrated1_0 = map[string]bool{
	"theme": true, "kit": true, "fx": true, "typography": true, "display": true,
	"button": true, "layout": true, "health": true, "input": true, "flow": true,
	"feedback": true, "choice": true, "diagram": true, "smithchart": true,
	"motion":  true,
	"social":  true,
	"overlay": true,
	"chart":   true,
	"color":   true,
	"files":   true,
	"geo":     true,
	// 底层叶子包：没有组件面，但同样吃过轮询读法与 ui.Local 那批旧写法，
	// mygo vet 与三条守卫全绿之后一并纳入，免得改了这里没人拦。
	"sound": true, "brand": true, "icon": true, "ansi": true, "series": true,
	"tonal": true, "fuzzy": true, "formula": true, "mdstream": true,
	"tileproj": true, "packager": true,
	// 类目件：按 1.0 收口（主题走 Untrack、装配期读数走 Peek、Draw 里只 Peek），
	// 三条守卫与 mygo vet 全绿。
	"home": true,
	// 类目件续：shop 的主题读法、装配期读数与动画绑定按 1.0 收口，
	// CartIcon 的 count 改走 *int（视图只跑一次，数字得从信号进来）。
	"shop": true,
	// 会话件：agent 的主题/方向/动效偏好读法、DynamicOn 体里的取现值与
	// hover 底色绑定按 1.0 收口。
	"agent": true,
	// 小叶子参数包：没有组件面，mygo vet 与三条守卫都是零，直接纳进名单。
	"flag": true,
	// 账户件：主题读法、装配期读写信号与 meter/track 的绑定按 1.0 收口，
	// 指针状态一律经 ptrInt 镜像，阶段切换交给 DynamicOn。
	"account": true,
	// 导航件：主题/方向/偏好走 Untrack，装配期读数走 Peek，页签栏的指示块在
	// Draw 里只 Peek、由 Effect 要重绘，选择切换改由 Watch 的 apply 落笔。
	"navigation": true,
	// 邮件件：主题走 Untrack，装配期读数走 Peek，宿主指针经 ptr* 镜像成信号，
	// 改数据（删收件人、翻通知开关、选模板）都在点击里当场落笔。
	"mail": true,
	// 媒体件：主题/方向走 Untrack，宿主状态经信号镜像，跳转与播放头在
	// DynamicOn 里绑；比像素的颜色一律取主题解析后的值。
	"media": true,
	// 会话件：消息、列表与输入框都吃 1.0 的懒建与替换式 OnClick，
	// 锚点交给 markdown 的 Anchor，宿主数组按指针镜像成信号。
	"chat": true,
	// 项目件：清单/评论/投票等列表由 rev + ui.For + ui.Dynamic 驱动，选择器按
	// 名字定位，装配期量不到盒子的地方改读 Size()，残留的 SetChanged 已清空。
	"project": true,
	// 营销件：主题走 Untrack，宿主指针经 ptr* 镜像成信号，进场、数字与星标
	// 都绑在 1.0 的动画上；装配期量不到的宽度改走 Settle 信号。
	"marketing": true,
	// 理财件：主题走 Untrack，宿主指针经 ptr* 镜像成信号，依赖状态的渲染走
	// Show/Dynamic，走马灯与进度条的相位交给 1.0 的动画；只在装配时读的
	// 输入（账本、行情）按「视图装配一次」定死，测试也随之改成静态断言。
	"finance": true,
	// 游戏件与快捷键叶子：没有轮询读法，画布状态全在信号里，守卫零命中。
	"game": true, "hotkey": true,
	// 窗口壳：主题经 Watch 装一次、标题与头部尺寸走 memo/绑定，
	// 折叠动画交给 AnimateTo；装配期读数一律 Peek。
	"shell": true,
	// 日程件：按钮与格子按身份现查宿主位置（indexOf），轨道宽度等
	// 装配期量不到的尺寸走 Settle 信号，事件位置绑在信号读数上。
	"schedule": true,
	// 代码件：编辑器变更走跟踪读（st.Version），复制点击归 CopyButton
	// 一家承担，拖动基准取跳转后的读数；测试的时钟、打字与入场断言按 1.0 改写。
	"code": true,
	// 学习件：模板值在装配时经 Untrack 读一次，宿主状态全走指针镜像的
	// 信号；画出来的弧与连线由 Effect 要重绘，入场与脉冲走绘制期的时钟。
	"learn": true,
	// 阅读件：主题与桩值在装配时读一次，宿主指针经 ptr* 镜像成信号；换页、
	// 换语言、过滤与「已复制」交给 Dynamic/Show，大纲标记线由 Effect 要重绘。
	"content": true,
	// 面板件：主题走 Untrack，宿主指针经 ptr* 镜像成信号；绘制回调里的
	// 入场与脉冲改用绘制期的时钟（kit.Ramp/kit.Cycle），悬停读数交给信号
	// 加 DynamicOn，状态变更由宿主重建，测试夹具也补了 rebuilt。
	"dashboard": true,
	// 数据件：主题与方向经 Untrack 读一次，宿主指针镜像成信号；选列不重建，正文交给 Dynamic 跟着折叠，腾挪位姿势走 LivePose。
	"data": true,
	// 开发工具件：主题走 Untrack，指针镜像成信号；Draw 里只 Peek 再由 Effect
	// 要重绘，选中项与页签走 Dynamic（Children 闭包里读会被 vet 拦）。
	"devtools": true,
	// 桌面件：主题经 theme() 的 Untrack 读一次，指针镜像成信号；绘制里的
	// 进度条按定值画，折叠转角绑信号本身。
	"desktop": true,
	// 复合件：装配期读一次主题，交互态走信号，mygo vet 与三条守卫零命中。
	"components": true,
	// 日期件：主题与区域经 Untrack/Peek 读一次，宿主时刻经信号镜像；轮子只在
	// 外部换档时重排（焦点留得住），绘制里的针与环只 Peek、由 Effect 补帧。
	"datetime": true,
	// 表单件：主题与装配期读数走 Untrack/Peek，宿主指针经 ptr* 镜像成信号；
	// 底部条改读脏标记摆姿势（ActionBar 与 DirtyBar 收 func() bool），音效经 kit.Click 接一次。
	"form": true,
}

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
			// //go: 是编译指示；// TODO(mygo 1.0): 是 migrate-ui 留下的机器生成待办，
			// 一句话写清了「原来是什么、1.0 要改成什么」，删掉它就删掉了分类信息。
			// 两者都不受十五个词的上限评判（与下面豁免缩进代码块同理）。
			if strings.HasPrefix(c.Text, "//go:") || strings.HasPrefix(c.Text, "// TODO(mygo 1.0):") {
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

// checkKeying 在 1.0 里停用。旧的规矩是「key 在构造之前用 Context.Key 绑定」，
// 1.0 把它整个翻了：元素建好之后再 .Key(...) 才是唯一正确写法，而 c.Key 已经不是
// Context 的方法——写回旧样子直接编译失败，不需要 AST 再拦一遍。保留函数只为让
// arch_test 的调用点与文档留痕说明这次翻规。
func checkKeying(fset *token.FileSet, f *ast.File) []string { return nil }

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

// signature 是 1.0 的导出件签名契约。1.0 把视图改成「跑一次」，窗口服务在体内用
// ui.Current() 取，所以首参不再是、也不该是 *ui.Context——留着它不但多余，还把件和
// 某一个窗口绑死，同一个件没法在 Tester 或第二扇窗口里跑。其余几条（禁变参、
// XxxOptions 末位、只返回 ui.Element、多返回值首名 root）在 1.0 原样成立。
func signature(fn *ast.FuncDecl) string {
	name, ps := fn.Name.Name, fn.Type.Params.List
	for _, p := range ps {
		if typeString(p.Type) == "*ui.Context" {
			return "must not take ui.Context; call ui.Current() inside the view"
		}
	}
	if len(ps) > 0 {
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
	}
	rs := fn.Type.Results
	if rs == nil || rs.NumFields() == 0 {
		return "must return ui.Element"
	}
	for _, r := range rs.List {
		if !isElement(typeString(r.Type)) {
			return "must return only ui.Element results"
		}
	}
	if rs.NumFields() > 1 && (len(rs.List[0].Names) == 0 || rs.List[0].Names[0].Name != "root") {
		return "several results must be named, root first"
	}
	return ""
}

// isElement 认两种元素返回值：ui.Element 接口本身，以及 1.0 原生件返回的具体元素
// 句柄（*ui.SplitElement 那样，调用点还要接着调 Reset/Gap 这类只在该件上有的方法）。
// 只认接口会把这类件判成「返回了别的东西」，而它们恰恰是 1.0 才有的形状。
func isElement(ts string) bool {
	return ts == "ui.Element" || strings.HasPrefix(ts, "*ui.") && strings.HasSuffix(ts, "Element")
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

// selPath 把 Ident / SelectorExpr 链（含泛型实例化）拼回 a.b.c 的点号路径，
// 遇到函数调用、下标之类拼不出稳定文本的节点就放弃。三条 1.0 守卫都靠它认人。
func selPath(e ast.Expr) (string, bool) {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name, true
	case *ast.SelectorExpr:
		if x, ok := selPath(t.X); ok {
			return x + "." + t.Sel.Name, true
		}
	case *ast.IndexExpr: // ui.Drop[T]
		return selPath(t.X)
	case *ast.IndexListExpr: // ui.Drop[K, V]
		return selPath(t.X)
	case *ast.ParenExpr:
		return selPath(t.X)
	}
	return "", false
}

// legacyPollNames 是 1.0 从元素上删掉的轮询读法：视图只跑一次，「这一帧被点了吗」
// 没有意义，答案必须在事件回调里拿。名字都只认零参调用，因为 1.0 里 s.Hover /
// s.Pressed 是带参的外观属性，同名不同物。
var legacyPollNames = map[string]bool{"Clicked": true, "Hovered": true, "Pressed": true,
	"Changed": true, "Submitted": true, "PressedOutside": true, "HandleInput": true}

// checkLegacyPoll 拦住退回每帧轮询的写法。它不是风格问题：元素上已经没有这些方法，
// 编译就会红；守卫是为了让人在改的时候看清「这里要换成 .OnClick / s.Hover」，
// 而不是顺手把 if 改回一个永远不更新的 bool。
func checkLegacyPoll(fset *token.FileSet, f *ast.File) []string {
	methods := map[string]bool{}
	for _, d := range f.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv != nil {
			methods[fn.Name.Name] = true
		}
	}
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !legacyPollNames[sel.Sel.Name] || methods[sel.Sel.Name] {
			return true
		}
		bad = append(bad, fmt.Sprintf("%s: %s() is gone in 1.0, use an On* handler or an s.* appearance attribute",
			fset.Position(call.Pos()), sel.Sel.Name))
		return true
	})
	return bad
}

// goneAPIs 是 1.0 删掉或换了形态的包级 API。ui.Local/ui.Handle 换成信号与 .Ref，
// ui.ElementTransition 换成 ui.Transition，ui.Drop/ui.DragOver 换成 el.OnDrop。
// 再加一条泛用判据：ui.X(c, ...) ——把窗口上下文当第一个实参传给 ui 包，正是
// 立即模式还没拆干净的形状，1.0 的 ui.X() 不再收它。
func checkGoneAPIs(fset *token.FileSet, f *ast.File) []string {
	gone := strings.Fields("ui.Local ui.Handle ui.ElementTransition ui.Drop ui.DragOver")
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		at := fset.Position(call.Pos())
		name, ok := selPath(call.Fun)
		if !ok {
			return true
		}
		for _, g := range gone {
			if name == g {
				bad = append(bad, fmt.Sprintf("%s: %s is gone in 1.0", at, g))
			}
		}
		// c.Invalidate() / c.MeasureText()：只在带接收者的调用形态上报，
		// 本包里自研的同名普通函数不算。
		if strings.HasSuffix(name, ".Invalidate") || strings.HasSuffix(name, ".MeasureText") {
			bad = append(bad, fmt.Sprintf("%s: %s is gone in 1.0, read signals and let the frame redraw", at, name))
		}
		// ui.X(c, ...) 是把窗口上下文当第一个实参递进去的立即模式形状。
		if head, _, _ := strings.Cut(name, "."); head == "ui" && len(call.Args) > 0 && isCtxIdent(call.Args[0]) {
			bad = append(bad, fmt.Sprintf("%s: %s does not take the window context in 1.0", at, name))
		}
		return true
	})
	return bad
}

func isCtxIdent(e ast.Expr) bool { id, ok := e.(*ast.Ident); return ok && id.Name == "c" }

// checkSilent 守的是「能编译、但画面悄悄错了」的三类：style.Color 字面量（未导出
// 的 set 标志为假，属性被忽略，画不出东西）、对 s.Palette 符号色做 Mix/Over（通道
// 全零，混出来是黑的）、以及零值 ui.Matrix（把平面塌掉，老 ui.Transform 的零值却
// 是单位变换）。外加 p.Stroke → p.Border 这次半径与宽度换了位置。
func checkSilent(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.CompositeLit:
			name, _ := selPath(t.Type)
			// 只问写了字段的：那种字面量是「我要个颜色」，结果 set 标志为假、属性
			// 把它当没设。空的那个相反，它就是「没设」本身，到处拿去当哨兵比。
			if (name == "style.Color" || name == "s.Color") && len(t.Elts) > 0 {
				bad = append(bad, fmt.Sprintf("%s: a style.Color literal is ignored by style attributes, build it with s.RGB/s.Hex",
					fset.Position(t.Pos())))
			}
			if name == "ui.Matrix" {
				bad = append(bad, fmt.Sprintf("%s: a ui.Matrix literal starts collapsed, use ui.Identity/Translation/Rotation",
					fset.Position(t.Pos())))
			}
		case *ast.CallExpr:
			if name, ok := selPath(t.Fun); ok {
				last := name[strings.LastIndex(name, ".")+1:]
				if strings.Contains(name, ".Palette.") &&
					(last == "Mix" || last == "MixOklab" || last == "Over") {
					bad = append(bad, fmt.Sprintf("%s: blending a s.Palette token blends against black, resolve it first",
						fset.Position(t.Pos())))
				}
				if last == "Stroke" && len(t.Args) == 4 {
					bad = append(bad, fmt.Sprintf("%s: p.Stroke(r,color,radius,width) is p.Border(r,color,width,radius) in 1.0",
						fset.Position(t.Pos())))
				}
			}
		}
		return true
	})
	return bad
}

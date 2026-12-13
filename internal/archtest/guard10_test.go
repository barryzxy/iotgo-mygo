package archtest

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
)

// 四条 1.0 专属守卫：轮询读法、已删掉的包级 API、编得过但画面悄悄错的写法，
// 以及在 ui.Watch 的 apply 直接体内出声。判定一律靠语法树认名字，不做类型检查；
// 只对 rules_test.go 里 migrated1_0 列出的包启用。

// selPath 把 Ident / SelectorExpr 链（含泛型实例化）拼回 a.b.c 的点号路径，
// 遇到函数调用、下标之类拼不出稳定文本的节点就放弃。四条 1.0 守卫都靠它认人。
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
		// 但窗口那一头的 Invalidate 要放行：1.0 删的是元素与上下文上的那一个，
		// (*mygo.Window).Invalidate 还在，宿主「换了主题请整扇窗口重画」只能走它。
		// 认法还是纯词法的（看接收者的名字），因为编译器已经替这条守卫兜了底：元素上
		// 早没这两个方法，写错的人拿到的是一行编译错误，而不是一个溜过的红灯。
		if (strings.HasSuffix(name, ".Invalidate") || strings.HasSuffix(name, ".MeasureText")) &&
			!readsLikeWindow(name) {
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

// readsLikeWindow 看 a.b.win.Invalidate 这一段里紧贴方法名的那个标识符，判断被调的
// 是不是窗口而不是元素：按 1.0 的命名习惯，窗口字段与变量都叫 win / window /
// noteWindow。只比后缀，不比包含，免得 drawing 这种词被当成窗口放过。
func readsLikeWindow(name string) bool {
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return false
	}
	rcv := strings.ToLower(parts[len(parts)-2])
	return strings.HasSuffix(rcv, "win") || strings.HasSuffix(rcv, "window")
}

// cueCalls 是「当场出声」的调用名。音效是一次性反馈，属于动作而不属于装配，
// 所以它出现在下面这条守卫盯的位置就是 bug。
var cueCalls = map[string]bool{"sound.Play": true, "sound.PlayNote": true, "sound.PlayDrum": true}

// checkCueWatch 拦住「在 ui.Watch 的 apply 直接体内出声」。MyGo 1.0 的 Watch 在
// 登记那一趟就跑一次 apply，且交给回调的 prev 是零值：宿主整页重装配时每个 Watch
// 重新登记，于是「值等于宿主的当前值」被当成刚发生的变化——每轮补一声，连宿主回调
// 也跟着白调一次。比上一趟（kit.WhenMoved）才只认真正动了。
//
// 只看回调函数的直接语句体，不钻嵌套的 FuncLit：那里的代码有自己的执行时机
// （定时器、动画、点击回调），在里面出声是合法的，HoldButton 的完成音即是一例。
func checkCueWatch(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name, ok := selPath(call.Fun); !ok || name != "ui.Watch" {
			return true
		}
		for _, arg := range call.Args {
			lit, ok := arg.(*ast.FuncLit)
			if !ok || lit.Body == nil {
				continue
			}
			if playsCue(lit.Body) {
				bad = append(bad, fmt.Sprintf("%s: ui.Watch applies once on the pass that assembled the page, so this cue replays on every host rebuild - use kit.WhenMoved",
					fset.Position(call.Pos())))
			}
		}
		return true
	})
	return bad
}

// playsCue 在块内找一次出声，遇到嵌套 FuncLit 就停——那是另一个执行时机。
func playsCue(body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if name, ok := selPath(call.Fun); ok && cueCalls[name] {
			found = true
		}
		return true
	})
	return found
}

// paletteExpr 说这个表达式取的是不是 s.Palette 上的符号色。背在后面的 .Alpha/.Mix
// 不改这件事——palette 引用一直留到绘制才解析。
func paletteExpr(e ast.Expr) bool {
	switch t := e.(type) {
	case *ast.CallExpr:
		return paletteExpr(t.Fun)
	case *ast.SelectorExpr:
		if name, ok := selPath(t); ok {
			return strings.Contains(name, ".Palette.")
		}
		return paletteExpr(t.X)
	}
	return false
}

// checkSilent 守的是「能编译、但画面悄悄错了」的三类：style.Color 字面量（未导出
// 的 set 标志为假，属性被忽略，画不出东西）、对 s.Palette 符号色做 Mix/Over（通道
// 全零，混出来是黑的）、以及零值 ui.Matrix（把平面塌掉，老 ui.Transform 的零值却
// 是单位变换）。外加 p.Stroke → p.Border 这次半径与宽度换了位置。
func checkSilent(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	// 中转变量：`ink := s.Palette.Border` 之后写 `ink.Mix(...)`，语法树上已经看不见
	// Palette，混出来却同样是黑的——input 那两个只读框的黑底就是从这条缝漏出去的。
	// 按词法顺序记下每个变量每一次被赋成什么，混的时候查它当时手里拿的是哪份。
	type wrote struct {
		pos     token.Pos
		palette bool
	}
	assigned := map[string][]wrote{}
	ast.Inspect(f, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		// 左右个数对不上（f, err := ...）就配不出谁是谁，宁漏不误报。
		if !ok || len(as.Rhs) != len(as.Lhs) {
			return true
		}
		for i, lhs := range as.Lhs {
			if id, ok := lhs.(*ast.Ident); ok {
				assigned[id.Name] = append(assigned[id.Name], wrote{as.Pos(), paletteExpr(as.Rhs[i])})
			}
		}
		return true
	})
	heldPalette := func(name string, at token.Pos) bool {
		want := false
		for _, w := range assigned[name] {
			if w.pos < at {
				want = w.palette
			}
		}
		return want
	}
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
				// 同一个错，只是换了一只变量手里拿。
				if sel, ok := t.Fun.(*ast.SelectorExpr); ok {
					if id, ok := sel.X.(*ast.Ident); ok {
						switch sel.Sel.Name {
						case "Mix", "MixOklab", "Over":
							if heldPalette(id.Name, t.Pos()) {
								bad = append(bad, fmt.Sprintf("%s: %s holds a s.Palette token, blending it blends against black - read the color off the theme",
									fset.Position(t.Pos()), id.Name))
							}
						}
					}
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

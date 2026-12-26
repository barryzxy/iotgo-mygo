package archtest

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"testing"
)

// checkSetChangedSnapshot 拦住有证据的刷新误用，而不是禁止容器上报 OnChange。
// 同一宿主指针既被带 SetChanged 的回调修改，又在装配体里算成文字或选中态，
// 那份外观就不会跟着通知重算。只追局部变量的初始表达式，不猜跨函数的数据流。
func checkSetChangedSnapshot(fset *token.FileSet, f *ast.File) []string {
	var bad []string
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		initial := map[*ast.Object]ast.Expr{}
		mutable := map[*ast.Object]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					if id, ok := lhs.(*ast.Ident); ok && id.Obj != nil && (x.Tok != token.DEFINE || id.Obj.Pos() != id.Pos()) {
						mutable[id.Obj] = true
					}
				}
				if x.Tok == token.DEFINE && len(x.Lhs) == len(x.Rhs) {
					for i, lhs := range x.Lhs {
						if id, ok := lhs.(*ast.Ident); ok && id.Obj != nil && id.Obj.Pos() == id.Pos() {
							initial[id.Obj] = x.Rhs[i]
						}
					}
				}
			case *ast.IncDecStmt:
				if id, ok := x.X.(*ast.Ident); ok && id.Obj != nil {
					mutable[id.Obj] = true
				}
			case *ast.ValueSpec:
				if len(x.Names) == len(x.Values) {
					for i, id := range x.Names {
						initial[id.Obj] = x.Values[i]
					}
				}
			}
			return true
		})
		// 可变别名没有唯一初值可追；宁可交给逐条审计，也不拿已被覆盖的初值报错。
		for obj := range mutable {
			delete(initial, obj)
		}
		changed := map[*ast.Object]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			lit, ok := n.(*ast.FuncLit)
			if !ok {
				return true
			}
			writes := map[*ast.Object]bool{}
			notifies := false
			ast.Inspect(lit.Body, func(n ast.Node) bool {
				if _, nested := n.(*ast.FuncLit); nested {
					return false
				}
				switch x := n.(type) {
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if obj := writtenPointer(lhs); obj != nil {
							writes[obj] = true
						}
					}
				case *ast.IncDecStmt:
					if obj := writtenPointer(x.X); obj != nil {
						writes[obj] = true
					}
				case *ast.CallExpr:
					if sel, ok := x.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "SetChanged" && len(x.Args) == 0 {
						notifies = true
					}
				}
				return true
			})
			if notifies {
				for obj := range writes {
					changed[obj] = true
				}
			}
			return true
		})
		if len(changed) == 0 {
			continue
		}
		// 只跳过岛和事件的回调体，不能跳过整条链：Checked(on).OnClick(...) 的脸仍要查。
		deferred := map[ast.Node]bool{}
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, _ := selPath(call.Fun)
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && strings.HasPrefix(sel.Sel.Name, "On") {
				name = "." + sel.Sel.Name
			}
			if name == "ui.Dynamic" || name == "ui.DynamicOn" || name == "ui.For" || name == "ui.Show" ||
				strings.HasSuffix(name, ".OnClick") || strings.HasSuffix(name, ".OnChange") ||
				strings.HasSuffix(name, ".OnPointer") || name == "ui.Effect" || name == "ui.Watch" {
				for _, arg := range call.Args {
					if lit, ok := arg.(*ast.FuncLit); ok {
						deferred[lit] = true
					}
				}
			}
			return true
		})
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			if deferred[n] {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, _ := selPath(call.Fun)
			// 链式接收者含调用时 selPath 不拼名字，语义属性仍按方法名识别。
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok && (sel.Sel.Name == "Checked" || sel.Sel.Name == "Expanded" || sel.Sel.Name == "Disabled" || sel.Sel.Name == "Label") {
				name = "." + sel.Sel.Name
			}
			if snapshotFace(name) {
				for _, arg := range call.Args {
					if !snapshotBinding(arg, initial, map[*ast.Object]bool{}) && snapshotReadsChanged(arg, changed, initial, map[*ast.Object]bool{}) {
						bad = append(bad, fmt.Sprintf("%s: SetChanged only reports OnChange; this face snapshots a pointer the handler edits - bind a signal or rebuild it with DynamicOn", fset.Position(call.Pos())))
						break
					}
				}
			}
			return true
		})
	}
	return bad
}

// writtenPointer 只认直接写 *p（括号不改变身份）；字段、切片与别名暂不做推断。
func writtenPointer(e ast.Expr) *ast.Object {
	if p, ok := e.(*ast.ParenExpr); ok {
		return writtenPointer(p.X)
	}
	star, ok := e.(*ast.StarExpr)
	if !ok {
		return nil
	}
	if id, ok := star.X.(*ast.Ident); ok {
		return id.Obj
	}
	return nil
}

// snapshotFace 只管可见文字与选择语义；动作参数、日志与固定文案不算刷新证据。
func snapshotFace(name string) bool {
	return name == "ui.Text" || name == "ui.Textf" || name == "kit.Numeric" ||
		strings.HasSuffix(name, ".Checked") || strings.HasSuffix(name, ".Expanded") ||
		strings.HasSuffix(name, ".Disabled") || strings.HasSuffix(name, ".Label")
}

// snapshotBinding 只放行整个属性参数的绑定；不能在 Get() 内也放过信号初值。
// 只认内核构造器与不可变局部别名，不凭变量名猜测信号类型。
func snapshotBinding(e ast.Expr, initial map[*ast.Object]ast.Expr, seen map[*ast.Object]bool) bool {
	switch x := e.(type) {
	case *ast.ParenExpr:
		return snapshotBinding(x.X, initial, seen)
	case *ast.FuncLit:
		return true
	case *ast.SelectorExpr:
		return x.Sel.Name == "Get"
	case *ast.Ident:
		if x.Obj != nil && !seen[x.Obj] {
			seen[x.Obj] = true
			if value, ok := initial[x.Obj]; ok {
				return snapshotBinding(value, initial, seen)
			}
		}
	case *ast.CallExpr:
		fun := x.Fun
		if indexed, ok := fun.(*ast.IndexExpr); ok {
			fun = indexed.X
		}
		if indexed, ok := fun.(*ast.IndexListExpr); ok {
			fun = indexed.X
		}
		name, _ := selPath(fun)
		return name == "ui.NewSignal" || name == "ui.NewSignalFunc" || name == "ui.NewMemo" || name == "ui.NewMemoFunc" || name == "kit.MirrorPtr"
	}
	return false
}

// snapshotReadsChanged 追装配时立即求值的表达式；func 是交给属性的绑定，不展开。
// 用解析器的变量身份而非名字追溯，避免同名局部量与另一函数的快照互相污染。
func snapshotReadsChanged(e ast.Expr, changed map[*ast.Object]bool, initial map[*ast.Object]ast.Expr, seen map[*ast.Object]bool) bool {
	if p, ok := e.(*ast.ParenExpr); ok {
		return snapshotReadsChanged(p.X, changed, initial, seen)
	}
	// Get 方法值是交给属性稍后调用的绑定；Get() 才是在装配期已经求出的快照。
	// 不沿方法值的接收者追进 NewSignal(*p)，否则会把信号的合法初值也算成外观快照。
	if sel, ok := e.(*ast.SelectorExpr); ok && sel.Sel.Name == "Get" {
		return false
	}
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		if _, binding := n.(*ast.FuncLit); binding {
			return false
		}
		// MirrorPtr 的初始化传指针本身，只有在求值追溯中才把它当作宿主来源。
		if call, ok := n.(*ast.CallExpr); ok {
			if name, _ := selPath(call.Fun); name == "kit.MirrorPtr" && len(call.Args) == 1 {
				if id, ok := call.Args[0].(*ast.Ident); ok && id.Obj != nil && changed[id.Obj] {
					found = true
				}
			}
		}
		if p, ok := n.(*ast.StarExpr); ok {
			if id, ok := p.X.(*ast.Ident); ok && id.Obj != nil && changed[id.Obj] {
				found = true
			}
		}
		if id, ok := n.(*ast.Ident); ok && id.Obj != nil && !seen[id.Obj] {
			seen[id.Obj] = true
			if value, ok := initial[id.Obj]; ok && snapshotReadsChanged(value, changed, initial, seen) {
				found = true
			}
		}
		return !found
	})
	return found
}

// 旧计数/选择快照必须报红，RadioGroup 透传、动作上报与真正的信号绑定不能被误伤。
func TestSetChangedSnapshot(t *testing.T) {
	const head = "package x\nimport \"github.com/egoist/mygo/ui\"\n"
	cases := []struct {
		name, body string
		want       int
	}{
		{"counter", `func A(p *int) { root := ui.Row(); root.Children(func() { kit.Numeric(strconv.Itoa(*p)) }); root.OnClick(func() { (*p)++; root.SetChanged() }) }`, 1},
		{"selection snapshot", `func A(p *int) { root := ui.Row(); on := *p == 1; b := ui.ButtonBase().Checked(on); b.OnClick(func() { *p = 1; root.SetChanged() }) }`, 1},
		{"snapshot alias", `func A(p *int) { root := ui.Row(); n := *p; text := strconv.Itoa(n); ui.Text(text); root.OnClick(func() { *p = 1; root.SetChanged() }) }`, 1},
		{"another island", `func A(p *int) { root := ui.Row(); ui.Dynamic(func() { ui.Text("fixed") }); ui.Textf("%d", *p); root.OnClick(func() { *p = 1; root.SetChanged() }) }`, 1},
		{"returned event", `func A(p *int) ui.Element { root := ui.Row(); b := ui.ButtonBase(); b.OnClick(func() { *p = 1; root.SetChanged() }); return root }`, 0},
		{"radio forwarding", `func A() ui.Element { root := ui.RadioGroup(func() {}); ui.RadioBase(sel, 1).OnChange(func() { root.SetChanged() }); return root }`, 0},
		{"bound counter", `func A(p *int) { root := ui.Row(); sig := kit.MirrorPtr(p); kit.Numeric(func() string { return strconv.Itoa(sig.Get()) }); root.OnClick(func() { (*p)++; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"bound selection", `func A(p *int) { root := ui.Row(); sig := kit.MirrorPtr(p); ui.ButtonBase().Checked(func() bool { return sig.Get() == 1 }); root.OnClick(func() { *p = 1; sig.Set(1); root.SetChanged() }) }`, 0},
		{"method binding", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); ui.ButtonBase().Checked(sig.Get); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"binding alias", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); get := (sig.Get); ui.ButtonBase().Checked(get); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"called getter snapshot", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); on := sig.Get(); ui.ButtonBase().Checked(on); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 1},
		{"chained handler", `func A(p *int) { root := ui.Row(); ui.ButtonBase().Checked(false).OnClick(func() { *p = 1; ui.Textf("%d", *p); root.SetChanged() }) }`, 0},
		{"chained snapshot", `func A(p *bool) { ui.ButtonBase().Checked(*p).OnClick(func() { *p = true; root.SetChanged() }) }`, 1},
		{"disabled snapshot", `func A(p *bool) { root := ui.Row(); ui.ButtonBase().Disabled(*p); root.OnClick(func() { *p = true; root.SetChanged() }) }`, 1},
		{"label snapshot", `func A(p *string) { root := ui.Row(); root.Label(*p); root.OnClick(func() { *p = "next"; root.SetChanged() }) }`, 1},
		{"direct signal binding", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); ui.ButtonBase().Checked(sig); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"signal alias binding", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); bound := sig; ui.ButtonBase().Checked(bound); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"generic signal binding", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal[bool](*p); ui.ButtonBase().Disabled(sig); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"memo binding", `func A(p *bool) { root := ui.Row(); sig := ui.NewSignal(*p); memo := ui.NewMemo(sig.Get); ui.ButtonBase().Checked(memo); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 0},
		{"mirror getter snapshot", `func A(p *bool) { root := ui.Row(); sig := kit.MirrorPtr(p); ui.ButtonBase().Disabled(sig.Get()); root.OnClick(func() { *p = true; sig.Set(*p); root.SetChanged() }) }`, 1},
		{"signal getter text snapshot", `func A(p *int) { root := ui.Row(); sig := ui.NewSignal(*p); ui.Textf("%d", sig.Get()); root.OnClick(func() { *p = 1; sig.Set(*p); root.SetChanged() }) }`, 1},
		{"reassigned local", `func A(p *bool) { root := ui.Row(); on := *p; on = false; ui.ButtonBase().Checked(on); root.OnClick(func() { *p = true; root.SetChanged() }) }`, 0},
		{"island snapshot", `func A(p *int) { root := ui.Row(); sig := kit.MirrorPtr(p); ui.DynamicOn(sig.Get, func(v int) { ui.Textf("%d", *p) }); root.OnClick(func() { *p = 1; sig.Set(1); root.SetChanged() }) }`, 0},
		{"another pointer", `func A(p, q *int) { root := ui.Row(); ui.Textf("%d", *q); root.OnClick(func() { *p = 1; root.SetChanged() }) }`, 0},
		{"shadowed pointer", `func A(p *int) { root := ui.Row(); root.Children(func() { p := new(2); ui.Textf("%d", *p) }); root.OnClick(func() { *p = 1; root.SetChanged() }) }`, 0},
		{"another function", `func A(p *int) { ui.Textf("%d", *p) }; func B(p *int) { root := ui.Row(); root.OnClick(func() { *p = 1; root.SetChanged() }) }`, 0},
		{"no notification", `func A(p *int) { ui.Textf("%d", *p); ui.ButtonBase().OnClick(func() { *p = 1 }) }`, 0},
	}
	ran := 0
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ran++
			fset, f := parse(t, head+tc.body)
			if got := checkSetChangedSnapshot(fset, f); len(got) != tc.want {
				t.Fatalf("got %d findings %q, want %d", len(got), got, tc.want)
			}
		})
	}
	// 同 TestRulesCatch：-run 把用例名筛没了不会自己红，只能靠表数着 ran。
	// （守卫清单的对账在 selfcheck_test.go，这里只钉住空跑。）
	if ran == 0 {
		t.Fatal("ran no case")
	}
}

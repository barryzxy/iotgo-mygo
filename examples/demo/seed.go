package main

import (
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
// 反射造参的三条约定：指针参数跨帧缓存在 App.holds（控件绑的就是指针，每帧新造
// 等于每帧失忆）；回调参数每帧现做闭包，捕获本轮的 Context；造不出来的类型
// （画笔、句柄）在 callable 阶段就把组件请出示例页，别到帧里再炸。
//
// 宿主自备的类型现在自己造得出：ui.Element 用卡片舞台的盒子当锚点，
// *ui.ScrollState 与 *ui.Router 直接 new（mygo 的文档就是用零值跟踪滚动位置），
// *ui.Bitmap 给一张真图——显示类组件对 nil 图像是 panic 而不是回退。
var (
	typeContext     = reflect.TypeOf((*ui.Context)(nil))
	typeElement     = reflect.TypeOf(ui.Element{})
	typeColor       = reflect.TypeOf(style.Color{})
	typeBitmap      = reflect.TypeOf((*ui.Bitmap)(nil))
	typeImageSource = reflect.TypeOf((*ui.ImageSource)(nil)).Elem()
	typeSVG         = reflect.TypeOf((*ui.SVG)(nil))
	typeTime        = reflect.TypeOf(time.Time{})
	typeDuration    = reflect.TypeOf(time.Duration(0))
	typeScroll      = reflect.TypeOf((*ui.ScrollState)(nil))
	typeRouter      = reflect.TypeOf((*ui.Router)(nil))
	typeHandle      = reflect.TypeOf((*ui.Handle)(nil))
)

// opaque 是仍然要问宿主借的类型：反射造不出来，含它的组件走目录页。
//
// *ui.Handle 不在里面：拿锚点元素 Bind 一个新句柄就是合法引用（feedback.FormError
// 的 Field 就要求非 nil）；但每次现造，绑定才能在本轮构建里成立。
var opaque = []reflect.Type{
	reflect.TypeOf((*ui.Painter)(nil)),
}

// words 是一般文本样例；图标名单独取真名，否则示例页画出一排空方块。
var words = []string{"Alpha", "Beta", "Gamma", "Delta", "Epsilon", "Zeta", "Eta", "Theta"}

// labels 是给「按钮文字」类参数的中文：这些名字几乎都是确认、翻页、关闭，
// 填 Alpha 会让对话框看着像坏了。
var labels = map[string]string{
	"prev": "上一页", "next": "下一页", "ok": "好的", "yes": "允许", "no": "不用",
	"cancel": "取消", "confirm": "确定", "close": "关闭", "more": "更多", "apply": "应用",
	"retry": "重试", "undo": "撤销", "clear": "清空", "save": "保存", "add": "添加",
	"remove": "移除", "done": "完成", "back": "返回", "all": "全部", "none": "都不选",
	"search": "搜索", "refresh": "刷新", "export": "导出", "install": "立即安装",
	"later": "以后再说", "dismiss": "知道了", "skip": "跳过", "open": "打开",
}

// seeder 造一个组件调用的实参。card 是本页内的序号，用来让同类参数错开取值，
// 免得十二张卡片长成一个样。
type seeder struct {
	app      *App
	c        *ui.Context
	key      string
	pkg      string
	anchor   ui.Element
	names    []string // 参数名，按除 c 之外的下标对齐
	types    []string // 参数类型文本，用来分辨 pages 是整数还是列表
	iconed   map[string]bool
	texts    map[string][]string // 造出来的文本 -> 填过的路径，供 panic 学到图标位
	oneBased bool                // 页码从 1 数（navigation.Pager 族）
	hasBound bool                // 签名里有 total/max/hi，value 就该落在它下面
	card     int

	// openPtr 记住本卡 overlay 件的窗口级开关：造它时起始给 false（关闭），
	// 交给卡片画一个「打开」按钮去翻它，别一加载就弹满屏遮罩把整页埋了。
	openPtr *bool

	// pool 与 poolN 记住「刚才那串选项」：choice 包普遍要求选中项必须在列表里
	// （slices.Contains），图表要求每个标签有一个值，各造一套必然对不上。
	pool  []string
	poolN int
	// listN 是「签名里第一个非数值列表的计划长度」：layout.Ratio 的 weights 排在
	// items 前面，只能从类型表里提前看到后面那串会有几条。
	listN int
	// pools 按参数名给每串列表留档，结构体字段才能指名要哪一串（见 seedpool.go）。
	pools map[string][]string
	// local 是「正在造的这串结构体列表」已造好的那几项：父项、上一条只能从这里
	// 往前找。不能顺手顶掉 pool，否则嵌套的数值列表会按半截的名单对齐。
	local []string
	// pending 是「等 pool 填了再说」的回调列表：form 组件的 *string 在 []string 前面，
	// 生成指针时 pool 还没建好，延迟到 slice() 设置 pool 后统一赋值。
	pending []func()
	// orphan 是 pending 的兜底：整张卡造完仍然没有列表可挑时（签名里只有指针参数，
	// 或那串列表压根没造出来），空串会让选择型校验直接拒收，不如给一个真文本。
	// 与 pending 不同，它跨结构体生效——Options 里的 *string 也该在走投无路时有值。
	orphan []func()
}

// at 是取参一路往下走的上下文：名字、取样序号、切片内序号、深度与路径。
//
// 名字必须一路传下去：结构体字段名（Options 的 Icon、Column 的 Title）比外层
// 参数名有用得多，早先只在顶层看名字，图标位填了标题、标题填了图标。
type at struct {
	hint string
	n    int
	el   int
	dep  int
	path string
}

// newSeeder 从注册表条目备好取参上下文。
func newSeeder(a *App, w comp, i int, anchor ui.Element) *seeder {
	c := ui.Current()
	names, types := paramHints(w.params)
	s := &seeder{
		app: a, c: c, key: w.pkg + "." + w.name, pkg: w.pkg, anchor: anchor, card: i,
		names: names, types: types,
		iconed: a.iconed[w.pkg+"."+w.name],
		texts:  map[string][]string{},
		pools:  map[string][]string{},
	}
	// Pager 与 Pagination 的页码从 1 数，PageIndicator、PagerDots 与 Paginated
	// 从 0 数；上游两套都有，区别只在签名里有没有一个整数 pages。
	for k, n := range names {
		if (n == "pages" || n == "totalPages") && isIntType(types[k]) {
			s.oneBased = true
		}
		if n == "total" || n == "max" || n == "hi" || n == "limit" || n == "goal" || n == "end" {
			s.hasBound = true
		}
	}
	s.listN = plannedList(names, types)
	return s
}

// plannedList 扫一遍参数类型表，找第一个非数值列表并算出 slice 会给它几条。
// 数值列表（[]float64、[]int）不算：它们自己就是要被对齐的那一边。
func plannedList(names, types []string) int {
	for k, ty := range types {
		et := strings.TrimPrefix(ty, "[]")
		if !strings.HasPrefix(ty, "[]") || isIntType(et) {
			continue
		}
		if k < len(names) && has(parts(names[k]), "days", "week", "weekday", "hours") {
			return 7
		}
		return 3
	}
	return 0
}

// argAt 取第 j 个实参（1 起，0 是 c）的上下文。
func (s *seeder) argAt(j int) at {
	hint := ""
	if j-1 < len(s.names) {
		hint = s.names[j-1]
	}
	return at{hint: hint, n: j, path: strconv.Itoa(j)}
}

// child 造下一层的上下文：字段名换掉提示词，取样序号往下乘，路径跟着拼。
func child(a at, name string, k int) at {
	return at{hint: name, n: a.n*17 + k + 1, el: a.el, dep: a.dep + 1, path: a.path + "." + name}
}

// elem 造切片元素：路径带上下标，元素之间才互不相同。
func elem(a at, i int) at {
	b := a
	b.n = a.n*17 + i + 1
	b.el = i
	b.path = a.path + "[" + strconv.Itoa(i) + "]"
	return b
}

// pick 是这一位的取样序号：卡片、参数与元素序号混合，值就有区分度。
func (a at) pick() int { return a.n*3 + a.el*7 }

// parts 把名字切成小写词元：IconName -> [icon name]，maxZoom -> [max zoom]。
func parts(hint string) []string {
	var out []string
	for _, f := range strings.FieldsFunc(hint, func(r rune) bool { return r == '_' || r == '-' || r == ' ' }) {
		var cur strings.Builder
		for _, r := range f {
			if unicode.IsUpper(r) {
				if cur.Len() > 0 {
					out = append(out, cur.String())
					cur.Reset()
				}
				cur.WriteRune(unicode.ToLower(r))
				continue
			}
			cur.WriteRune(r)
		}
		if cur.Len() > 0 {
			out = append(out, cur.String())
		}
	}
	return out
}

// has 报告词元里是否命中其中之一。用整词匹配而不是 Contains："pages" 里含
// "page"、"values" 里含 "alu"，子串猜法会把页码规则套到计数上。
func has(ps []string, ws ...string) bool {
	for _, p := range ps {
		for _, w := range ws {
			if p == w {
				return true
			}
		}
	}
	return false
}

// isIntType 认参数类型文本是不是整数，用来分辨 pages []string 与 pages int。
func isIntType(t string) bool {
	t = strings.TrimPrefix(t, "*")
	return strings.HasPrefix(t, "int") || strings.HasPrefix(t, "uint") ||
		strings.HasPrefix(t, "float") || t == "byte" || t == "rune"
}

// ok 递归判断类型造不造得出来，与 value 的分支一一对应。
func (s *seeder) ok(t reflect.Type, a at) bool {
	if t == typeColor || t == typeBitmap || t == typeTime || t == typeDuration ||
		t == typeImageSource || t == typeSVG || t == typeElement || t == typeScroll || t == typeRouter ||
		t == typeHandle {
		return true
	}
	for _, o := range opaque {
		if t == o {
			return false
		}
	}
	switch t.Kind() {
	case reflect.Bool, reflect.String, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return true
	case reflect.Ptr:
		if t == typeContext {
			return true
		}
		return s.ok(t.Elem(), a)
	case reflect.Slice, reflect.Array:
		return a.dep < 4 && s.ok(t.Elem(), elem(a, 0))
	case reflect.Map:
		return a.dep < 4 && s.ok(t.Key(), a) && s.ok(t.Elem(), a)
	case reflect.Struct:
		return true
	case reflect.Func:
		if t.IsVariadic() {
			return false
		}
		for i := 0; i < t.NumIn(); i++ {
			if !s.ok(t.In(i), child(a, "in", i)) {
				return false
			}
		}
		for i := 0; i < t.NumOut(); i++ {
			if !s.ok(t.Out(i), child(a, "out", i)) {
				return false
			}
		}
		return true
	case reflect.Interface:
		return t.NumMethod() == 0
	}
	return false
}

// value 造出 t 的一个实参；ok=false 与 callable 的判断一致，属于兜底。
func (s *seeder) value(t reflect.Type, a at) (reflect.Value, bool) {
	switch t {
	case typeContext:
		return reflect.ValueOf(s.c), true
	case typeElement:
		return reflect.ValueOf(s.anchor), true
	case typeColor:
		return reflect.ValueOf(theme.SeriesColor(s.c, a.pick())), true
	case typeBitmap:
		return reflect.ValueOf(demoBitmap()), true
	case typeImageSource:
		return reflect.ValueOf(icon.Must(s.glyph(a))), true
	case typeSVG:
		// *ui.SVG 只有私有字段，反射 new 出来是一张 doc 为空的图标，画到 paint 就
		// 空指针崩溃（icon.View 之类）；和 ImageSource 一样发一张真图标才安全。
		return reflect.ValueOf(icon.Must(s.glyph(a))), true
	case typeTime:
		return reflect.ValueOf(s.when(a)), true
	case typeDuration:
		return reflect.ValueOf(time.Duration(120+a.pick()%7*60) * time.Millisecond), true
	case typeScroll:
		return s.held(t, a, func() any {
			// TODO(mygo 1.0): a ui.ScrollState is made with ui.NewScrollState() and bound with .TrackScroll(state); read its X(), Y(), MaxX() and MaxY(), and scroll with state.ScrollTo(x, y) (math.MaxFloat32 is the end)
			return new(ui.ScrollState)
		}), true
	case typeRouter:
		return s.held(t, a, func() any { return ui.NewRouter("/demo/one") }), true
	case typeHandle:
		// TODO(mygo 1.0): ui.Handle is gone: an ui.Element lasts as long as the element; keep it with .Ref(&el)
		h := new(ui.Handle)
		s.anchor.Bind(h) // 绑到舞台盒子：控件拿到的是一个真存在的元素
		return reflect.ValueOf(h), true
	}
	for _, o := range opaque {
		if t == o {
			return reflect.Value{}, false
		}
	}
	switch t.Kind() {
	case reflect.String:
		// 走 text 而不是直接 ValueOf(str)：具名字符串枚举（motion.BlurDirection、
		// fx.GlowMode）Set 裸 string 会当场 panic。
		return s.text(t, a), true
	case reflect.Bool:
		// 顶层开关给 on 才看得出状态；切片里的 bool 只有第一条为真，因为
		// shop.Tracking 这类校验要求「已完成的排在前面」。
		return reflect.ValueOf(a.el == 0), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return s.number(t, a), true
	case reflect.Float32, reflect.Float64:
		return s.real(t, a), true
	case reflect.Ptr:
		return s.pointer(t, a)
	case reflect.Slice:
		return s.slice(t, a)
	case reflect.Array:
		sv := reflect.New(t).Elem()
		for i := 0; i < t.Len(); i++ {
			v, ok := s.value(t.Elem(), elem(a, i))
			if !ok {
				return reflect.Value{}, false
			}
			sv.Index(i).Set(v)
		}
		return sv, true
	case reflect.Map:
		return s.table(t, a)
	case reflect.Struct:
		sv := reflect.New(t).Elem()
		pool, poolN := s.pool, s.poolN // 字段之间互为选项，出去不能影响兄弟参数
		pend := s.pending
		s.pending = nil // 结构体内部的 pending 不外流
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" {
				continue // 未导出字段留零值：Options 的可选性就在这里
			}
			v, ok := s.value(f.Type, child(a, f.Name, i))
			if ok {
				// TODO(mygo 1.0): .Set is not in 1.0: see docs/ui/migration.md
				sv.Field(i).Set(v)
			}
		}
		s.pool, s.poolN = pool, poolN
		s.pending = pend
		return sv, true
	case reflect.Func:
		return s.slot(t, a)
	case reflect.Interface:
		if t.NumMethod() != 0 {
			return reflect.Value{}, false
		}
		return reflect.ValueOf(words[a.pick()%len(words)]), true
	}
	return reflect.Value{}, false
}

// held 让宿主状态类参数跨帧存活：滚动位置与路由被控件写，每帧新造等于每帧归零。
func (s *seeder) held(t reflect.Type, a at, build func() any) reflect.Value {
	key := s.key + "#" + a.path
	if held, ok := s.app.holds[key]; ok {
		return reflect.ValueOf(held)
	}
	v := reflect.ValueOf(build())
	s.app.holds[key] = v.Interface()
	return v
}

package main

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/display"
	"github.com/barryzxy/iotgo-mygo/layout"
	"github.com/barryzxy/iotgo-mygo/navigation"
	"github.com/barryzxy/iotgo-mygo/theme"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/ui"
)

// 反射造参的三条约定：指针参数跨帧缓存在 App.holds（控件绑的就是指针，每帧新造
// 等于每帧失忆）；回调参数每帧现做闭包，捕获本轮的 Context；造不出来的类型
// （自备元素、路由、画笔）在 callable 阶段就把组件请出示例页，别到帧里再炸。
var (
	typeContext  = reflect.TypeOf((*ui.Context)(nil))
	typeElement  = reflect.TypeOf(ui.Element{})
	typeColor    = reflect.TypeOf(ui.Color{})
	typeBitmap   = reflect.TypeOf((*ui.Bitmap)(nil))
	typeTime     = reflect.TypeOf(time.Time{})
	typeDuration = reflect.TypeOf(time.Duration(0))
)

// opaque 是必须问宿主借的类型：反射造不出来，含它的组件走目录页。
var opaque = []reflect.Type{
	reflect.TypeOf((*ui.Router)(nil)),
	reflect.TypeOf((*ui.ScrollState)(nil)),
	reflect.TypeOf((*ui.Painter)(nil)),
	reflect.TypeOf((*ui.Handle)(nil)),
	reflect.TypeOf(ui.Element{}),
}

// words 是字符串样例；图标类的 hint 单独取真名，否则示例页会画出一排空方块。
var words = []string{"Alpha", "Beta", "Gamma", "Delta"}

var glyphs = []string{"activity", "search", "settings", "heart", "bell", "star", "palette", "sparkles"}

// seeder 造一个组件调用的实参。card 是本页内的序号，用来让同类参数错开取值，
// 免得十二张卡片长成一个样。
type seeder struct {
	app   *App
	c     *ui.Context
	key   string
	hints []string
	card  int
}

// pick 是这一位的取样序号：卡片与参数下标混合，值就有区分度。
func (s *seeder) pick(idx int) int { return s.card*3 + idx*2 }

// hint 是参数的首名。demogen 把参数表写成了文本，反射看不到名字，只能这么还原。
func (s *seeder) hint(idx int) string {
	if idx-1 >= len(s.hints) {
		return ""
	}
	return strings.ToLower(s.hints[idx-1])
}

// ok 递归判断类型造不造得出来，与 value 的分支一一对应。
func (s *seeder) ok(t reflect.Type, depth int) bool {
	if t == typeColor || t == typeBitmap || t == typeTime || t == typeDuration {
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
		return s.ok(t.Elem(), depth)
	case reflect.Slice, reflect.Array:
		return depth < 4 && s.ok(t.Elem(), depth+1)
	case reflect.Map:
		return depth < 4 && s.ok(t.Key(), depth+1) && s.ok(t.Elem(), depth+1)
	case reflect.Struct:
		return true
	case reflect.Func:
		// 只接没有返回值的 func() 与 func(int)：这两类是内容插槽与列表行。
		if t.NumOut() != 0 {
			return false
		}
		return t.NumIn() == 0 || (t.NumIn() == 1 && t.In(0).Kind() == reflect.Int)
	case reflect.Interface:
		return t.NumMethod() == 0
	}
	return false
}

// value 造出 t 的一个实参；ok=false 与 callable 的判断一致，属于兜底。
func (s *seeder) value(t reflect.Type, depth, idx int) (reflect.Value, bool) {
	switch t {
	case typeContext:
		return reflect.ValueOf(s.c), true
	case typeColor:
		return reflect.ValueOf(theme.SeriesColor(s.c, s.pick(idx))), true
	case typeBitmap:
		return reflect.Zero(t), true // 图像留空，显示件会退回首字母或占位图形
	case typeTime:
		return reflect.ValueOf(time.Now().Add(time.Duration(s.pick(idx)+1) * 8 * time.Hour)), true
	case typeDuration:
		return reflect.ValueOf(time.Duration(120+s.pick(idx)*40) * time.Millisecond), true
	}
	for _, o := range opaque {
		if t == o {
			return reflect.Value{}, false
		}
	}
	switch t.Kind() {
	case reflect.String:
		return reflect.ValueOf(s.str(t, s.hint(idx), idx)), true
	case reflect.Bool:
		return reflect.ValueOf(true), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return s.number(t, s.hint(idx), idx), true
	case reflect.Float32, reflect.Float64:
		return s.real(t, s.hint(idx), idx), true
	case reflect.Ptr:
		return s.pointer(t, depth, idx)
	case reflect.Slice:
		return s.slice(t, depth, idx)
	case reflect.Array:
		sv := reflect.New(t).Elem()
		for i := 0; i < t.Len(); i++ {
			v, ok := s.value(t.Elem(), depth+1, idx*31+i)
			if !ok {
				return reflect.Value{}, false
			}
			sv.Index(i).Set(v)
		}
		return sv, true
	case reflect.Map:
		if depth >= 4 || (t.Key().Kind() != reflect.String && t.Key().Kind() != reflect.Int) {
			return reflect.Value{}, false
		}
		m := reflect.MakeMapWithSize(t, 2)
		for i := 0; i < 2; i++ {
			key, ok := s.value(t.Key(), depth+1, i)
			if !ok {
				return reflect.Value{}, false
			}
			if t.Key().Kind() == reflect.Int {
				key = reflect.ValueOf(i)
			}
			val, ok := s.value(t.Elem(), depth+1, idx*7+i)
			if !ok {
				continue
			}
			m.SetMapIndex(key, val)
		}
		return m, true
	case reflect.Struct:
		sv := reflect.New(t).Elem()
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" {
				continue // 未导出字段留零值：Options 的可选性就在这里
			}
			v, ok := s.value(f.Type, depth+1, i+1)
			if ok {
				sv.Field(i).Set(v)
			}
		}
		return sv, true
	case reflect.Func:
		return s.slot(t)
	case reflect.Interface:
		if t.NumMethod() != 0 {
			return reflect.Value{}, false
		}
		return reflect.ValueOf(words[s.pick(idx)%len(words)]), true
	}
	return reflect.Value{}, false
}

// str 按参数名挑样例文本：图标名要真名，URL、邮箱、字体栈这些也有约定形状。
func (s *seeder) str(t reflect.Type, hint string, idx int) string {
	n := s.pick(idx)
	switch {
	case strings.Contains(hint, "icon"), strings.Contains(hint, "glyph"), strings.Contains(hint, "lucide"):
		return glyphs[n%len(glyphs)]
	case strings.Contains(hint, "hex"):
		return "3B82F6"
	case strings.Contains(hint, "color"), strings.Contains(hint, "background"):
		return "#3B82F6"
	case strings.Contains(hint, "url"), strings.Contains(hint, "href"), strings.Contains(hint, "link"):
		return "https://example.com/docs"
	case strings.Contains(hint, "email"), strings.Contains(hint, "mail"):
		return "demo@example.com"
	case strings.Contains(hint, "phone"), strings.Contains(hint, "tel"):
		return "+86 138 0000 0000"
	case strings.Contains(hint, "font"):
		return "system-ui"
	case strings.Contains(hint, "path"), strings.Contains(hint, "file"):
		return "examples/demo/main.go"
	case strings.Contains(hint, "currency"):
		return "¥"
	case strings.Contains(hint, "unit"), strings.Contains(hint, "suffix"):
		return "%"
	case strings.Contains(hint, "format"):
		return "%.1f"
	case strings.Contains(hint, "version"):
		return "v0.3.0"
	case strings.Contains(hint, "password"), strings.Contains(hint, "secret"):
		return "••••••••"
	case hint == "query", strings.Contains(hint, "placeholder"), strings.Contains(hint, "search"):
		return "搜索组件"
	case strings.Contains(hint, "text"), strings.Contains(hint, "body"), strings.Contains(hint, "content"):
		return "组件库的示例由反射自动渲染，卡片里是活的控件。"
	}
	return words[n%len(words)]
}

// number 按参数名给量级：计数给 4，尺寸给像素，页码给 1，其余给小整数。
func (s *seeder) number(t reflect.Type, hint string, idx int) reflect.Value {
	n := s.pick(idx)
	v := 4
	switch {
	case t.Name() != "" && t.PkgPath() != "":
		// 具名整数类型是枚举：档位数量从目录里的常量名推，取值循环取。
		c := enumCount(t)
		if c <= 0 {
			c = 1
		}
		v = n % c
	case strings.Contains(hint, "size"), strings.Contains(hint, "width"), strings.Contains(hint, "height"):
		v = 160
	case strings.Contains(hint, "page"), strings.Contains(hint, "index"), strings.Contains(hint, "current"):
		v = 0
	case strings.Contains(hint, "max"), strings.Contains(hint, "limit"), strings.Contains(hint, "count"):
		v = 5
	case strings.Contains(hint, "step"), strings.Contains(hint, "columns"), strings.Contains(hint, "rows"):
		v = 3
	}
	return reflect.ValueOf(v).Convert(t)
}

// real 按参数名给浮点：比例类给 0 到 1 之间的档位，尺寸类给像素，图表给倍数。
func (s *seeder) real(t reflect.Type, hint string, idx int) reflect.Value {
	n := s.pick(idx)
	f := 0.62
	switch {
	case strings.Contains(hint, "ratio"), strings.Contains(hint, "aspect"), strings.Contains(hint, "scale"),
		strings.Contains(hint, "zoom"):
		f = 1.4
	case strings.Contains(hint, "width"), strings.Contains(hint, "height"), strings.Contains(hint, "size"),
		strings.Contains(hint, "min"), strings.Contains(hint, "radius"):
		f = 180
	case strings.Contains(hint, "gap"), strings.Contains(hint, "spacing"), strings.Contains(hint, "opacity"):
		f = 0.35
	case strings.Contains(hint, "rating"), strings.Contains(hint, "stars"):
		f = 4
	case strings.Contains(hint, "delta"), strings.Contains(hint, "value"), strings.Contains(hint, "amount"):
		f = 24.5
	case strings.Contains(hint, "hz"), strings.Contains(hint, "freq"):
		f = 440
	}
	f += float64(n%4) * 0.07 // 同页错开一点，进度条不会十二根一样长
	if strings.Contains(hint, "progress") {
		f = math.Min(f, 0.95)
	}
	return reflect.ValueOf(f).Convert(t)
}

// pointer 造绑定型参数：同一个组件的同一个位置每帧拿到同一个指针，控件才有状态。
func (s *seeder) pointer(t reflect.Type, depth, idx int) (reflect.Value, bool) {
	if t == typeContext {
		return reflect.ValueOf(s.c), true
	}
	key := fmt.Sprintf("%s#%d", s.key, idx)
	if held, ok := s.app.holds[key]; ok {
		return reflect.ValueOf(held), true
	}
	if !s.ok(t.Elem(), depth+1) {
		return reflect.Value{}, false
	}
	pv := reflect.New(t.Elem())
	if v, ok := s.value(t.Elem(), depth+1, idx); ok {
		pv.Elem().Set(v)
	} else {
		pv.Elem().Set(reflect.Zero(t.Elem()))
	}
	s.app.holds[key] = pv.Interface()
	return pv, true
}

// slice 造列表参数。三到五个元素足够看出效果；数值序列给一条正弦，图表才有形状。
func (s *seeder) slice(t reflect.Type, depth, idx int) (reflect.Value, bool) {
	if depth >= 4 {
		return reflect.MakeSlice(t, 0, 0), true
	}
	kind := t.Elem().Kind()
	n := 3
	switch kind {
	case reflect.Float32, reflect.Float64:
		n = 8
	case reflect.Bool:
		n = 2
	}
	sv := reflect.MakeSlice(t, n, n)
	for i := 0; i < n; i++ {
		if kind == reflect.Float32 || kind == reflect.Float64 {
			// 图表、进度、波形都吃序列，一条 8 点的正弦比八个 0.62 好懂得多。
			sv.Index(i).SetFloat(40 + 32*math.Sin(float64(i)/8*2*math.Pi+float64(idx)))
			continue
		}
		v, ok := s.value(t.Elem(), depth+1, idx*31+i)
		if !ok {
			return reflect.Value{}, false
		}
		sv.Index(i).Set(v)
	}
	return sv, true
}

// slot 造回调参数：内容插槽画一行文字，行回调带上行号，便于看清组件调了几次。
func (s *seeder) slot(t reflect.Type) (reflect.Value, bool) {
	if t.NumOut() != 0 {
		return reflect.Value{}, false
	}
	c := s.c
	if t.NumIn() == 1 {
		if t.In(0).Kind() != reflect.Int {
			return reflect.Value{}, false
		}
		return reflect.MakeFunc(t, func(args []reflect.Value) []reflect.Value {
			i, _ := args[0].Interface().(int)
			ui.Text(c, fmt.Sprintf("%s 第 %d 项", words[i%len(words)], i+1)).SingleLine()
			return nil
		}), true
	}
	if t.NumIn() != 0 {
		return reflect.Value{}, false
	}
	return reflect.MakeFunc(t, func([]reflect.Value) []reflect.Value {
		typography.Caption(c, "插槽内容").TextColor(c.Theme().TextMuted)
		return nil
	}), true
}

// demoPage 是示例页：一屏十二张活卡片，底部翻页。
func (a *App) demoPage(c *ui.Context) {
	list := a.filtered()
	page, pages, from, to := a.bounds(len(list))
	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		layout.PageHeader(c, "组件示例", layout.PageHeaderOptions{
			Subtitle: fmt.Sprintf("%d 个可自动渲染的导出件 · 第 %d/%d 页 · 造不出参数的只在目录页",
				len(a.items), page, pages),
			Actions: func() {
				display.Badge(c, a.pkgLabel(), display.BadgeOptions{})
			},
		}).Shrink(0)
		items := make([]func(), 0, to-from)
		for i, w := range list[from:to] {
			w, n := w, from+i
			items = append(items, func() { a.card(c, w, n) })
		}
		layout.ScrollArea(c, func() {
			if len(items) == 0 {
				ui.Text(c, "没有匹配的导出件").TextColor(c.Theme().TextMuted)
				return
			}
			layout.AutoGrid(c, 360, items)
		}).Grow(1).MinHeight(0)
		if pages > 1 {
			ui.Row(c).FillWidth().Shrink(0).Justify(ui.Center).Children(func() {
				c.Key("demo/pager")
				navigation.Pager(c, "示例分页", &a.page, pages, navigation.PagerOptions{})
			})
		}
	})
}

// card 是一张组件卡片：名字、签名、说明，下面是不定高也不会串页的舞台。
func (a *App) card(c *ui.Context, w comp, i int) {
	t := c.Theme()
	ui.Column(c).FillWidth().Gap(t.Space(2)).Padding(t.Space(3)).Radius(t.Radius).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
			display.Tag(c, w.pkg, display.TagOptions{})
			typography.Title(c, w.name)
		})
		if w.doc != "" {
			typography.Caption(c, w.doc).TextColor(t.TextMuted).Wrap()
		}
		ui.Text(c, w.pkg+"("+w.params+")").Font(theme.MonoFont()).FontSize(t.Rem(0.78)).
			TextColor(t.TextMuted).Wrap()
		a.stage(c, w, i)
	})
}

// stage 在固定高度的盒子里调用组件：自动造参的件可能撑到几千像素，夹住才不串页。
func (a *App) stage(c *ui.Context, w comp, i int) {
	t := c.Theme()
	key := w.pkg + "." + w.name
	box := ui.Box(c).FillWidth().Height(t.Space(46)).Clip().Padding(t.Space(1)).
		Background(t.Background).Border(1, t.Border).Radius(t.Radius)
	if why, bad := a.broken[key]; bad {
		box.Children(func() { a.placeholder(c, why) })
		return
	}
	if a.halted {
		return // 本轮绘制栈已经不干净，后面的卡片等下一帧。
	}
	// 组件在 box.Children 里画；panic 会让 mygo 跳过还原父节点那一步（element.go 里
	// 那句 c.parent = saved 没加 defer），所以补的说明只能画回同一个 box。
	// 绘制栈脏到本轮结束：下一帧开头 c.parent 会重置回 root，因此只要再约一帧。
	skip := ""
	why := guard(func() { box.Children(func() { skip = a.invoke(c, w, i) }) })
	switch {
	case why != "":
		a.broken[key], a.halted = why, true
		a.note(key + " " + why)
		box.Children(func() { a.placeholder(c, why) })
		c.Invalidate()
	case skip != "":
		a.broken[key] = skip
		box.Children(func() { a.placeholder(c, skip) })
	}
}

// invoke 用反射调用一个组件，返回造不出来的那位参数（空串表示调用已成）。
// 组件画进当前父节点就走，返回值不接。
func (a *App) invoke(c *ui.Context, w comp, i int) string {
	v := reflect.ValueOf(w.fn)
	t := v.Type()
	s := &seeder{app: a, c: c, key: w.pkg + "." + w.name, hints: paramHints(w.params), card: i}
	args := make([]reflect.Value, 0, t.NumIn())
	args = append(args, reflect.ValueOf(c))
	for j := 1; j < t.NumIn(); j++ {
		val, ok := s.value(t.In(j), 0, j)
		if !ok {
			return "参数 " + t.In(j).String() + " 造不出来"
		}
		args = append(args, val)
	}
	v.Call(args)
	return ""
}

// guard 把 panic 变成一句原因文本。上游把参数校验写成 panic，一个件炸了
// 不能带走整页，所以每张卡片自己兜住。
func guard(fn func()) (why string) {
	defer func() {
		if p := recover(); p != nil {
			why = fmt.Sprint(p)
		}
	}()
	fn()
	return ""
}

// placeholder 说明这张卡片为什么没有活组件。
func (a *App) placeholder(c *ui.Context, why string) {
	t := c.Theme()
	ui.Row(c).FillWidth().Gap(t.Space(2)).AlignItems(ui.Center).Children(func() {
		display.Badge(c, "未渲染", display.BadgeOptions{Variant: display.BadgeWarning})
		ui.Text(c, why).FontSize(t.Rem(0.85)).TextColor(t.TextMuted).Wrap()
	})
}

// paramHints 从注册表的参数表文本取出每个参数的首名。demogen 用「名 类型」拼串、
// 参数之间以「; 」分隔，因此按分隔符切开后取第一个字段即可。
func paramHints(params string) []string {
	var out []string
	for _, g := range strings.Split(params, "; ") {
		if g == "" {
			continue
		}
		out = append(out, strings.TrimSuffix(strings.Fields(g)[0], ","))
	}
	return out
}

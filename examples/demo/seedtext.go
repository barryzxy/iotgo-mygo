package main

import (
	"image"
	"image/color"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/typography"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 本文件是取参的「值」那一半：seed.go 管递归与类型分发，这里管一个名字该
// 填什么样的文本、数字、序列与回调。拆开纯粹是因为一个文件装不下：按参数名
// 给值的规则太多，全塞在 seed.go 里会过 archtest 的单文件行数上限。

// glyph 从内置图标里挑一个真名。库里几乎每个显示件都要图标名，填错就是整张卡片。
func (s *seeder) glyph(a at) string {
	names := icon.Names()
	return names[a.pick()%len(names)]
}

// when 按名字给过去或将来的时刻：倒计时要未来，"needs a past start" 要过去。
//
// 同一列表里的时刻要递增：datetime.Agenda、devtools.Deploys 这类校验喊的是
// 「sorted order」，三条相同或乱序的过去时刻直接让卡片占位。a.el 每加一条就
// 往后推三天，既是过去又严格递增。过去式的字段名（started、createdAt）取词干
// 匹配，整词匹配认不得它们。
func (s *seeder) when(a at) time.Time {
	ps := parts(a.hint)
	if hasStem(ps, "start", "begin", "began", "since", "from", "sent", "creat", "last",
		"born", "birth", "launch", "join", "expir", "finish", "read", "updat", "close", "complet") {
		return time.Now().AddDate(0, 0, -(30 - a.el*3))
	}
	return time.Now().AddDate(0, 0, a.pick()%7+1+a.el)
}

// hasStem 按词前缀匹配：字段名普遍写作 started、createdAt、sentAt，整词匹配
// 认不得这些时态与后缀。只在「时间词干」这类宽口径场景用，页码规则一类仍走 has。
func hasStem(ps []string, ws ...string) bool {
	for _, p := range ps {
		for _, w := range ws {
			if strings.HasPrefix(p, w) {
				return true
			}
		}
	}
	return false
}

// text 造字符串参数，顺带照顾具名字符串枚举：`type GlowMode string` 这类字段
// 反射直接 Set 一个裸 string 会报 "value of type string is not assignable"，
// 整张卡片就没了。能数出常量族时按库的命名约定给档位名，画出来才是合法档位。
func (s *seeder) text(t reflect.Type, a at) reflect.Value {
	// 先问「这一位是不是从列表里选」：选中的文本必须与列表里那一项逐字相同，
	// 重新造一个只会让 slices.Contains 校验把卡片拦在占位上。
	if v, ok := s.choice(a); ok && !s.wantsIcon(a) {
		return reflect.ValueOf(v).Convert(t)
	}
	v := s.str(a)
	// 已经学到要填图标名的位不抢：那边非法定档位的报错比枚举常量有用。
	if t.Name() != "" && t.PkgPath() != "" && !s.wantsIcon(a) {
		if name, ok := enumText(t, a); ok {
			v = name
		}
	}
	return reflect.ValueOf(v).Convert(t)
}

// wantsIcon 问「这一位是不是被学到要填图标名」。图标名只能靠组件自己报，
// 参数名里出现的 mark、name 之类既可能是图标也可能是设备名，猜不得。
func (s *seeder) wantsIcon(a at) bool {
	return s.iconed[a.path]
}

// str 按参数名挑样例文本：图标名要真名，URL、邮箱、字体栈这些也有约定形状。
//
// 切片元素一律带序号后缀：库里一半以上的校验在喊 distinct / repeated / no twins，
// 三条 "Alpha" 直接让整张卡片停在占位上。
func (s *seeder) str(a at) string {
	ps := parts(a.hint)
	// Mermaid 的 source 必须是真 mermaid 文本，反射给的随机词会被 pele 判成非法图类型。
	if v, ok := sampleSource(s.key, a.hint); ok {
		return v
	}
	if s.wantsIcon(a) || has(ps, "icon", "glyph", "lucide") {
		out := s.glyph(a)
		s.texts[out] = append(s.texts[out], a.path)
		return out
	}
	// 收件人那几位要邮箱形状：mail.Recipients 拿 net/mail.ParseAddress 逐条校验，
	// "Alpha" 与带空格后缀的 "Alpha 2" 都过不了，所以序号写进本地部分后直接返回。
	if a.dep == 0 && has(ps, "to", "cc", "bcc", "recipients", "emails", "invites", "attendees") {
		out := "demo"
		if a.el > 0 {
			out += strconv.Itoa(a.el + 1)
		}
		out += "@example.com"
		s.texts[out] = append(s.texts[out], a.path)
		return out
	}
	out := words[a.pick()%len(words)]
	switch {
	case len(ps) == 1 && labels[ps[0]] != "":
		out = labels[ps[0]]
	case has(ps, "keys", "hotkey"):
		// 快捷键位给一个真能解析的键串，ShortcutButton/Hotkey/KeyTable 才画得出键帽、按得响。
		out = "mod+shift+k"
	case has(ps, "hex"):
		out = "3B82F6"
	case has(ps, "color", "background", "tint", "stroke", "fill"):
		out = "#3B82F6"
	case has(ps, "url", "href", "link"):
		out = "https://example.com/docs"
	case has(ps, "email", "mail"):
		out = "demo@example.com"
	case has(ps, "phone", "tel"):
		out = "+86 138 0000 0000"
	case has(ps, "font"):
		out = "system-ui"
	case has(ps, "path", "file"):
		out = "examples/demo/main.go"
	case has(ps, "currency"):
		out = "¥"
	case has(ps, "unit", "suffix", "prefix"):
		out = "%"
	case has(ps, "format", "fmt"):
		// %v 对任何实参都成立，不会是 "bad verb"，也不会像 %.1f 那样把字符串截断。
		out = "%v"
	case has(ps, "version", "release"):
		out = "v0.3.0"
	case has(ps, "password", "secret"):
		out = "••••••••"
	case has(ps, "query", "placeholder", "search"):
		out = "搜索组件"
	case has(ps, "text", "body", "content", "description", "summary", "message", "note", "caption"):
		out = "组件库的示例由反射自动渲染，卡片里是活的控件。"
	}
	if a.el > 0 {
		// 图标位不能加后缀（名字得原样），其余都加：元素之间必须互不相同。
		out += " " + strconv.Itoa(a.el+1)
	}
	// 每一位文本都记下路径：组件报 "no icon X" 时才认得出是哪一位填错了。
	s.texts[out] = append(s.texts[out], a.path)
	return out
}

// number 按名字给量级：下标类给 0，列表规模给 3，尺寸给像素，其余给 1。
//
// 兜底值很讲究：旧实现给 4，而自动造出来的列表只有 3 个元素，于是成批的
// "index out of range"；给 1 既不越界，也满足 "needs a row count" 这类非零要求。
func (s *seeder) number(t reflect.Type, a at) reflect.Value {
	ps := parts(a.hint)
	v := 1
	switch {
	case t.Name() != "" && t.PkgPath() != "":
		// 具名整数类型是枚举：档位数量从目录里的常量名推，取值循环取。
		c := enumCount(t)
		if c <= 0 {
			c = 1
		}
		v = a.pick() % c
	case a.el > 0 && has(ps, "start", "begin", "from", "offset"):
		v = a.el * 30 // 章节、字幕、轨迹都得「递增且不重叠」，给 0 就是全部挤在一起
	case a.el > 0 && has(ps, "end", "finish", "to", "until"):
		v = a.el*30 + 20
	case has(ps, "page") && s.oneBased:
		v = 1
	case has(ps, "index", "i", "current", "selected", "chosen", "picked", "active",
		"open", "at", "start", "from", "to", "row", "col", "tab", "option", "shown", "cursor"):
		v = 0
	case has(ps, "size"):
		v = 25 // data.TableFooter 只认 10/25/50 这几个档位
	case has(ps, "width", "height", "px", "dip", "radius"):
		v = 160
	case has(ps, "bpm", "hr", "heartrate", "aqi", "humidity", "battery", "charge", "brightness"):
		v = 72
	case has(ps, "steps", "calories", "kcal"):
		v = 4200
	case has(ps, "year"):
		v = 2026
	case has(ps, "status", "code"):
		v = 200
	case has(ps, "percent", "progress", "opacity", "share"):
		v = 62
	case has(ps, "rating", "stars"):
		v = 4
	case has(ps, "delay", "timeout", "ms", "seconds", "minutes", "hours", "duration"):
		v = 240
	case has(ps, "port"):
		v = 8080
	case has(ps, "need", "next", "goal", "target", "total", "max", "limit", "capacity"):
		v = 6 // 得大于 xp/done，否则 "0 <= xp < need" 一类校验收不住
	case has(ps, "n", "count", "steps", "rows", "cols", "columns", "depth", "bands",
		"marks", "attempts", "players", "items", "series", "goals", "levels"):
		v = 3
	case has(ps, "value", "cur", "xp", "done", "used", "elapsed", "read", "votes",
		"likes", "views", "shares"):
		v = 0
	}
	return reflect.ValueOf(v).Convert(t)
}

// real 按名字给浮点：比例类落在 0 到 1，尺寸类给像素，带 total 的签名里 value
// 必须小于它，所以给小值而不是 42.5。
//
// 区间端点要成对看：库里的校验是「finite lo < hi」，两边都给 0.62 就是整张卡片。
// 递增的序列（章节时间轴、字幕 cue）同理，端点相同会被判成重叠。
func (s *seeder) real(t reflect.Type, a at) reflect.Value {
	ps := parts(a.hint)
	f := 0.62
	switch {
	case a.el > 0 && has(ps, "start", "begin", "from", "offset"):
		f = float64(a.el) * 30
	case a.el > 0 && has(ps, "end", "finish", "to", "until"):
		f = float64(a.el)*30 + 20
	case has(ps, "zoom", "scale", "magnify") && has(ps, "min", "low", "lo"):
		f = 0.5
	case has(ps, "zoom", "scale", "magnify") && has(ps, "max", "high", "hi"):
		f = 2
	case has(ps, "lo", "low", "min", "floor", "from", "start"):
		f = 0
	case has(ps, "hi", "high", "max", "ceiling", "cap", "to", "end"):
		f = 100
	case has(ps, "step", "interval"):
		f = 1
	case has(ps, "ratio", "aspect", "ar"):
		f = 1.6
	case has(ps, "zoom", "scale", "magnify"):
		f = 1.2
	case has(ps, "width", "height", "size", "px", "radius", "length", "distance", "m", "meters"):
		f = 180
	case has(ps, "gap", "spacing", "padding", "margin", "inset"):
		f = 10
	case has(ps, "weight"):
		f = 600
	case has(ps, "angle", "rotation", "tilt", "hue", "tint"):
		f = 12
	case has(ps, "rating", "stars"):
		f = 4.2
	case has(ps, "value"):
		if s.hasBound {
			f = 0.42
		} else {
			f = 0.62 // feedback 族要求 [0,1]；display 族给小数也能正常画。
		}
	case has(ps, "amount", "price", "cost", "balance", "temp", "score"):
		f = 42.5
	case has(ps, "hz", "freq"):
		f = 440
	case has(ps, "progress", "percent", "level", "ratio", "opacity", "share", "alpha", "volume"):
		f = 0.62 + float64(a.pick()%4)*0.06
	}
	return reflect.ValueOf(f).Convert(t)
}

// pointer 造绑定型参数：同一个组件的同一个位置每帧拿到同一个指针，控件才有状态。
//
// choice 包要求 *selected ∈ items（slices.Contains 校验），零值 "" 不在任何
// 列表里，直接 panic。所以 *string / *[]string 从 s.pool 取首值，pool 由前面的
// []string 参数设置好。
func (s *seeder) pointer(t reflect.Type, a at) (reflect.Value, bool) {
	if t == typeContext {
		return reflect.ValueOf(s.c), true
	}
	// overlay 件的 open 闸门走窗口级 ui.Overlay：起始给 false（关闭），
	// 把指针交给卡片的「打开」按钮。否则顶层 bool 造 true，一加载就弹满屏遮罩。
	if s.pkg == "overlay" && a.hint == "open" && t.Elem().Kind() == reflect.Bool {
		pv := s.held(t, a, func() any { return new(bool) })
		s.openPtr = pv.Interface().(*bool)
		return pv, true
	}
	key := s.key + "#" + a.path
	if held, ok := s.app.holds[key]; ok {
		return reflect.ValueOf(held), true
	}
	if !s.ok(t.Elem(), a) {
		return reflect.Value{}, false
	}
	// 选择型指针优先从 pool 取值；pool 还没建好时加进 pending 延迟填充
	// （form.AddressForm 的 country *string 排在 countries []string 前面）。
	// 自由文本位（搜索词、草稿、名字）不等 pool：给它列表里的名字反而不过校验。
	switch et := t.Elem(); et.Kind() {
	case reflect.String:
		pv := reflect.New(et)
		el := pv.Elem()
		switch {
		case s.freeText(a):
			el.SetString(s.str(a))
		case len(s.pool) > 0:
			el.SetString(s.pool[0])
		default:
			s.await(a, func(pool []string) { el.SetString(pool[0]) },
				func() { el.SetString(s.str(a)) })
		}
		s.app.holds[key] = pv.Interface()
		return pv, true
	case reflect.Slice:
		if et.Elem().Kind() == reflect.String {
			pv := reflect.New(et)
			el := pv.Elem()
			switch {
			case len(s.pool) > 0:
				el.Set(strSlice(et, s.pool[:s.take(a, len(s.pool))]))
			case s.freeText(a):
				v, ok := s.value(et, a)
				if !ok {
					return reflect.Value{}, false
				}
				el.Set(v)
			default:
				s.await(a,
					func(pool []string) { el.Set(strSlice(et, pool[:s.take(a, len(pool))])) },
					func() {
						if v, ok := s.value(et, a); ok {
							el.Set(v)
						}
					})
			}
			s.app.holds[key] = pv.Interface()
			return pv, true
		}
	}
	// diagram 的宿主结构（FlowGraph）反射只能造出退化几何，先交手搭真图（见 seed_flow.go）。
	if v, ok := flowSample(t); ok {
		return v, true
	}
	pv := reflect.New(t.Elem())
	if v, ok := s.value(t.Elem(), a); ok {
		pv.Elem().Set(v)
	} else {
		pv.Elem().Set(reflect.Zero(t.Elem()))
	}
	s.app.holds[key] = pv.Interface()
	return pv, true
}

// strSlice 把一串样例文本变成 t 要的切片类型：[]string 直接给，[]Choice 这类具名
// 元素得逐个 SetString，否则 reflect 会说 "[]string is not assignable"。
func strSlice(t reflect.Type, list []string) reflect.Value {
	sv := reflect.MakeSlice(t, len(list), len(list))
	for i, v := range list {
		sv.Index(i).SetString(v)
	}
	return sv
}

// slice 造列表参数。三到五个元素足够看出效果；数值序列给一条正弦，图表才有形状。
//
// 长度不再固定：库里的下一类校验是「每项一个值」（Equalizer 的 gains 对 bands、
// Ratio 的 weights 对 items、HeatTable 的 values 对 rows），列数与项数不同就整卡
// 占位。所以数值列表优先用 poolN（刚造过的那串长度），没造过则用签名里第一个
// 非数值列表的计划长度（listN），两者都没有才给 8 条。
//
// 字符串列表造完后存进 pool（见 seedpool.go）；结构体列表则一边造一边把每项的
// 名字补进 pool，这样排在后面的元素才引用得到排在它之前的那一项（Traces 的父 span）。
func (s *seeder) slice(t reflect.Type, a at) (reflect.Value, bool) {
	if a.dep >= 4 {
		return reflect.MakeSlice(t, 0, 0), true
	}
	ps := parts(a.hint)
	kind := t.Elem().Kind()
	numeric := kind == reflect.Float32 || kind == reflect.Float64 ||
		kind == reflect.Int || kind == reflect.Int8 || kind == reflect.Int16 ||
		kind == reflect.Int32 || kind == reflect.Int64 ||
		kind == reflect.Uint || kind == reflect.Uint8 || kind == reflect.Uint16 ||
		kind == reflect.Uint32 || kind == reflect.Uint64
	n := 3
	switch {
	case has(ps, "days", "week", "weekday", "hours"):
		n = 7
	case numeric && s.poolN > 0:
		n = max(2, s.poolN) // 除零保护：real(n-1) 不能是 0
	case numeric && s.listN > 0:
		n = max(2, s.listN)
	case numeric:
		n = 8
	}
	// structish 的列表要把每项的名字逐条记进 local，供同一列表里的
	// parent/prev 回查；pool 到造完才顶替，不然嵌套的数值列就按半截名单对齐。
	structish := kind == reflect.Struct || (kind == reflect.Ptr && t.Elem().Kind() == reflect.Struct)
	outer := s.local
	var idents []string
	sv := reflect.MakeSlice(t, n, n)
	for i := 0; i < n; i++ {
		ea := elem(a, i)
		if kind == reflect.Float32 || kind == reflect.Float64 {
			// 图表、进度、波形都吃序列：chart 包按 40..72 给一条正弦才看得出峰谷，
			// 其余包的序列落在 0 到 1 之间——媒体波形、留存矩阵那类校验写死了区间。
			if strings.HasPrefix(s.key, "chart.") {
				sv.Index(i).SetFloat(40 + 32*math.Sin(float64(i)/float64(n)*2*math.Pi+float64(a.n)))
			} else {
				sv.Index(i).SetFloat(0.12 + 0.76*float64(i)/float64(n-1))
			}
			continue
		}
		s.local = append([]string(nil), idents...)
		v, ok := s.value(t.Elem(), ea)
		if !ok {
			s.local = outer
			return reflect.Value{}, false
		}
		sv.Index(i).Set(v)
		if structish {
			if name := ident(sv.Index(i)); name != "" {
				idents = append(idents, name)
			}
		}
	}
	s.local = outer
	// 字符串列表存 pool：后续 *string/*[]string 从这里取选中值；结构体列表
	// 则用刚收集的名字，它们就是「项」对外的身份。
	if kind == reflect.String {
		pool := make([]string, n)
		for i := 0; i < n; i++ {
			pool[i] = sv.Index(i).String()
		}
		s.remember(a, pool)
	} else if len(idents) > 0 {
		s.remember(a, idents)
	}
	return sv, true
}

// table 造映射参数：两类键都在目录里出现过，值取零散两三条。
func (s *seeder) table(t reflect.Type, a at) (reflect.Value, bool) {
	if a.dep >= 4 || (t.Key().Kind() != reflect.String && t.Key().Kind() != reflect.Int) {
		return reflect.Value{}, false
	}
	m := reflect.MakeMapWithSize(t, 2)
	for i := 0; i < 2; i++ {
		ea := elem(a, i)
		key, ok := s.value(t.Key(), ea)
		if !ok {
			return reflect.Value{}, false
		}
		if t.Key().Kind() == reflect.Int {
			key = reflect.ValueOf(i + 1)
		}
		val, ok := s.value(t.Elem(), ea)
		if !ok {
			continue
		}
		m.SetMapIndex(key, val)
	}
	return m, true
}

// slot 造回调参数：内容插槽画一行文字，带返回值的回调回一段可预期的文本。
//
// 有返回值的回调以前直接放弃（func(row, col) string 这类），于是整个表格件
// 都进不了示例页；现在按出参类型再造一遍值就行。
func (s *seeder) slot(t reflect.Type, a at) (reflect.Value, bool) {
	if t.IsVariadic() {
		return reflect.Value{}, false
	}
	outs := make([]reflect.Value, 0, t.NumOut())
	for i := 0; i < t.NumOut(); i++ {
		v, ok := s.value(t.Out(i), child(a, "out", i))
		if !ok {
			return reflect.Value{}, false
		}
		outs = append(outs, v)
	}
	return reflect.MakeFunc(t, func(args []reflect.Value) []reflect.Value {
		if len(outs) > 0 {
			return outs
		}
		// 同一个闭包赶两种时机：件在造的时候叫它填内容，也可能被存起来当事件或
		// 定时器回调（AutosaveForm 的 OnSave 就存着它）。1.0 只许在造视图时出
		// 元素，后者本来也没有地方可画——只吞「造在视图外」这一种，别的 panic
		// 照旧抛上去，让卡片报错而不是悄悄少画一块。
		why := guard(func() {
			// 回调在件的构建里被调用，ui.Current() 就是那一位；1.0 的排版件已不收 c。
			if i := argIndex(args); i >= 0 {
				ui.Textf("%s 第 %d 项", words[i%len(words)], i+1).Style(style.SingleLine(true))
				return
			}
			// 颜色跟随主题：Palette 是「跟主题走的颜色」，不需要绑定。
			typography.Caption("插槽内容").Style(style.TextColor(style.Palette.TextMuted))
		})
		if why != "" && !strings.Contains(why, "made outside a view") {
			panic(why)
		}
		return nil
	}), true
}

// argIndex 从回调入参里找出行号：约定第一个整数就是行/项下标。
func argIndex(args []reflect.Value) int {
	for _, v := range args {
		switch v.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return int(v.Int())
		}
	}
	return -1
}

// demoBitmap 是一张真的位图：显示类组件对 nil 图像是直接 panic（"images must
// not be nil"），造一张斜纹图比到处兜住 panic 省事，也才看得出图像到底画没画。
func demoBitmap() *ui.Bitmap {
	if cachedBitmap != nil {
		return cachedBitmap
	}
	const n = 32
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			v := uint8(48 + (x+y)*3)
			img.SetNRGBA(x, y, color.NRGBA{R: 59, G: v, B: 220, A: 255})
		}
	}
	cachedBitmap = ui.NewBitmap(img)
	return cachedBitmap
}

var cachedBitmap *ui.Bitmap

// paramHints 从注册表的参数表文本取出每个参数的名字与类型。demogen 用
// 「名 类型」拼串、参数之间以「; 」分隔，一个参数一行，所以下标与签名对齐。
func paramHints(params string) (names, types []string) {
	for _, g := range strings.Split(params, "; ") {
		if g == "" {
			continue
		}
		fs := strings.Fields(g)
		names = append(names, strings.TrimSuffix(fs[0], ","))
		types = append(types, strings.Join(fs[1:], " "))
	}
	return names, types
}

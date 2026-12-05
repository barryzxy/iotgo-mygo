package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/barryzxy/iotgo-mygo/icon"
	"github.com/barryzxy/iotgo-mygo/typography"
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
func (s *seeder) when(a at) time.Time {
	ps := parts(a.hint)
	if has(ps, "start", "since", "from", "sent", "created", "last", "born", "begin", "launch") {
		return time.Now().AddDate(0, 0, -(a.pick()%9 + 1))
	}
	return time.Now().Add(time.Duration(a.pick()%7+1) * 24 * time.Hour)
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
	switch et := t.Elem(); et.Kind() {
	case reflect.String:
		pv := reflect.New(et)
		if len(s.pool) > 0 {
			pv.Elem().SetString(s.pool[0])
		} else {
			ptr := pv.Interface().(*string)
			s.pending = append(s.pending, func() {
				if len(s.pool) > 0 {
					*ptr = s.pool[0]
				}
			})
		}
		s.app.holds[key] = pv.Interface()
		return pv, true
	case reflect.Slice:
		if et.Elem().Kind() == reflect.String {
			pv := reflect.New(et)
			if len(s.pool) > 0 {
				take := s.pool
				if len(take) > 2 {
					take = take[:2]
				}
				pv.Elem().Set(reflect.ValueOf(take))
			} else {
				slc := pv.Interface().(*[]string)
				s.pending = append(s.pending, func() {
					if len(s.pool) > 0 {
						take := s.pool
						if len(take) > 2 {
							take = take[:2]
						}
						*slc = append([]string(nil), take...)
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

// slice 造列表参数。三到五个元素足够看出效果；数值序列给一条正弦，图表才有形状。
//
// 字符串列表造完后存进 s.pool，供后续 *string 指针取值（choice 包要求
// selected ∈ items）；chart 包的数值序列长度对齐 poolN（pies 要求 len(vs)==len(names)）。
func (s *seeder) slice(t reflect.Type, a at) (reflect.Value, bool) {
	if a.dep >= 4 {
		return reflect.MakeSlice(t, 0, 0), true
	}
	ps := parts(a.hint)
	kind := t.Elem().Kind()
	n := 3
	switch {
	case has(ps, "days", "week", "weekday", "hours"):
		n = 7
	case kind == reflect.Float32 || kind == reflect.Float64:
		if s.poolN > 0 && strings.HasPrefix(s.key, "chart.") {
			n = s.poolN // chart.pies 要求 len(vs)==len(names)
			if n < 2 {
				n = 2 // 除零保护：real(n-1) 不能是 0
			}
		} else {
			n = 8
		}
	}
	sv := reflect.MakeSlice(t, n, n)
	for i := 0; i < n; i++ {
		ea := elem(a, i)
		if kind == reflect.Float32 || kind == reflect.Float64 {
			// 图表、进度、波形都吃序列：chart 包按 8..72 给一条正弦才看得出峰谷，
			// 其余包的序列落在 0 到 1 之间——媒体波形、留存矩阵那类校验写死了区间。
			if strings.HasPrefix(s.key, "chart.") {
				sv.Index(i).SetFloat(40 + 32*math.Sin(float64(i)/float64(n)*2*math.Pi+float64(a.n)))
			} else {
				sv.Index(i).SetFloat(0.12 + 0.76*float64(i)/float64(n-1))
			}
			continue
		}
		v, ok := s.value(t.Elem(), ea)
		if !ok {
			return reflect.Value{}, false
		}
		sv.Index(i).Set(v)
	}
	// 字符串列表存 pool：后续 *string/*[]string 从这里取选中值；
	// 同时填充之前排在 pool 前面的指针。
	if kind == reflect.String {
		pool := make([]string, n)
		for i := 0; i < n; i++ {
			pool[i] = sv.Index(i).String()
		}
		s.pool, s.poolN = pool, n
		for _, fn := range s.pending {
			fn()
		}
		s.pending = nil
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
	c := s.c
	return reflect.MakeFunc(t, func(args []reflect.Value) []reflect.Value {
		if len(outs) > 0 {
			return outs
		}
		if i := argIndex(args); i >= 0 {
			ui.Text(c, fmt.Sprintf("%s 第 %d 项", words[i%len(words)], i+1)).SingleLine()
			return nil
		}
		typography.Caption(c, "插槽内容").TextColor(c.Theme().TextMuted)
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

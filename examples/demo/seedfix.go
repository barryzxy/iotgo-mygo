package main

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// 本文件是「自动造参造不出来的那几位，由这里点名给值」。
//
// 通用造法（seed.go 一族）按参数名猜值，能猜中的早已猜中；剩下的百来件卡在库的
// 业务校验上——chart.Rings 要 values 落在 0..1、dashboard.Devices 要份额相加不超过
// 一、agent.Branches 要下标真的在列表里。这些条件写在件里、名字上没有，反射推不出来，
// 只能按 包.组件 + 参数路径 定点补一个真值。
//
// 路径与 seeder 的 at.path 同形：开头的数字是签名里的下标，".Name" 是结构体字段，
// "[i]" 是切片元素序号（"0[2].Minutes"、"2.Series[0].Values[1]"）。指针参数自动解引用，
// 所以 *[]Dose 直接写 "0" 就能整串换掉。
//
// 写错的代价是明着的：路径落不了地就记成未渲染并把原因喊出来，配套测试
// （seedfix_test.go）逐件走一遍，表里任何一条失效都会红，不会静默退回旧值。

// fixes 是按 包.组件 归类的定点覆盖表。只填「卡住的那一位」，其余继续交给通用造法：
// 覆盖越少，库改了签名时越容易发现。
var fixes = map[string]map[string]any{}

// ref 是「这一位要逐字等于另一位的字符串」。库里的选中项、当前项、被点的那一条都靠
// 引用完整性校验，硬编码一个名字迟早与列表错位（列表里的词是造参现挑的），指向列表
// 里那一位才修得长久：account.OrgSwitcher 的 current 写 ref("0[0].ID") 就永远对得上。
type ref string

// applyFixes 把表里的值写进已经造好的实参，返回没落地的路径（拼错、越界、类型对不上）。
// 表里没有这一件时直接返回 nil，不碰 args。
func (a *App) applyFixes(key string, args []reflect.Value) []string {
	table, ok := fixes[key]
	if !ok {
		return nil
	}
	var bad []string
	// 按路径排序再落值，同一趟的运行结果才稳定，报错也好比对。
	for _, path := range sortedPaths(table) {
		lit := table[path]
		// "[*]" 是「这一串里的每一条都要这样」：库里的 "a value per label"、
		// "four last digits" 一类校验逐元素成立，列表又是造参现挑长度，逐条写既啰嗦
		// 又会在列表变长时漏掉新的那几条。
		if head, rest, wild := splitAll(path); wild {
			n := 0
			for _, dst := range fixTargets(args, head, rest) {
				if a.writeFix(key, head+"["+strconv.Itoa(n)+"]"+rest, dst, lit, args) {
					n++
				}
			}
			if n == 0 {
				bad = append(bad, path)
			}
			continue
		}
		dst, _, ok := fixTarget(args, path)
		if !ok || !a.writeFix(key, path, dst, lit, args) {
			bad = append(bad, path)
		}
	}
	return bad
}

// writeFix 把一位覆盖落到目标上，返回是否写成。bound（目标在指针参数里）的位每帧都
// 覆盖会把用户的点击按回去，所以只在他没动过时补：上一轮写的值还记着，这一轮读出来
// 不一样，说明已被改走，覆盖表就此收手。
func (a *App) writeFix(key, path string, dst reflect.Value, lit any, args []reflect.Value) bool {
	if !dst.IsValid() {
		return false
	}
	bound := isBoundFix(key, path, args)
	id := key + "#" + path
	if bound {
		if last, seen := a.fixLast[id]; seen && fmt.Sprint(dst.Interface()) != last {
			return true // 用户改走了，算这条已经落地过。
		}
	}
	if !setFix(args, dst, lit) {
		return false
	}
	if bound {
		a.fixLast[id] = fmt.Sprint(dst.Interface())
	}
	return true
}

// isBoundFix 报告这一位是不是落在指针参数（件绑着的那份状态）里。
func isBoundFix(key, path string, args []reflect.Value) bool {
	i := strings.IndexAny(path, ".[")
	head := path
	if i >= 0 {
		head = path[:i]
	}
	n, err := strconv.Atoi(head)
	return err == nil && n >= 0 && n < len(args) && args[n].Kind() == reflect.Ptr
}

// splitAll 认出 "[*]"：返回通配之前的前缀、通配之后的尾巴与前缀是否为通配。
func splitAll(path string) (head, rest string, wild bool) {
	i := strings.Index(path, "[*]")
	if i < 0 {
		return path, "", false
	}
	return path[:i], path[i+3:], true
}

// fixTargets 把 "[*]" 展开成列表里每一条的尾巴目标；前缀指的不是列表时返回空。
func fixTargets(args []reflect.Value, head, rest string) []reflect.Value {
	v, _, ok := fixTarget(args, head)
	if !ok {
		return nil
	}
	v = deref(v)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil
	}
	out := make([]reflect.Value, 0, v.Len())
	for i := 0; i < v.Len(); i++ {
		// 通配后面的尾巴还要往下走，所以从这一条重新拼路径取目标。
		dst, _, ok := fixTarget(args, head+"["+strconv.Itoa(i)+"]"+rest)
		if !ok {
			continue
		}
		out = append(out, dst)
	}
	return out
}

// sortedPaths 给出这一件的覆盖路径的字典序，让写回顺序不受 map 随机影响。
func sortedPaths(table map[string]any) []string {
	out := make([]string, 0, len(table))
	for p := range table {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// fixTarget 沿路径往下走：开头是参数下标，后面每段是字段名或元素序号。
//
// bound 报告这一位是不是落在指针参数（件绑着的状态）里，调用方据此决定要不要每帧覆盖。
// 走不通就返回 false：宁可让这张卡记成未渲染，也不能把值写到一个新造的临时副本上
// （那等于改了个没人读的东西，卡片照旧炸，表里却看着像生效了）。
func fixTarget(args []reflect.Value, path string) (dst reflect.Value, bound bool, ok bool) {
	i := strings.IndexAny(path, ".[")
	head := path
	if i >= 0 {
		head = path[:i]
	}
	n, err := strconv.Atoi(head)
	if err != nil || n < 0 || n >= len(args) {
		return reflect.Value{}, false, false
	}
	v := args[n]
	bound = v.Kind() == reflect.Ptr
	for i >= 0 && i < len(path) {
		if path[i] == '.' {
			e := i + 1
			for e < len(path) && path[e] != '.' && path[e] != '[' {
				e++
			}
			v = deref(v)
			if v.Kind() != reflect.Struct {
				return reflect.Value{}, bound, false
			}
			f := v.FieldByName(path[i+1 : e])
			if !f.IsValid() {
				return reflect.Value{}, bound, false
			}
			v, i = f, e
			continue
		}
		// path[i] == '['：切片/数组下标，指针对象先解开再取元素。
		e := strings.IndexByte(path[i:], ']')
		if e < 0 {
			return reflect.Value{}, bound, false
		}
		k, err := strconv.Atoi(path[i+1 : i+e])
		if err != nil {
			return reflect.Value{}, bound, false
		}
		v = deref(v)
		if (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) && k >= 0 && k < v.Len() {
			v, i = v.Index(k), i+e+1
			continue
		}
		return reflect.Value{}, bound, false
	}
	v = deref(v) // 路径指到指针参数本身时写进它指的那份，别换掉控件绑着的那个地址
	if !v.CanSet() {
		return reflect.Value{}, bound, false
	}
	return v, bound, true
}

// deref 解开指针：覆盖表写的是「数据长什么样」，不必区分 []Dose 与 *[]Dose。
func deref(v reflect.Value) reflect.Value {
	for v.Kind() == reflect.Ptr && !v.IsNil() {
		v = v.Elem()
	}
	if v.Kind() == reflect.Interface && !v.IsNil() {
		v = v.Elem()
	}
	return v
}

// setFix 把表里的字面量写进目标位。ref 先取另一位当值；同类型直接给；具名字符串
// （枚举档位）按 string 落；整数与浮点之间按目标类型的宽度换。换不动就返回 false，
// 让调用方报「没落地」。
func setFix(args []reflect.Value, dst reflect.Value, lit any) bool {
	if r, ok := lit.(ref); ok {
		src, _, ok := fixTarget(args, string(r))
		if !ok || !dst.CanSet() {
			return false
		}
		src = deref(src)
		if src.Kind() == reflect.String && dst.Kind() == reflect.String {
			dst.SetString(src.String())
			return true
		}
		if src.Type() == dst.Type() {
			dst.Set(src)
			return true
		}
		return false
	}
	src := reflect.ValueOf(lit)
	if !src.IsValid() || !dst.CanSet() {
		return false
	}
	if src.Type() == dst.Type() {
		dst.Set(src)
		return true
	}
	switch dst.Kind() {
	case reflect.String:
		if src.Kind() == reflect.String {
			dst.SetString(src.String())
			return true
		}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if k := src.Kind(); k >= reflect.Int && k <= reflect.Int64 {
			dst.SetInt(src.Int())
			return true
		}
		if k := src.Kind(); k >= reflect.Uint && k <= reflect.Uint64 {
			dst.SetInt(int64(src.Uint()))
			return true
		}
		if k := src.Kind(); k == reflect.Float32 || k == reflect.Float64 {
			dst.SetInt(int64(src.Float()))
			return true
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if k := src.Kind(); k >= reflect.Int && k <= reflect.Int64 && src.Int() >= 0 {
			dst.SetUint(uint64(src.Int()))
			return true
		}
		if k := src.Kind(); k >= reflect.Uint && k <= reflect.Uint64 {
			dst.SetUint(src.Uint())
			return true
		}
		if k := src.Kind(); k == reflect.Float32 || k == reflect.Float64 {
			dst.SetUint(uint64(src.Float()))
			return true
		}
	case reflect.Float32, reflect.Float64:
		if k := src.Kind(); k >= reflect.Int && k <= reflect.Uint64 {
			dst.SetFloat(float64(src.Int()))
			return true
		}
		if k := src.Kind(); k == reflect.Float32 || k == reflect.Float64 {
			dst.SetFloat(src.Float())
			return true
		}
	case reflect.Bool:
		if src.Kind() == reflect.Bool {
			dst.SetBool(src.Bool())
			return true
		}
	}
	// 结构体、切片这类复合值只认同类型赋值；写错类型就该被「没落地」抓出来。
	if src.Type().ConvertibleTo(dst.Type()) && src.Kind() == dst.Kind() {
		dst.Set(src.Convert(dst.Type()))
		return true
	}
	return false
}

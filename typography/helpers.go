package typography

// unit turns a yes/no into a 0..1 the styles can multiply by.
//
// 各包都自带一份：它是把「有没有」喂给透明度、位移这类数值属性的最短写法，
// 为一个乘法跨包引入依赖不划算。
func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

// once reads a value source a single time without subscribing to it.
//
// 拒 NaN、拒负数这类校验问的是「传进来的这个值行不行」，不跟它往后变。可要在视图体里
// 直接 Get，1.0 就把这一次读记成没有 watcher 的读。信号、memo、async 都自带 Peek，
// 命中就取它；字面量和普通 getter 本来就没有可订阅的东西，照旧调用。
func once[T any](v any, read func() T) T {
	if p, ok := v.(interface{ Peek() T }); ok {
		return p.Peek()
	}
	return read()
}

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

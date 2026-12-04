package date

import "strconv"

// itoa 是小整数转字符串，避免在渲染热路径里反复格式化外部依赖。
func itoa(n int) string { return strconv.Itoa(n) }

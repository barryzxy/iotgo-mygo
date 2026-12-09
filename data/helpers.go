// Package data 是表格、列表、树与查询。
package data

import "math"

// def 给空文案字段填上默认英文。
func def(field *string, english string) {
	if *field == "" {
		*field = english
	}
}

// valid 报告 i 是否落在 n 个元素的下标里。
func valid(i, n int) bool { return i >= 0 && i < n }

func finite(v float32) bool { return finite64(float64(v)) }

func finite64(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func unit(on bool) float32 {
	if on {
		return 1
	}
	return 0
}

//go:build !js

package main

import "github.com/egoist/mygo"

// adapt 在桌面上什么都不做：固定尺寸的下限正是想要的。
func adapt(*mygo.WindowOptions) {}

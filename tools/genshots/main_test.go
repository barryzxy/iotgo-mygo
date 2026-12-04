package main

import (
	"image"
	"image/color"
	"testing"
)

// rgba 把任意 color.Color 归一到 RGBA，供逐像素比较与去重计数。
func rgba(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), uint8(a >> 8)}
}

// distinct 数一张图里有几种不同颜色，用来判断组件是真画了东西而非空白背景。
func distinct(img image.Image) int {
	seen := map[color.RGBA]bool{}
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += 2 {
		for x := b.Min.X; x < b.Max.X; x += 2 {
			seen[rgba(img.At(x, y))] = true
		}
	}
	return len(seen)
}

// TestShotsRender 断言每个样张都真画出内容（非单色），且深色版与浅色版不同——
// 既证明组件被调用，也证明主题轴贯通。
func TestShotsRender(t *testing.T) {
	for _, s := range shots() {
		light := render(frame(false, s), 480, 180)
		dark := render(frame(true, s), 480, 180)
		if distinct(light) < 2 {
			t.Errorf("%s 浅色是空白图", s.name)
		}
		if distinct(dark) < 2 {
			t.Errorf("%s 深色是空白图", s.name)
		}
		if same(light, dark) {
			t.Errorf("%s 深浅一致，主题没生效", s.name)
		}
	}
}

// same 判断两图是否逐像素相同（尺寸先要对上）。
func same(a, b image.Image) bool {
	ab, bb := a.Bounds(), b.Bounds()
	if ab.Dx() != bb.Dx() || ab.Dy() != bb.Dy() {
		return false
	}
	for y := ab.Min.Y; y < ab.Max.Y; y += 3 {
		for x := ab.Min.X; x < ab.Max.X; x += 3 {
			if rgba(a.At(x, y)) != rgba(b.At(x, y)) {
				return false
			}
		}
	}
	return true
}

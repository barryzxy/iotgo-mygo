package fx

import (
	"math"
	"time"

	"github.com/barryzxy/iotgo-mygo/kit"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// shade darkens toward the corners by Strength.
var shade = shader.MustCompile(`package main

var Edge vec4
var Strength float

func Fragment(dst vec4, pos vec2) vec4 {
	d := length((pos/rectSize() - 0.5) * 2) / 1.4142
	a := Edge.a * Strength * smoothstep(0.3, 1, d)
	return vec4(Edge.rgb*a, a)
}
`)

// Vignette darkens content's edges toward the corners, breathing.
func Vignette(content func()) ui.Element {
	c := ui.Current()
	root := scene(content)
	t := ui.Untrack(c.Theme)
	start := mounted()
	// Strength 是每帧的相位，Options 建在 DrawOver 回调里（docs/ui/shaders.md）；回调写成
	// 一行体就取不到每帧的值，所以顺手拆开。
	return root.Children(content).DrawOver(func(p *ui.Painter, r ui.Rect) {
		k := phase(p, start, 6*time.Second)
		strength := 0.7 + 0.3*float32(math.Cos(2*math.Pi*float64(k)))
		o := shader.Options{Radius: t.Radius, Uniforms: map[string]any{"Edge": kit.Shade(0.4), "Strength": strength}}
		shade.Draw(p, r, o)
	})
}

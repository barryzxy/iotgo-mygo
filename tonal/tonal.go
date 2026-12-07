// Package tonal builds tonal palettes from a seed color.
package tonal

import (
	"math"

	s "github.com/egoist/mygo/style"
)

// Tones is how many steps a ramp carries.
const Tones = 13

// toneSteps are the lightness targets a ramp hits.
var toneSteps = []float64{0, 10, 20, 30, 40, 50, 60, 70, 80, 90, 95, 99, 100}

// lin linearizes an sRGB byte.
func lin(v uint8) float64 {
	c := float64(v) / 255
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// enc compands linear light to an sRGB byte.
func enc(v float64) uint8 {
	v = max(0, min(1, v))
	if v <= 0.0031308 {
		v *= 12.92
	} else {
		v = 1.055*math.Pow(v, 1/2.4) - 0.055
	}
	return uint8(v*255 + 0.5)
}

// oklch splits a color into lightness chroma hue.
func oklch(c s.Color) (l, ch, h float64) {
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	x := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	y := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	z := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	a := 1.9779984951*x - 2.4285922050*y + 0.4505937099*z
	bb := 0.0259040371*x + 0.7827717662*y - 0.8086757660*z
	return 0.2104542553*x + 0.7936177850*y - 0.0040720468*z,
		math.Hypot(a, bb), math.Mod(math.Atan2(bb, a)*180/math.Pi+360, 360)
}

// lin3 expands oklch into linear rgb channels.
func lin3(l, ch, h float64) (float64, float64, float64) {
	a, b := ch*math.Cos(h*math.Pi/180), ch*math.Sin(h*math.Pi/180)
	x := math.Pow(l+0.3963377774*a+0.2158037573*b, 3)
	y := math.Pow(l-0.1055613458*a-0.0638541728*b, 3)
	z := math.Pow(l-0.0894841775*a-1.2914855480*b, 3)
	return 4.0767416621*x - 3.3077115913*y + 0.2309699292*z,
		-1.2684380046*x + 2.6097574011*y - 0.3413193965*z,
		-0.0041960863*x - 0.7034186147*y + 1.7076147010*z
}

// inGamut reports whether linear channels sit in sRGB.
func inGamut(r, g, b float64) bool {
	const eps = 0.001
	return r >= -eps && r <= 1+eps && g >= -eps && g <= 1+eps && b >= -eps && b <= 1+eps
}

// rgb turns oklch into a clamped color.
func rgb(l, ch, h float64) s.Color {
	r, g, b := lin3(l, ch, h)
	// TODO(mygo 1.0): style.Color{…} literals are ignored by style attributes in 1.0 (unexported set flag): use s.RGB, s.RGBA or s.Hex
	return s.Color{R: enc(r), G: enc(g), B: enc(b), A: 255}
}

// fit clamps oklch into sRGB by lowering chroma.
func fit(l, ch, h float64) s.Color {
	if r, g, b := lin3(l, ch, h); inGamut(r, g, b) {
		return rgb(l, ch, h)
	}
	lo, hi := 0.0, ch
	for range 24 {
		mid := (lo + hi) / 2
		if r, g, b := lin3(l, mid, h); inGamut(r, g, b) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return rgb(l, lo, h)
}

// Palette returns the ramp for a seed hue.
func Palette(seed s.Color, chroma float64) []s.Color {
	_, _, h := oklch(seed)
	out := make([]s.Color, 0, Tones)
	for _, t := range toneSteps {
		out = append(out, fit(t/100, chroma, h))
	}
	return out
}

// At returns the seed-hue color at a tone.
func At(seed s.Color, chroma, tone float64) s.Color {
	_, _, h := oklch(seed)
	return fit(tone/100, chroma, h)
}

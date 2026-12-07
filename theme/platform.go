// platform.go 把 macOS / Windows 11 / GNOME 的外观惯例收敛成一套主题档，
// 让同一份界面在切换平台风格时得到贴合各自约定的圆角、密度、材质与字体栈。
// 只读 runtime.GOOS 做默认判定，不引外部依赖，仍在 tier0。
package theme

import (
	"runtime"

	s "github.com/egoist/mygo/style"
)

// Platform 是一类桌面外观风格的来源。
type Platform string

const (
	// PlatformAuto 跟随当前系统（runtime.GOOS 推断）。
	PlatformAuto    Platform = ""
	PlatformMacOS   Platform = "macos"
	PlatformWindows Platform = "windows"
	PlatformGnome   Platform = "gnome"
)

// DetectPlatform 把 runtime.GOOS 映射成最接近的外观平台；
// 浏览器/WASM 等无原生约定的环境落到 PlatformGnome 的中性档。
func DetectPlatform() Platform {
	switch runtime.GOOS {
	case "darwin":
		return PlatformMacOS
	case "windows":
		return PlatformWindows
	default:
		return PlatformGnome
	}
}

// resolved 把 PlatformAuto 归一到实际平台，空值时按检测结果显示。
func (p Platform) resolved() Platform {
	if p == PlatformAuto {
		return DetectPlatform()
	}
	return p
}

// Style 返回该平台的外观主题档。数值是各平台公开设计规范的近似值：
// macOS 圆角偏大、细滚动条；Win11 圆角适中、保留浮起投影；GNOME 偏扁平、覆盖式细滚动条。
func (p Platform) Style() Profile {
	switch p.resolved() {
	case PlatformMacOS:
		return Profile{
			Name: "macos", Accent: s.RGB(0, 122, 255), Radius: 8,
			Sans: "system-ui", ThinScrollbars: true,
			Density: DensityDefault, Material: MaterialElevated,
		}
	case PlatformWindows:
		return Profile{
			Name: "windows", Accent: s.RGB(0, 120, 215), Radius: 8,
			Sans: "Segoe UI", ThinScrollbars: false,
			Density: DensityDefault, Material: MaterialElevated,
		}
	default:
		return Profile{
			Name: "gnome", Accent: s.RGB(53, 132, 228), Radius: 6,
			Sans: "Cantarell, system-ui", ThinScrollbars: true,
			Density: DensitySnug, Material: MaterialFlat,
		}
	}
}

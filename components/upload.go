package components

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/barryzxy/iotgo-mygo/icons/lucide"
)

// UploadProps 配置 Upload 的行为。
type UploadProps struct {
	// Accept 是允许的扩展名列表（如 [".png",".jpg"]），大小写不敏感；空列表不过滤。
	Accept []string
	// MaxFiles 是最大选择文件数；0 不限制。
	MaxFiles int
	// Multiple 允许多文件选择。
	Multiple bool
	// Dir 允许选择目录（而非文件）。
	Dir bool
	// Label 是无障碍名称；空时使用 "Select files"。
	Label string
	// Placeholder 是按钮显示文字；空时使用 Label。
	Placeholder string
	// Disabled 禁止选择。
	Disabled bool
	// Compact 使用小尺寸触发按钮。
	Compact bool
	// Picker 是文件选择实现；nil 时使用 pickFiles 包级变量（测试时替换）。
	Picker func(dir bool, multiple bool, accept []string) []string
}

// UploadResult 记录本轮 Upload 的结果。
type UploadResult struct {
	// Files 是本轮新选择的文件路径（绝对路径）。
	Files []string
	// Rejected 是被过滤掉的文件数。
	Rejected int
	// Cancelled 表示用户取消了对话框。
	Cancelled bool
}

// pickFiles 是默认文件选择实现，宿主可替换此变量用于测试或自定义对话框。
// 返回选中的路径列表；取消时返回 nil。dir=true 选择目录，multiple=true 允许多选。
var pickFiles = func(dir, multiple bool, accept []string) []string {
	// 默认空实现：宿主通过 UploadProps.Picker 注入，或替换此变量。
	return nil
}

// Upload 绘制文件/目录选择按钮，支持扩展名过滤、数量限制和拖放文件。
//
// 点击时调用 p.Picker（或 pickFiles）获取路径；拖放文件通过 DroppedFiles 捕获并过滤。
// 组件本身不执行网络上传；UploadResult.Files 由宿主处理。
//
// 调用前需 c.Key("upload") 给予稳定身份。
func Upload(c *ui.Context, p UploadProps) UploadResult {
	result := UploadResult{}
	t := c.Theme()
	label := orDefaultStr(p.Label, "Select files")
	text := orDefaultStr(p.Placeholder, label)
	picker := p.Picker
	if picker == nil {
		picker = pickFiles
	}

	// 拖放区：在按钮上方覆盖一个透明 Box，捕获 DroppedFiles。
	wrapper := ui.Box(c).AlignSelf(ui.Start)
	dropTarget := ui.Box(c).Absolute().Fill().IgnoreInput(false)
	dropped := dropTarget.DroppedFiles()

	btn := ui.ButtonBase(c).Label(label).Tooltip(label).
		MinHeight(32).Padding(8, 16).Radius(t.Radius).
		Border(1, t.Border).Background(t.Surface).
		Cursor(ui.CursorPointer).AlignItems(ui.Center).Gap(6).
		Disabled(p.Disabled)
	if p.Compact {
		btn.MinHeight(0).Padding(4, 10)
	}
	switch {
	case len(dropped) > 0:
		// 有文件拖入：应用过滤。
		accepted, rejected := filterPaths(dropped, p)
		result.Files = accepted
		result.Rejected = rejected
		btn.Border(1, t.Accent).Background(t.Accent.Alpha(0.04))
	case btn.Hovered():
		btn.Background(t.Text.Alpha(0.04))
	}
	wrapper.Children(func() {
		dropTarget.Children(func() {})
		btn.Children(func() {
			ui.Icon(c, lucide.Upload()).Size(16, 16)
			ui.Text(c, text).SingleLine().Grow(1).MinWidth(0)
		})
	})
	if btn.Clicked() {
		paths := picker(p.Dir, p.Multiple, p.Accept)
		if len(paths) == 0 {
			result.Cancelled = true
		} else {
			accepted, rejected := filterPaths(paths, p)
			result.Files = accepted
			result.Rejected = rejected
		}
	}
	return result
}

// filterPaths 按 Accept 扩展名和 MaxFiles 数量过滤路径，返回 (accepted, rejectedCount)。
// Accept 列表为空时不过滤；比对不区分大小写。
func filterPaths(paths []string, p UploadProps) (accepted []string, rejected int) {
	accepted = make([]string, 0, len(paths))
	for _, path := range paths {
		if !matchExt(path, p.Accept) {
			rejected++
			continue
		}
		if p.MaxFiles > 0 && len(accepted) >= p.MaxFiles {
			rejected++
			continue
		}
		accepted = append(accepted, path)
	}
	return
}

// matchExt 检查路径的扩展名是否在 accept 列表中（大小写不敏感）。
// accept 为空时返回 true（不过滤）。
func matchExt(path string, accept []string) bool {
	if len(accept) == 0 {
		return true
	}
	ext := strings.ToLower(filepath.Ext(path))
	return slices.ContainsFunc(accept, func(a string) bool {
		return strings.ToLower(a) == ext
	})
}

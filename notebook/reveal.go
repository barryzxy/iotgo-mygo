package notebook

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/barryzxy/iotgo-mygo/notes"
	"github.com/egoist/mygo/style"
)

// openNotesFolder 是「请系统打开这个目录」那一步的缝：测试替换它记下路径，不在 CI 上
// 真起一个 explorer。跨平台那道分支才是真代码，放在包级变量后面只是为了可测。
var openNotesFolder = revealDir

// revealDir 把「打开目录」换成各系统那句命令。没有 MyGo 级的 API 可用（v0.11.1 没有
// 导出这一件），只能走系统那一趟。
func revealDir(path string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// 反斜杠要坐实：explorer 拿斜杠 / 开头的参数会当成自己的开关，路径混着斜杠时
		// 有时会退回「文档」目录。
		cmd = exec.Command("explorer", filepath.Clean(path))
	case "darwin":
		cmd = exec.Command("open", path)
	default:
		cmd = exec.Command("xdg-open", path)
	}
	if err := cmd.Run(); err != nil {
		// explorer 打开成功也返回非零（它只是转手交给已有的资源管理器进程），这一条
		// 报上去就是每次都说「没能打开」。找不着可执行文件那种错不是 ExitError，仍然
		// 会照原话报出来。
		if _, isExit := err.(*exec.ExitError); isExit && runtime.GOOS == "windows" {
			return nil
		}
		return err
	}
	return nil
}

// openStoreFolder 是那颗按钮的动作。目录还没落地时先补一次 EnsureDirs：人点这一下多半
// 就是想看「我的字到底存在哪儿」，开一个空的资源管理器比说一句失败有用，而这一趟 mkdir
// 与库绑定时做的是同一件事，不会多出什么来。
func (nw *Window) openStoreFolder() {
	a := nw.a
	root := a.noteStoreRoot()
	if root == "" {
		nw.say(a.tr("The notebook is not bound to a folder yet."))
		return
	}
	if _, err := os.Stat(root); err != nil {
		if err := notes.EnsureDirs(root); err != nil {
			a.log(LogWarn, "note folder could not be created", "dir", root, "error", err)
			nw.say(err.Error())
			return
		}
	}
	if err := openNotesFolder(root); err != nil {
		a.log(LogWarn, "note folder could not be opened", "dir", root, "error", err)
		nw.say(a.trf("Could not open %s: %s", root, err.Error()))
		return
	}
	nw.say(a.trf("Opened %s", root))
}

// storeFolderButton 贴在这一排右端、导出左边：两颗都管「盘上那份」，一个把它带走，
// 一个把它掀开给人看。悬停说真实路径而不只说「打开」——人要点开的就是那一个位置。
func (nw *Window) storeFolderButton() {
	p := nw.ink()
	a := nw.a
	root := a.noteStoreRoot()
	tip := a.tr("The notebook is not bound to a folder yet.")
	if root != "" {
		tip = a.trf("Open %s in your file manager", root)
	}
	btn := iconBtn("folder-open", a.tr("Open Notebook Folder"), iconPlain).Style(style.TextColor(p.faint))
	btn.Tooltip(tip)
	btn.Disabled(root == "")
	btn.OnClick(func() {
		nw.openStoreFolder()
	})
}

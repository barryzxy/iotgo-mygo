package files

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/barryzxy/iotgo-mygo/sound"
	"github.com/egoist/mygo/ui"
)

func TestFileList(t *testing.T) {
	list := sampleFiles()
	selected, sort, changed := -1, SortName, 0
	tt := ui.NewTester(padded(func() {
		FileList("Files", list, &selected, &sort, FileListOptions{}).OnChange(func() { changed++ })
	}), 600, 300)
	settles(t, tt)
	before := baseline()
	click(t, tt, "Size")
	if sort != SortSize || !strings.Contains(strings.Join(tt.Texts(), " "), "z.txt") {
		t.Fatalf("sort %v texts %q", sort, tt.Texts())
	}
	texts := tt.Texts()
	zi, ai := slices.Index(texts, "z.txt"), slices.Index(texts, "a.go")
	if zi < 0 || ai < 0 || zi > ai {
		t.Errorf("size order %q", texts)
	}
	click(t, tt, "a.go")
	if selected != 1 || changed != 2 {
		t.Errorf("selected %d changed %d", selected, changed)
	}
	cues(t, before, sound.Select, sound.Select)
	// 宿主从别处换排序（工具条、从存档恢复）：行序得跟着重排。桥只挂了把信号抄回
	// 宿主那一头时，信号听不见这次改动，ordered 停在装配那一刻算好的 Size 序。
	sort = SortName
	settles(t, tt)
	tt.Frame()
	if texts := tt.Texts(); slices.Index(texts, "z.txt") < slices.Index(texts, "a.go") {
		t.Errorf("宿主写 sort=SortName 后行序 %q", texts)
	}
	// 外写是程序改的状态，不算用户改动：OnChange 只该由点击推。
	if changed != 2 {
		t.Errorf("宿主换排序不该算成用户改动: changed %d", changed)
	}
}

func TestFileGrid(t *testing.T) {
	list := sampleFiles()
	selected := 0
	tt := ui.NewTester(padded(func() { FileGrid("Grid", list, &selected, FileGridOptions{}) }), 500, 300)
	settles(t, tt)
	// 点一下要看得见的变化：底色与描边绑的是镜像信号的取值函数。
	beforeImage := bytes.Clone(tt.Image().Pix)
	before := baseline()
	click(t, tt, "a.go")
	settles(t, tt)
	if selected != 1 || bytes.Equal(beforeImage, tt.Image().Pix) {
		t.Errorf("selected %d, selection has no visible change", selected)
	}
	cues(t, before, sound.Select)
	// 宿主从别处改选中（键盘走位、从存档恢复）：亮的那格得跟着换。原先这里写着
	// 「宿主写 selected 推不动视图」，正是这座桥少了轮询那一头的自供。
	selected = 0
	settles(t, tt)
	tt.Frame()
	if !tt.Checked("z.txt") || tt.Checked("a.go") {
		t.Errorf("宿主写 selected=0 后: z.txt=%v a.go=%v", tt.Checked("z.txt"), tt.Checked("a.go"))
	}
}

func TestFileIcon(t *testing.T) {
	if glyph("main.go") != "file-code" || glyph("photo.png") != "image" || glyph("unknown") != "file" {
		t.Error("wrong extension icons")
	}
	// 图标跟着名字走，所以名字得是信号：1.0 的件只在装配那一轮读参数，
	// Dynamic 里读信号才会在换名时重画。
	name := ui.NewSignal("main.go")
	tt := ui.NewTester(padded(func() {
		ui.Dynamic(func() { FileIcon(name.Get(), FileIconOptions{}) })
	}), 100, 100)
	settles(t, tt)
	if !tt.HasText("GO") {
		t.Errorf("texts %q", tt.Texts())
	}
	name.Set("photo.png")
	if !moves(tt, 100*time.Millisecond) || !tt.HasText("PNG") {
		t.Errorf("icon does not swap: %q", tt.Texts())
	}
	panics(t, func() { renderFileIcon("") })
}

func renderFileIcon(name string) {
	ui.Render(func() { FileIcon(name, FileIconOptions{}) }, 100, 100, 1)
}

func TestDropzone(t *testing.T) {
	paths := []string{}
	tt := ui.NewTester(padded(func() { Dropzone("Upload", &paths, DropzoneOptions{}) }), 500, 250)
	settles(t, tt)
	if !tt.HasText("Drop files here") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	called := false
	ui.Render(func() {
		if !called {
			appendDrop(ptrSlice(&paths, "paths"), []string{"/tmp/a", "/tmp/b"})
			called = true
		}
	}, 100, 100, 1)
	if len(paths) != 2 || paths[1] != "/tmp/b" {
		t.Errorf("paths %q", paths)
	}
	cues(t, before, sound.Drop)
}

func TestUploadList(t *testing.T) {
	uploads := []UploadItem{{Name: "a.txt", Size: 1000, Progress: 0.4}, {Name: "b.go", Size: 2000, Progress: 0.8}}
	tt := ui.NewTester(padded(func() { UploadList("Uploads", &uploads, UploadListOptions{}) }), 500, 300)
	settles(t, tt)
	if !tt.HasText("40%") || !tt.HasText("400 B") || !tt.HasText("80%") {
		t.Errorf("texts %q", tt.Texts())
	}
	before := baseline()
	click(t, tt, "Cancel b.go")
	if len(uploads) != 1 || uploads[0].Name != "a.txt" {
		t.Errorf("uploads %v", uploads)
	}
	cues(t, before, sound.Close)
	settles(t, tt)
	before = baseline()
	click(t, tt, "Cancel a.txt")
	settles(t, tt)
	if len(uploads) != 0 || !tt.HasText("No uploads") {
		t.Errorf("empty uploads %v texts %q", uploads, tt.Texts())
	}
	cues(t, before, sound.Close)
	// 宿主从别处加一项（后台任务排队、断点续传恢复）：行与卡头的平均完成度都得跟着
	// 出来。切片换的是底层数组，桥不轮询宿主那一头就看不见，空态一直挂着「No uploads」。
	uploads = append(uploads, UploadItem{Name: "c.md", Size: 3000, Progress: 0.5})
	settles(t, tt)
	tt.Frame()
	if !tt.HasText("c.md") || !tt.HasText("50%") || tt.HasText("No uploads") {
		t.Errorf("宿主 append 一项后: %q", tt.Texts())
	}

	// 已完成的一项自己不给取消键，只有宿主能把它移走：完成态另挂一棵看。
	done := []UploadItem{{Name: "c.md", Size: 10, Progress: 1}}
	fin := ui.NewTester(padded(func() { UploadList("Uploads", &done, UploadListOptions{}) }), 500, 300)
	settles(t, fin)
	if !fin.HasText("Done c.md") || fin.HasText("Cancel c.md") || !fin.HasText("100%") {
		t.Errorf("done texts %q", fin.Texts())
	}
}

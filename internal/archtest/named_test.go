package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path"
	"sort"
	"strings"
	"testing"
)

// 导出件点名：凡登记过 tiers 的包（校验器自己除外），每个导出顶层函数都得在同包的
// _test.go 里被点到名字。它管的是「公开面有没有人 test 过」这一件事——一个没人点名的
// 导出函数，改坏了编译器不会报、demo 那一页也照样画得出来，只有宿主升级时才发现它早就不是那样用的。
//
// 只管函数，不管类型与变量：Options 结构体、变体表、颜色常量这类东西被「凑数引用」
// 一下毫无意义（var _ = button.ButtonOptions{}），而函数是行为的入口，点得到名字就
// 说明有人真的调用过它。签名、一文件一导出件那些规矩由 checkComponents 守着，互不重叠。

// namedDebt 是还没被同包测试点名的导出顶层函数，逐个点名挂账，形状照 lengthDebt：
// 只减不增——新增导出函数却不写测试会红，欠的那笔还掉了就得把行删掉（checkNamed 两头
// 都查，欠着不删与凭空多出来一样红）。下面分两段：上一段说得清「同包测试本来管不着」，
// 下一段全是欠账——画得出来不代表测过，补完测试删行，别把欠的那一段当豁免表用。
var namedDebt = map[string]bool{
	// —— 同包测试管不着的：
	// 两扇窗要开真窗口才见效（本包测的是 Frame 的算式与 newFrame），Gutter 就一个常数。
	"shell.NewSidebar": true, "shell.NewWindow": true, "shell.Gutter": true,
	// theme 这几个读的是当前那一帧的主题快照，装配期之外问不出答案；令牌与档位另有测试。
	"theme.DefaultElevation": true, "theme.DetectPlatform": true, "theme.Edge": true,
	"theme.HeadingFont": true, "theme.PaletteOf": true, "theme.SansFont": true, "theme.Scale": true,
	// sound.ResetRecent 是给别的包的测试清播放记录用的复位口，本包拿它测自己没意义。
	"sound.ResetRecent": true,
	// uitest 是测试助手：OpenAt 只比 Open 多一个时钟起点，名字由用它的那些包的测试点。
	"uitest.OpenAt": true,
	// software.InstallPackage 要把落地的包交给本机去装、去跑，测试不能真动这台机器。
	"software.InstallPackage": true,

	// —— 以下是欠账。绘制件那一面有 examples/demo 逐件自动渲染兜着（画不出来会红在
	// examples/demo 的 gapLedger），但那只是「没崩」，不是「按承诺画出来了」。
	// appkit：宿主聚合层。带过滤框的下拉、侧栏行、键帽、二维码，以及要开一扇窗才问得
	// 出来的 Busy/PeekBusy/Hold（uitest.Open 顶得住，本包还没写过这样的用例）。
	"appkit.Busy": true, "appkit.ChooseSearch": true, "appkit.ChooseSearchFixed": true,
	"appkit.Hold": true, "appkit.Hotkey": true, "appkit.NavExternal": true,
	"appkit.NavMarkBox": true, "appkit.NavMarkRow": true, "appkit.PeekBusy": true, "appkit.QRCode": true,
	// code.AnsiText：ansi_text_test.go 测的是它体内的 ansiInk，导出那一层没人点过名字。
	"code.AnsiText": true,
	// flag.Gallery、icon.Gallery/View：一排素材的展示件，本包的测试只管解析。
	"flag.Gallery": true, "icon.Gallery": true, "icon.View": true,
	// flow.Bezier：水平三次边的控制点，纯几何，一条表驱动测试就能还。
	"flow.Bezier": true,
	// form.SettingsSections：设置页右半内容的绘制入口，settings_page_test.go 测的是页面整体。
	"form.SettingsSections": true,
	// hotkey：键帽与 tooltip 是绘制与拼装，IsBare/EditsField/RevealMods 是纯判据。
	"hotkey.Badge": true, "hotkey.Caps": true, "hotkey.EditsField": true,
	"hotkey.IsBare": true, "hotkey.RevealMods": true, "hotkey.Tip": true,
	// kit：把 mygo 的 Value 接成 getter 的那一族（Read*）就是一行转接，测出来只能重复
	// 一遍签名；其余（Hover/Pressed/Ramp/Cycle/EveryTick/Mirror/Busy/TrackOpen）要一帧窗口
	// 或一支画笔才有答案。IndexFold、Marked 是纯函数，属最该补的那两条。
	"kit.ArriveFade": true, "kit.Busy": true, "kit.Cycle": true, "kit.EveryTick": true,
	"kit.Hover": true, "kit.IndexFold": true, "kit.Marked": true, "kit.Mirror": true,
	"kit.Pressed": true, "kit.Ramp": true, "kit.Read": true, "kit.ReadCount": true,
	"kit.ReadInt": true, "kit.ReadNum": true, "kit.ReadSpan": true, "kit.ReadTime": true,
	"kit.TrackOpen": true,
	// layout.ScrollEdge：给自绘控件单独算那条边缘效果，绘制件由 demo 那一页过一遍。
	"layout.ScrollEdge": true,
	// notes：笔记的算式与迁移。本包 21 份测试测的是存储、树与导出那几族，导出的纯函数
	// 大多只在 notebook 与宿主的用例里被间接跑到——这一段是最该先还清的。
	"notes.CopyNoteAssetsBeside": true, "notes.Decode": true, "notes.DefaultPDFFormat": true,
	"notes.DescendantFolders": true, "notes.ExportFilename": true, "notes.HTMLPage": true,
	"notes.ImageRef": true, "notes.Merge": true, "notes.MigrateGlobalNote": true,
	"notes.MigrateProfileNotes": true, "notes.NoteContent": true, "notes.PDFPaperLabel": true,
	"notes.PDFPapers": true, "notes.ParseStamp": true, "notes.PayloadSize": true,
	"notes.RenameNote": true, "notes.RevisionOf": true, "notes.RowKey": true,
	"notes.TouchUpdated": true,
	// smithchart：本仓自研的阻抗几何（ours 里只免签名与一文件一导出件），公开面是一族
	// 纯算式与格式化，20 份测试按图形与迹线组织，没逐件点名。
	"smithchart.BuildMatchWaypoints": true, "smithchart.FormatFarad": true,
	"smithchart.FormatGamma": true, "smithchart.FormatHenry": true,
	"smithchart.FormatWavelengths": true, "smithchart.GammaMagFromPowerRatio": true,
	"smithchart.InsideUnitDisk": true, "smithchart.MatchPathTrace": true,
	"smithchart.PreparePictureProps": true, "smithchart.SweepTrace": true,
	"smithchart.TrailTrace": true, "smithchart.ValidLoadZ": true,
	"smithchart.ZFromForwardReflectDBm": true, "smithchart.ZFromReflectCoeff": true,
	// software 这两条是判据与解析（能不能装、地址的源），纯函数，该补。
	"software.Installable": true, "software.Origin": true,
}

// checkNamed 判定这个文件声明的导出顶层函数在同包测试里被点到名字没有。
// tested 是该目录 _test.go 里出现过的标识符集合，由 namedRefs 先走一轮收齐——
// 点名信息天生跨文件（button/x_test.go 点的是 button/y.go 里的函数），所以它不能像
// 别的守卫那样只看单个 AST，必须由调用点把整包的引用面备好再逐文件判定。
func checkNamed(dir, file string, tested map[string]bool, f *ast.File) []string {
	if strings.HasSuffix(file, "_test.go") {
		return nil
	}
	var bad []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !fn.Name.IsExported() {
			// 方法不算：它挂在类型上，点名机会在类型的那条测试里；导出类型与变量
			// 同样不进这道闸门（见上面的口径说明）。
			continue
		}
		key := dir + "." + fn.Name.Name
		_, named := tested[fn.Name.Name]
		_, owed := namedDebt[key]
		switch {
		case !named && !owed:
			bad = append(bad, fmt.Sprintf("%s: %s is not named by any test in this package (write one or list it in namedDebt)", file, key))
		case named && owed:
			bad = append(bad, fmt.Sprintf("%s: %s is tested now, drop its namedDebt row", file, key))
		}
	}
	return bad
}

// namedRefs 走一轮仓库，把每个目录 _test.go 里出现过的标识符收成 dir -> 名字集合。
// 收标识符本身与选择器的成员名：包内测试直接写 Foo()，外部测试包写 button.Foo()，
// 两条都算点名。用 AST 而不是拿正则扫文本：注释里提一嘴不算 test 过。
func namedRefs(t *testing.T) map[string]map[string]bool {
	t.Helper()
	refs := map[string]map[string]bool{}
	fset := token.NewFileSet()
	walk(t, func(rel string, src []byte) {
		if !strings.HasSuffix(rel, "_test.go") {
			return
		}
		dir := path.Dir(rel)
		f, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution)
		if err != nil {
			// 解析不过的测试文件编译器已经报红了，这里不重复一句，只把它当成没点过名。
			return
		}
		set := refs[dir]
		if set == nil {
			set = map[string]bool{}
			refs[dir] = set
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.Ident:
				set[x.Name] = true
			case *ast.SelectorExpr:
				set[x.Sel.Name] = true
			}
			return true
		})
	})
	return refs
}

// TestNamedDebtResolves 反向对账 namedDebt 本身：每一行都得还对应着一个真实存在的
// 导出顶层函数。函数被改名或删掉时 checkNamed 不会再经过它（它只遍历文件里声明的函数），
// 于是欠账会悄悄变成「已还」——而实际发生的是公开面少了一件，没人提过测试的事。
func TestNamedDebtResolves(t *testing.T) {
	declared := map[string]bool{}
	fset := token.NewFileSet()
	walk(t, func(rel string, src []byte) {
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return
		}
		dir := path.Dir(rel)
		if _, ok := tiers[dir]; !ok || dir == "internal/archtest" {
			return
		}
		f, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution)
		if err != nil {
			return
		}
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.IsExported() {
				declared[dir+"."+fn.Name.Name] = true
			}
		}
	})
	for key := range namedDebt {
		if !declared[key] {
			t.Errorf("namedDebt lists %s, which is no longer an exported top-level func: drop the row", key)
		}
	}
}

// TestNamedDebtList 只在 NAMED=1 时跑：把当前还没被点名的导出顶层函数按 key 印出来，
// 供补挂账时复制。它不改文件——闸门要红就得红在 namedDebt 那张表上，让工具替它写表
// 等于把「为什么可以不测」这个问题从人手里拿走。
func TestNamedDebtList(t *testing.T) {
	if os.Getenv("NAMED") == "" {
		t.Skip("NAMED=1 才列清单")
	}
	fset := token.NewFileSet()
	tested := namedRefs(t)
	var keys []string
	walk(t, func(rel string, src []byte) {
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return
		}
		dir := path.Dir(rel)
		if _, ok := tiers[dir]; !ok || dir == "internal/archtest" {
			return
		}
		f, err := parser.ParseFile(fset, rel, src, parser.SkipObjectResolution)
		if err != nil {
			return
		}
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			key := dir + "." + fn.Name.Name
			if _, named := tested[dir][fn.Name.Name]; !named && !namedDebt[key] {
				keys = append(keys, key)
			}
		}
	})
	sort.Strings(keys)
	for _, k := range keys {
		t.Logf("%q: true,", k)
	}
	t.Logf("欠账 %d 条", len(keys))
}

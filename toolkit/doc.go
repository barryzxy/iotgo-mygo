// Package toolkit 是小工具箱：一件工具一块面板，按分节收进目录，
// 页面把「此刻看哪件」交给宿主的两根指针。分层上属 tier 6，站在类目包之上，
// 因此可以直接复用 code、appkit 那些现成面板。
//
// 宿主接一只工具箱只要三步：
//
//	groups := append(toolkit.Builtin(), toolkit.Group{
//		ID: "modbus", Name: "Modbus", Tools: []toolkit.Tool{{
//			ID: "lrc", Name: "LRC checksum", Icon: "calculator",
//			Build: func() { a.modbusLRC() }, // 面板画什么由工具自己说
//		}},
//	})
//	page := toolkit.Page(&a.section, &a.tool, groups, toolkit.PageOptions{
//		Words: toolkit.PageWords{Title: "Toolbox"},
//	})
//
// 目录是纯数据：Tool 带 ID、名称、说明、图标与一个 Build，页面按目录画左栏的
// 分节、中栏的列表和右面的面板，搜索跨全目录取命中。宿主加一件工具就是往
// 目录里添一条，不必改页面，也不必自己画列表——各应用仓里那批重复的 rail 工具
// 因此只留一份版式。
//
// 库没有自己的翻译器：页面上的每句话都是 PageWords 的一个字段，带英文默认，
// 宿主覆盖它已经译好的那几个。工具的 Name、Description 与 Keywords 本来就是
// 宿主的字符串，库不碰。
//
// 输入状态住在目录里，不住在页面里。Builtin 每次取回的是同一份目录（克隆的
// 切片、同样的指针），所以页面重装配——换工具、拖分隔柄、开合右栏——不会把
// 用户敲进去的东西抹掉。宿主自建工具时也应把 *string、*int64 这类绑定放在
// 自己的 app 结构体或目录闭包捕获的状态里。
package toolkit

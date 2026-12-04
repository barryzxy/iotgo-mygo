// Package navigation 放导航族组件：页签栏、分页、可拖拽侧边导航，
// 后续还会收进面包屑、步骤条与折叠导航。它们只负责「切到哪」，
// 内容面板由宿主按选中值自行构建。
//
// # 页签的用法
//
// selected 保存在应用模型中，调用前用 c.Key 指定组件身份。返回的 Root/List
// 是当前构建轮的元素，不能保存到模型。新增和关闭只上报，处理时机在 Tabs 返回之后：
//
//	result := navigation.Tabs(c.Key("pages"), &app.selected, app.items, navigation.Options{
//		Type:     navigation.Highlight,
//		Closable: true,
//		Addable:  true,
//		Words:    navigation.Words{Close: "关闭页签", Add: "新增页签", More: "更多页签"},
//		Layout:   func(root ui.Element) { root.Grow(1).MinWidth(0) },
//	})
//	if result.Closed >= 0 { /* 先确认，再删除模型中的对应项 */ }
//	if result.Added { /* 打开新增表单 */ }
//
// 空列表把 selected 设为 -1；非空时钳制到合法下标。索引 API 不跟踪业务 ID，
// 宿主删除或重排时需维护 selected，尤其删除当前项之前的其他项。
// Disabled 禁止输入选择/关闭，NoClose 保留不可关闭页签。BeforeLeave 只拦截用户
// 点击、方向键和更多菜单的切换，不拦截程序主动修改 selected 或删除后的归一化。
// 回调必须是同步判定；异步保存/确认由宿主返回 false 后自行处理。
//
// # 页签的 Flex 与插槽
//
// 默认内容宽度，Overflow: Scroll；Justify: Fill 等分剩余空间。
// TabLayout 在预设之后调用，可用 Grow/Shrink/Basis/MinWidth/MaxWidth 等覆写
// 单项布局。MyGo 的 Grow 会隐式设置零基准；固定项建议显式给 Basis 与 Shrink(0)。
// Gap 为 nil 时使用主题间距，new(float32(0)) 显式取消间距。
// Layout/TabLayout 只同步配置传入元素，不在其中创建子元素，不保存元素。
// TabStyle 在默认外观之后同步配置背景、边框和文字等视觉属性；不创建子元素、
// 不修改布局或选中值、不保存元素。语义图标/标记仍通过 Leading/Trailing 构建。
// 启用 Addable 的默认自然尺寸布局中，新增按钮紧随末项，剩余空白留在操作之后；
// Suffix 仍固定在栏尾。空间不足时只压缩页签可见区，新增按钮不随内容滚动。
// Fill、非 Start 对齐、自定义 TabLayout 和 Wrap 仍按完整可见区布局。
//
// Prefix/Suffix 是整个栏的前后插槽：前缀 → 页签可见区 → 新增/更多 → 后缀。
// nil 不占位，两端固定、不跟随滚动。输入框等需由宿主给出有界尺寸；页签区
// 占用其余空间。插槽不是 tablist 的一部分，输入与页签导航分离，独立 key 保持
// 其他插槽增删时的身份。Leading/Trailing 则是单项插槽，覆盖 Icon/Badge。
// 插槽可以自绘，但不要在遍历期间就地修改页签集合；通过宿主延后动作处理。
//
// Top/Bottom 横向，Left/Right 纵向；宿主负责把栏放在内容对应一侧。
// 纵向栏必须有有界高度，横向栏需要有界宽度。Wrap 只让列表换行/换列，不滚动；
// None 裁切主轴，不提供更多菜单。固定插槽总尺寸超过空间时，宿主应减少其内容。
// ScrollState 非 nil 时绑定宿主持久状态，左右按钮可直接对它调用 ScrollTo；
// 滚轮、更多菜单和选择后自动定位共用该状态，不应再包一层同轴滚动容器。
// KeepScrollbars 决定溢出时是否常驻；滚动条宽度、命中区和颜色均继承应用主题。
// 标签省略时完整名称仍用于无障碍和 Tooltip，图标/计数/关闭按钮不收缩。
//
// # 原生外观与依赖
//
// 页签对应 Naive UI 的 line/bar/card/segment 外观，另有轻底色 Highlight。
// 不提供 DOM、CSS、面板挂载策略、面板切换动画、悬停触发、拖拽排序。
// 能力对照（描述能力，不承诺与 Naive UI 像素或 API 一致）：
//
//	Naive UI                   navigation
//	line/bar/card/segment      Line/Bar/Card/Segment，另有 Highlight
//	placement                  Top/Bottom/Left/Right
//	closable/addable           Closable/Addable，事件由 Result 返回
//	before-leave               BeforeLeave 同步判定
//	justify-content/flex       Justify、Layout、TabLayout
//	prefix/suffix              Prefix/Suffix 栏级插槽
//	溢出与换行                 Scroll/Wrap/None，Scroll 附更多菜单
//	面板及 display-directive   由宿主按 selected 构建，不托管面板
//
// 三档 Size 按主题间距缩放，颜色读取 c.Theme()，组件不安装主题。
// 默认操作符号原生绘制；Item.Icon 接受 *ui.SVG，调用方可使用 Lucide 或任意 SVG。
// Draw 回调只捕获几何和颜色，避免弹窗离场重放旧句柄。
//
// # 来源与验证
//
// 页签族封装抽自 tmai-iotgo-modbus/internal/tabsx，保留原项目 AGPL-3.0 许可证。
// 译文经 Words 注入，本包不建立全局语言状态。go test ./navigation -count=5 验证
// 输入、布局与生命周期；设置 MM_FRAMES 后 TestFrames 生成外观检查图，
// 不对装饰像素做脆弱断言。
// MyGo v0.11.1 的 vet 对任何结构体中的 Element 字段都会报警，尚不能区分
// Result 这种本轮返回对象与持久模型。Root/List 按上述契约使用，不为规避诊断改用
// 类型别名或间接字段；应用状态中仍禁止保存 Result。
package navigation

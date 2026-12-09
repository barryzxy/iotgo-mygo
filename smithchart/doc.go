// Package smithchart 绘制 Smith 图：馈线阻抗、反射系数与驻波比，
// 画在反射系数平面的圆盘上。
//
// 此处不识协议、文件或应用文案。阻抗由调用方提供，已按其参考归一化；
// 图表在显示它的视图中一次调用即可：
//
//	smithchart.Chart(c, smithchart.Props{
//		Points: []smithchart.Point{{Z: smithchart.Z{R: 2.4, X: -0.2}, VSWR: true}},
//		Labels: smithchart.Labels{Rings: true, Resistance: true, Reactance: true},
//		View:   &a.smithView,
//	示例：	Label:  "Feeder impedance",
//		OnPick: a.noteSmith,
//	})
//
// 图表自身平面为 |Γ|≤1 的圆盘，轴向与纸质图一致向右、向上，
// 圆心为匹配负载。Z 与 Gamma 在阻抗与平面位置间互转：
// Γ = (z − 1) / (z + 1)，电阻映射为圆心 (r/(1+r), 0)、半径 1/(1+r) 的圆，
// 电抗映射为圆心 (1, 1/x)、半径 1/|x| 且限于盘内的一段弧。两族构成网格。
//
// 图表无自有像素，单次 Draw 用 ui.Path 绘制：路径无弧命令时
// 一段弧最多四条三次曲线；静态数据不求帧——数据变化由持有它的应用重建并绘制。
// 指针用同一映射读回阻抗；方向键移动读数；Props.Snap 可将指针拉到
// 最近扫掠或网格交叉而不带动键盘步进；所示内容亦向辅助技术宣读，
// 因而它是图表而非静态图。FormatZ 与 FormatGamma 按图表写法格式化读数，
// 供应用在圆盘旁重复显示。
//
// 圆边刻度与纸质图及 vue-smith-chart 一致：向发生器方向的波长，
// 每 0.002 波长一刻、每 0.01 标数；向负载方向同一位置反向读数，
// 相距半波长；反射系数角度每 2° 一刻、每 10° 标数。
// Labels.Rings、Labels.RimLoad、Labels.RimDegrees 分别启用三列；
// Labels.FineGrid 在命名环弧下铺稠密网便于插读；
// Props.Rotate 绕中心旋转整图——半圈即为导纳图，读数不变仅朝向相反。
//
// vue 将刻度组随图旋转，数字侧立沿圆边；此处数字直立，
// 列距由字形宽度决定。故图表向布局所索空间由刻度实测，
// 字号更大则刻度带更宽。
//
// 纸质图不用截图窗口的主题色，故 Scheme 提供四套现成外观：
// 仪器屏、幻灯片、期刊图与复印用四灰阶。Scheme.Palette 供 Props.Palette 使用；
// 三条规则：色相来自 scheme，深浅来自 level——读者所循线条用 scheme 全色，
// 网格与面对比用 face 混色——亮度来自主题，因印刷深墨与暗窗同色会消失。
// scheme 只命名五类角色：扫掠、第二网、驻波环、等 Q 弧与标记；盘面、圆边与数字仍用主题色。
//
// 色相之外再以线型区分，单色复印、色盲与小图都会丢色。
// Style 表示线型——实线、虚线、长虚线、点划、点线——图案按线宽计量，
// 小图仍能看出断续。Palette.AdmittanceWidth 为第二网线宽，标示读数取自哪一网：
// 另一网更细，与纸质图一致。
package smithchart

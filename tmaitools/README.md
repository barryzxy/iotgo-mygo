# tmaitools：小工具箱的一页

把「一堆各自独立的小工具」装进同一页：左栏分节、中栏工具列表、右边面板区，
最右留给宿主自己的侧栏。参考实现是 tiny-rdm 网页版的 `views/toolkit`。

分层上属 tier 5，与 `code` 同层：它向下 import 各叶子类目（`button`、`layout`、
`feedback`、`kit`），但够不到同层的 `code`，所以把 Base64、JSON 那些现成面板收进
一份内置目录是上一层 `toolkit` 的活；本包只给页面与四十二件自摆的计算面板。
工具箱要的是一扇已经开好的窗，不是开窗的活，因此也不 import `shell`。

## 本层提供

| 入口 | 说明 |
|---|---|
| `Page` | 整页三栏（+ 宿主右栏）。签名为 `Page(section, tool *string, groups []Group, o PageOptions)` |
| `Tool` / `Section` / `Group` | 目录的三层：一件工具、一档可点的分节、一个大分类 |
| `PageOptions` | 文案、三根可拖宽度、右栏插槽与开合、选中回调 |
| `PageWords` | 页面上的每一句话，留空的用英文默认；库不带翻译器 |
| `List` / `Matches` / `NormalizeQuery` / `Hit` | 中栏该列哪些行、怎么命中，纯函数，宿主可自拼筛选 |
| `RadixTool` | 进制换算：一处输入，二/八/十/十六四行读数，各带复制 |
| `ProgTool` | 程序员计算：按 8/16/32/64 位档做与、或、异或、非、移位与字节序反转，另给有符号读法与置位数 |
| `BitmaskTool` | 位掩码：8/16/32 档逐位点翻，可给每一位语义名 |
| `CIDRTool` | 网段：一个地址配一档前缀，七行读数把段、掩码、反掩码与首尾主机一次给全 |
| `EndianTool` | 字节序：同一枚数摆成大端、小端与两种半交换 |
| `BCDTool` | 压缩 BCD：十进制串与字节串来回，每字节两位、高半字节在前 |
| `VarintTool` | 变长整数：从字节串里读出一个数，或把一个数写进去，另说用了几个字节、还剩几个 |
| `IEEE754Tool` | 单精度摊成三十二格，附符号/指数/小数段与那一档分类 |
| `HexDumpTool` | 一串十六进制摆成「偏移 \| 字节 \| 正文」的老式 dump，每行只抄那几位字节 |
| `CRCTool` | CRC：六档参数（CRC-8/ARC/CCITT/Modbus/XMODEM/CRC-32）算同一串字节，另给十进制与线上字节序 |
| `URLTool` | 百分号编码：按一段值与按整串 URL 两档并排，反向严格解、解不开只报前半 |
| `ColorTool` | 色值：一处输入，一块色样加 Hex/RGB/HSL/CSS/亮度五行读数，只在真带透明时多一行 Alpha |
| `CaseTool` | 大小写：同一段字并排五份读数（全大、全小、互换、标题、句首），只读不写回 |
| `AsciiTool` | ASCII：一个码位摊成十进制、十六进制、位串、字形与缩写，附一排控制码方格可直接点选 |
| `CNAmountTool` | 数字转中文大写：一行票据上的大写金额（元角分、四舍五入），一行逐位大写 |
| `ResistorTool` | 色环电阻：一个阻值摆成四环或五环，另给容差与它摊成的区间；`4k7`、`R47`、`0m5` 那几种写法都认 |
| `LedTool` | LED 限流电阻：供电、灯压与目标电流算该要几欧，再到 E6/E12/E24 里往上取一颗买得到的，另报实际电流与功耗 |
| `ParallelTool` | 电阻串并联：一串阻值同时给并联与串结合计，另报读到几颗（小数写点、逗号算分隔） |
| `DividerTool` | 电阻分压：上下臂分出的电压、分压比与这一串的漏流，给了满量程就多一行 ADC 码（越界照报不裁） |
| `LoopTool` | 4-20 mA 回路：量程两端配读到的电流，摊成工程量与量程百分比，另给取样电阻上的电压；0 mA 与 4 mA 不是一回事 |
| `BaudTool` | 波特率分频：时钟配目标波特率与过采档位，给整数分频、实际速率、百分比误差，以及摊到整帧末位的偏移 |
| `RCTool` | 一级 RC：电阻配电容（pF/nF/µF 三档），给时间常数、拐角与「进到 1 % 以内」要多久 |
| `PwmTool` | PWM 占空比：供电配占空比摊平后的平均电压，填了频率再多三行——一拍多长、通断各多长 |
| `ResistorPowerTool` | 电阻额定功率：U²/R 算吃掉几瓦，对着一档封装的额定点比一比，另给占比与这个阻值上的最大电压 |
| `JunctionTool` | 结温：耗散功率乘热阻加到环境上，报结温与离上限还剩几度（超了保留负号，不抹成 0） |
| `AwgTool` | AWG 线规：一档号数给线径、截面、圆密耳、每米电阻与就近的公制截面，全按定义算，不查表 |
| `WireDropTool` | 铜线压降：电流、单程米数、截面与供电，算出去回的回路电阻、压降、占供电几成与损耗 |
| `TraceWidthTool` | PCB 走线：按 IPC-2221 由电流与允许温升反解截面积与线宽，外层内层与 0.5–3 oz 各一档 |
| `ViaCurrentTool` | 过孔载流：把孔壁剪开摊平成一段走线，给等效线宽、孔壁截面积与它带得了几安 |
| `SmdCodeTool` | 贴片丝印码：把料盘上那三位数读成阻值（472 是 4.7 k、000 是跳线），反向只给放得下的最短串 |
| `ESeriesTool` | E 系列取档：把要的阻值折成 E6/E12/E24 上真买得到的一颗，另给上下邻与差了几成 |
| `TraceAmpsTool` | 走线载流反查：把已画好的线宽乘回铜厚交给同一条 IPC 曲线，读不出长度就四行读数一起撤 |
| `BoardUnitsTool` | 板上单位：一串带后缀的字摊成 mil、mm、µm、in 与 oz，复数与逗号小数点都认 |
| `CrystalTool` | 晶振负载电容：Cl 减杂散折成两颗对地电容，再取 E 档上买得到的一对，另报装上去差了几 pF |
| `OpAmpTool` | 运放增益：同相与反相两档，给倍数、分贝、输出与输入阻抗（后者那一只由芯片自己定） |
| `BuckTool` | 降压电感：输入输出电压配负载电流与开关频率，给占空比、感量、纹波电流与峰值电流 |
| `BatteryTool` | 电池续航：活动与休眠电流按占比摊成平均，给还能撑多久与纯休眠那一档 |
| `ModbusFcTool` | Modbus 功能码：一个字节读成规范名、它的数据区与一次请求能带几个对象；置了高位就点破那是异常响应 |
| `ModbusExTool` | Modbus 异常码：失败的功能码配异常字节，摆出回帧那三个字节与规范名、常见成因 |
| `ModbusLrcTool` | ASCII 帧的 LRC：给载荷算校验并连补好的整帧与带 CRLF 的一行一起抄，或反过来验一帧自带的 LRC |
| `MqttTopicTool` | MQTT 主题与过滤器：数层数与字节数，判过滤器能否命中主题，通配符写错位置各报一句 |
| `OpcuaNidTool` | OPC UA 节点 ID：拆开 `ns`/`nsu`/`svr` 与前缀标识，认得 `i=`/`s=`/`g=`/`b=` 四种 |

## 加一件工具

宿主只需 append 一条 `Tool`，不必改页面、不必自己画列表：

```go
groups := []tmaitools.Group{{
	ID: "grp-hw", Name: "Hardware",
	Sections: []tmaitools.Section{{
		ID: "resistor", Name: "Resistor",
		Tools: []tmaitools.Tool{{
			ID: "bands", Name: "Band code", Description: "Read a 4-band resistor.",
			Icon: "circuit-board", Keywords: []string{"color code", "ohm"},
			Build: func() { myToolPanel() },
		}},
	}},
}}
page := tmaitools.Page(&a.toolSection, &a.toolName, groups, tmaitools.PageOptions{})
```

想要一份现成的目录（四十二件面板连同 `code` 的 Base64、JSON、哈希、Unix 时间、正则
测试一起摆好），取 `toolkit.Builtin(toolkit.Options{T: i18n.T})`，它返回的就是本包的
`[]Group`——那一份把每句给人看的字都过一遍宿主的 `T`，本包的 `PageWords` 只管页面自己的
那十来句。

`ID` 全目录唯一（它是路由标识，不是本节内的序号），`Icon` 必须是 `icon.Must`
认得的 kebab 名。这两条连同缺 id、缺名称、分节撞号，都在 `Page` 装配那一趟
`panic` 出来，不等人选到那一行才发现。

## 状态住在哪儿

- 「在看哪一节」「在用哪件」是宿主的两根指针：页面经 `kit.MirrorPtr` 镜像成信号，
  所以宿主在别处写它（快捷键、存档恢复、rail 上的最近使用），页面下一帧跟上；
  页面自己补齐的默认选中也写回这两根指针。
- 搜索词不是宿主的状态：它是这一页的临时输入，页面拆掉它就没了。
- 工具的输入值住在你自己的 `Build` 闭包里：本包不藏任何状态，件只认宿主给的指针。
  `toolkit.Builtin` 那几件共用它包级的 `draft`（文本）、`nums`（数字）、`parts`
  （色环、限流、串并联、分压、贴片码、取档、晶振、运放各自的格子）、`signals`（回路、
  波特率、RC、PWM 各自的格子）、`heat`（功率、结温、降压、电池各自的格子）、`copper`
  （线规、压降、走线、过孔、反查、单位各自的格子）与 `proto`（功能码、异常码、载荷与
  整帧、主题与过滤器、节点 ID 各自的格子），为的是页面随换页重装时不把人算到
  一半的东西清掉；要各窗独立或落盘，就在自己的 `Group` 里绑宿主自己的变量。

## 写一件计算件

`panel.go` 那几颗私有件是那四十二件工具的同一张脸：`face`（小标题在上）、`readout`（定宽标签 +
等宽值 + 复制钮）、`wideReadout`（同上一行，但值允许折三行——大写金额、六十四位那串二进制
与转好的一段文，截断即失效）、`badNote`（那一行「这么写解不出来」）、`cell`（一格方格）、
`picker`（宿主存值、按钮组要下标的那一排开关）、`paneColumn`（面板自己的竖轴）。
新工具照着它们摆，别另起一套间距与字号。

值一律绑宿主的指针，件内不存副本；宿主可能是裸指针，所以读数走 `kit.Mirror`——
镜像的类型挑能按 `==` 说准的那个：浮点位工具镜像的是 `math.Float32bits` 出来的
`uint32`，因为 NaN 不等于自己，镜像 `float32` 会让每一轮轮询都被判成「宿主改了」。

整棵树只装配一轮：换分节、换工具、改搜索词、开合右栏各自由自己的信号重画那一块。
搜索时列表重排但面板区不动——人一边搜一边看的那件工具不该被搜索结果换掉。

```go
import "github.com/barryzxy/iotgo-mygo/tmaitools"
```

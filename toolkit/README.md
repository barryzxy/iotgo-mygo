# toolkit：内置的那份小工具目录

一页工具箱的「开箱即用」那一层：`Builtin(Options{})` 返回一份摆好的目录，把它交给
`tmaitools.Page` 就有左栏分节、中栏列表、右边面板。页面本身、目录数据结构、那四十二件
自摆的计算面板都在 [`tmaitools`](../tmaitools/README.md)，本包只剩拼合。

分层上属 tier 6，与 `shell` 同层、彼此不 import。它站在这儿的唯一理由是拼合：
`tmaitools` 与 `code` 都在 tier 5，严格向下的分层里同层够不到同层，能把两边的
面板写进同一份目录的只有这一包。只要页面、不要内置目录的宿主直接 import
`tmaitools`，自己拼 `[]tmaitools.Group` 即可。

## 本层提供

| 入口 | 说明 |
|---|---|
| `Builtin` | 一份内置目录，返回 `[]tmaitools.Group`，可直接喂给 `tmaitools.Page` |
| `Options` | 拼这份目录时要宿主交回来的几样：`T` 是译法钩子，另两样管 Unix 时间的日期排版 |

`Builtin` 里那九节四十七件：

| 分节 | 工具 | 面板来自 |
|---|---|---|
| Numbers & bits | 进制、程序员计算、位掩码、网段、字节序、BCD、varint、IEEE 754、hex dump、CRC | `tmaitools` |
| Encoding | Base64、URL 编解码、JSON 格式化、色值写法 | `code`（URL 与色值那两件是 `tmaitools`） |
| Text & pattern | 正则测试、大小写互转、ASCII 表、中文大写金额 | `code`（后三件是 `tmaitools`） |
| Digest & time | SHA-256、Unix 时间 | `code` |
| Circuits & parts | 色环电阻、LED 限流电阻、电阻串并联、电阻分压器、贴片丝印码、E 系列取档、晶振负载电容、运放增益 | `tmaitools` |
| Signals & timing | 4-20 mA 回路、UART 波特率分频、一级 RC 定时、PWM 占空比 | `tmaitools` |
| Power & heat | 电阻额定功率、结温余量、降压电感、电池续航 | `tmaitools` |
| Wire & PCB | AWG 线规、铜线压降、PCB 走线宽度、过孔载流、走线载流反查、板上单位 | `tmaitools` |
| Protocols & buses | Modbus 功能码、Modbus 异常码、ASCII 帧的 LRC、MQTT 主题过滤器、OPC UA 节点 ID | `tmaitools` |

## 用法

```go
groups := toolkit.Builtin(toolkit.Options{T: i18n.T})
page := tmaitools.Page(&a.toolSection, &a.toolName, groups, tmaitools.PageOptions{
	Words: tmaitools.PageWords{Title: i18n.T("Toolbox")},
})
```

加自己的一件，就往返回的那节 `Tools` 里 append，或者再并一个 `Group`——
`Page` 会替你校验 id 撞号与图标名（装配那一轮 `panic`，不等人点到那行）。

```go
groups := append(toolkit.Builtin(toolkit.Options{T: i18n.T}), tmaitools.Group{
	ID: "modbus", Name: "Modbus", Tools: []tmaitools.Tool{{
		ID: "lrc", Name: "LRC checksum", Icon: "calculator",
		Build: func() { a.modbusLRC() },
	}},
})
```

## 状态住在哪儿

内置这几件的输入值住在包级的 `draft`（文本、Base64、JSON、哈希、帧字节、正则
两框、大写金额、BCD、varint、地址与前缀、色值、ASCII 的码位与读法）、`nums`
（进制、掩码、字节序、位宽、单精度、程序员计算的那三样）、`parts`（色环的阻值与环数、
限流那三格电压电流、串并联那一串字、分压那四格与位宽、贴片那一串丝印、取档的阻值与系列、
晶振那两格电容与档位、运放那两只电阻与接法）、`signals`（回路那四格、
波特率那四格、RC 那三格、PWM 那三格）与 `heat`（额定那三格与电压阻值、结温那四格、
降压那四格与纹波档、电池那五格），
外加 `copper`（线规那一档号数、压降那四格、走线的电流温升铜厚层号、过孔的孔径镀铜与温升、
反查与单位那一串带单位的字）与 `proto`（功能码与异常那一对字节、LRC 那两格载荷与整帧、
MQTT 的主题与过滤器、OPC UA 那一串节点 ID）里，整应用共用一份。
放在包级而不是页面里，是因为页面随宿主换页重装，人敲进去的半截文本与算到一半的数不该被抹掉；
代价是同仓开两页工具箱会读到同一串字。

要各窗独立、或要把值存进配置，就别用 `Builtin`——在自己的 `Group` 里把 `Build`
绑宿主自己的变量，`tmaitools` 那几件与 `code` 那几件都只认宿主给的指针。

## 话说哪一种语言

库没有自己的翻译器，但也不必让宿主逐字段补词：`Options.T` 会收到目录里每一句给人看的
话——分组名、分节名、工具名与说明，以及四十七件面板里的字段标题、按钮字、报错句。递一句
`i18n.T` 进去，整扇工具箱就跟着语言走；换语言时重建那一页即可（与 `tmaitools.PageWords`
同一条口径）。有意不过钩子的有几处：`Keywords` 只喂搜索，中英两边都该按英文别名搜得着；
Base64、JSON、CRC、URL、IEEE 754、SHA-256、BCD、Varint、ASCII 这些专名两桌写的是同一串，没进钩子。
色值那件里的 Hex、RGB、HSL、CSS、Alpha 五行读数标签同理留原文，只有面板名、输入框与那句报错过钩子。
限流电阻那件的 E6、E12、E24 三颗钮也一样——那是标准号不是话；但 `Supply (V)`、`Target (mA)`
是整句过的，单位挂在标题里，宿主想写「供电（V）」就在词条里连着括号一起换。反过来，色环那件的
`Band value` 与限流那件的 `Power dissipated` 有意不沿用面板默认串：宿主那张词表一个键只答得出
一个意思，而 `Value` 已被进制那件占走、`Power` 已被浮点那件占走，撞上去中文界面上的功耗就成了「幂」。
回路、波特率、RC、分压那四件多让出几处，同一条理由：`Actual` 已被限流那件答成「实际电流」，所以波特率那行要了
`Actual rate`；`Error`、`Divider`、`Output`、`Span` 都是通用词，于是分别写成 `Rate error`、
`Clock divider`、`Divider output`、`Span percent`。反过来，`8x`、`16x`、`32x`、`8/10/12/16` 与
`pF`、`nF`、`µF` 那几颗钮的脸与 E6/E12/E24 同列——那是数字和单位符号，不是话，不过钩子。
再往下的四件（串并联、PWM、额定功率、结温）只让出一处、复用两处：串并联那一格填的是一串值
而不是一个数，所以叫 `Resistances` 而不是 `Resistance (Ω)`；后者在额定功率那件里照旧沿用 RC
那件已有的词条，因为问的是同一件事。`Power dissipated` 同理被额定功率的读数行与结温的输入格
共用——那正是人从上一页抄到下一页的那一个数，答两次就会答歪。PWM 的电压格刻意不叫
`Supply (V)`：那是限流那件的一整轨，PWM 这一格是方波的幅值。`0402`、`0603`、`0805`、`1206`、
`2512` 那五颗封装钮与 `°C/W` 里的单位符号，仍旧不过钩子。
再往上的四件（线规、压降、走线、过孔）同理让出一串数与单位：AWG 号、`0.5`/`1`/`2`/`3` 那四挡铜厚、
温升那几颗钮的脸，连同 `mil`、`mm`、`µm`、`oz` 这些单位符号，都不是话；但单位挂在标题里，所以
`Hole (mm)`、`Plating (µm)`、`Rise (°C)` 还是整句过钩子。`Current (A)` 由压降与走线两件共用同一个说法，
`Rise (°C)` 由走线与过孔共用——那是同一条曲线上的同一个自变量，答两次就会答歪。
反过来 `Cross section` 与 `Cross section (mm²)` 是有意分开的：前者是一行读数（mm² 由数值自己带），
后者是一格要人填的输入，标题不写单位就没人知道该填几平方。
最后四件（晶振、运放、降压、电池）仍按这一串判据走：`E6`/`E12`/`E24` 与 `20`/`30`/`40` 那几排钮的脸
是标准号与百分数，不过钩子；挂在标题里的 `(pF)`、`(Ω)`、`(kHz)`、`(mAh)` 整句过。运放那两颗
`Non-inverting`、`Inverting` 倒是话，得译。电池那四个单位词 `h`、`d`、`mo`、`y` 也过钩子——它们不是
贴在格子后面的单位，而是嵌在整句读数里的词，中文要读成「3.49 天」而不是「3.49 d」。`Series`、
`Standard`、`Needed`、`Copy` 与那两句「读不出正数」「读不出阻值」都沿用已有词条，一张词表答一次；
运放的输出行写成 `Output (V)`，同 `Divider output` 一条理由——太泛的 `Output` 不单独立一个键。

协议那一节的五件里，Modbus、MQTT、OPC UA、RTU、ASCII、LRC、CRC、ACK 与 `i=`/`s=`/`g=`/`b=`
那几种标识符是规范术语，与上面那串专名同列，不过钩子。两张表是个例外：功能码的规范名与
异常码的成因住在 `tmaitools` 的表里，摊不进 Options 那几十格，于是另走 `Terms`——键是库内
那一句原话，值是宿主给的说法，缺的档退回原文。三十来句写成一串 `tr("…")` 字面量而不是
遍历表，是因为宿主那张词表扫的就是字面量，`tr(row.Name)` 这种调用它看不见，中文词条永远
补不上去；代价是表与词表会漂，`builtin_test.go` 里那条遍历两张表的用例正是钉这个的。

中文大写金额那一件算出来的「壹佰贰拾叁元」是答案不是文案，所以它也不进钩子：换成英文界面，
要抄进单据的还是那串字，面板上只有「Amount」「Digits」这两行标签跟着语言走。

Unix 时间那一件的「长日期」与「距今多久」不是查词而是排版，所以另有 `LongDate` 与
`Since` 两个字段：Go 的 layout 认得 `Monday`，认不得「星期一」。都不填就用库的英文排版。

要换掉整份说法而不是补翻译，就在自己的 `Group` 里另立同名工具，整条 `Builtin` 不要。

```go
import "github.com/barryzxy/iotgo-mygo/toolkit"
```

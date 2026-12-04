# brand/svg

放置 AI 服务商的彩色 logo（SVG 原样解析，保留自带配色，不做 currentColor 替换）。

文件名即服务商 id，需与 `Known` 里的 ID 对齐，例如：

- `openai.svg`
- `anthropic.svg`
- `google.svg`
- `mistral.svg`
- `deepseek.svg`

本目录默认不含任何 logo：`Has`/`Get` 对缺失项分别返回 `false`/`nil`，
调用方（`button.ProviderButton`、`agent.ModelPicker`、`account.Providers`）
会自动回退到字母块或 Lucide 图标。宿主投放真实 logo 后即生效，无需改代码。

> 之所以留空：logo 属第三方商标，不宜在本仓凭记忆绘制，避免画错品牌标识。

# brand/svg

AI 服务商 logo，单色 SVG（simple-icons 风格，`viewBox="0 0 24 24"`）。文件名即服务商
id（小写），需与 `Known` 里的 ID 对齐：

- `openai.svg`
- `anthropic.svg`
- `google.svg`（取自 simple-icons `googlegemini`）
- `mistral.svg`（取自 simple-icons `mistralai`）
- `deepseek.svg`

来源与许可：图标几何取自 simple-icons（MIT），各标志的商标权仍归对应公司所有，仅作
选择器内的品牌标识展示。补投放新 logo 后 `Has`/`Get` 立即生效，无需改代码；缺失项
调用方（`button.ProviderButton`、`agent.ModelPicker`、`account.Providers`）自动回退到
字母块或 Lucide 图标。

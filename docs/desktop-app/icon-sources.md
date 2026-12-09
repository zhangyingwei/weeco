# 图标来源

Weeco 自身使用一只四腿章鱼吉祥物：轮廓来自 Boxicons `octopus-filled`（MIT，Aniket Suvarna），改成了黑白圆角 App 图标和小尺寸标识。源文件在 `desktop/resources/brand/`（`weeco-icon.svg`、`weeco-mark.svg`、`LICENSE-Boxicons.txt`），`desktop/resources/icon.png` 由最终 SVG 渲染。

成员配置中的 Agent/模型徽标只用于标识对应的产品，不代表对方为 weeco 背书。

| Agent | 图形来源 | 许可 |
|---|---|---|
| Claude | [LobeHub Icons](https://github.com/lobehub/lobe-icons) `claude-color.svg` | MIT |
| Codex | [LobeHub Icons](https://github.com/lobehub/lobe-icons) `codex-color.svg` | MIT |
| Pi | [pi.dev/logo.svg](https://pi.dev/logo.svg) | Pi 项目公开标识 |
| OMP | [can1357/oh-my-pi `assets/icon.svg`](https://github.com/can1357/oh-my-pi/blob/main/assets/icon.svg) | MIT |

模型徽标按模型值里的厂商识别，使用同一套 LobeHub Icons（MIT）：

| 厂商 | 来源 |
|---|---|
| DeepSeek | `deepseek-color.svg` |
| Gemini | `gemini-color.svg` |
| MiniMax | `minimax-color.svg` |
| 智谱 GLM | `chatglm-color.svg` |
| OpenAI | `openai.svg` |
| routing group（模型分流） | weeco 自绘的分流图形 |

实现位于 `desktop/ui/member_icons.go`。徽标统一缩放到 16×16 的圆角底板上：行内 20pt，菜单 16pt。厂商图标放在浅色底板上；未知模型使用中性立方体，CLI 默认模型使用星芒，routing group 使用分流图形。

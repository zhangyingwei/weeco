# Weeco 章鱼标识

App icon 使用 **Boxicons `octopus-filled`** 的四腿章鱼轮廓（MIT，Aniket Suvarna），改成 Weeco 的黑白稿：近黑圆角底、浅灰白章鱼，并加了很小的微笑。四条腿比早期八腿稿更干净，眼睛和触手在 16px 下仍能辨认。

- 来源：<https://github.com/atisawd/boxicons>，`octopus-filled`，MIT；许可全文见 `LICENSE-Boxicons.txt`。
- App icon：`weeco-icon.svg`，1024×1024，黑色圆角底、透明外角；`desktop/resources/icon.png` 由它渲染。
- 透明 mark：`weeco-mark.svg`，24×24 viewBox，`currentColor` 章鱼，眼睛为透明镂空，适合浅色或深色背景。App 内当前使用完整 icon。

## 灰度规范

只使用近黑 `#0B0B0B`、浅灰白 `#F5F5F5`、中灰 `#8E8E93` 三个灰度层级，不使用彩色或彩色渐变。

## 小尺寸检查

`weeco-icon.svg` 已用 `rsvg-convert` 渲染 16×16、26×26、52×52、512×512 检查：16px 仍能看到两只眼睛和四条触手的外轮廓；52px 下微笑可辨。识别不依赖高光或微小装饰。

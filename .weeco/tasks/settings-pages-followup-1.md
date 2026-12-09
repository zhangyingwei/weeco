请在当前 turn 的成果上做一处视觉修复：

## 现象

关于页 `settingsPageHeader(brandIcon, ...)` 里的 `brandIcon` 是带黑底圆角方块的完整 App 图标；`settingsPageHeader` 又给它套了一层灰色图标块，截图里显示成一个纯黑方块，章鱼细节丢失。

## 期望

关于页页头用透明章鱼标识，显示在灰色图标块里。负责人已在 `desktop/ui/brand.go` 新增 `brandMark`（透明、currentColor 章鱼轮廓）。请把关于页页头改为 `settingsPageHeader(brandMark, "Weeco", ...)`，并确认 28pt 下章鱼仍可辨认；如果 28pt 太小，报告负责人调整 `settingsPageHeader` 的图标尺寸，不要自己改共享组件。

## 边界

- 只改 `desktop/ui/page_about.go`。
- 不改 `brand.go`、`components.go`、主题、测试或截图。
- 修复后 `gofmt -l desktop/ui` 无输出，`go build ./...` 通过，并重新生成 `/tmp` 截图自查。
- 用 `report --turn 2 --file ...` 报告。

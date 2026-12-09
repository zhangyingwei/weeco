# 未保存更改保护与侧栏标记

## 角色与等级

你是成员 B，负责 `desktop/ui/app.go`、`desktop/main.go`，新增 `desktop/ui/close_guard_test.go`。等级 `mid`。只读共享基线：`.weeco/tasks/members-business-brief.md`。

## UI 范围与原型

不做原型：这是既有窗口的关闭保护与侧栏状态标记，交互明确。验收覆盖浅色/深色/820×560。

## 必须完成

1. **App 提供关闭确认 API**（`desktop/ui/app.go`）：
   - 新增 `ConfirmClose(proceed func()) bool`：草稿无未保存更改时返回 `true`；有未保存更改时打开关闭确认对话框、保存 `proceed`、返回 `false`。
   - 已有对话框打开时再次请求（窗口关闭与 Cmd+Q 可能连续触发）不得叠加，直接返回 `false`。
   - 新增 `closeRequest *ui.Signal[bool]`、`closeProceed func()`、`closeAllowed bool` 状态；在 `New` 初始化。
   - 确认关闭的回调：设置 `closeAllowed = true`，执行并清空 `closeProceed`，然后恢复 `closeAllowed = false`（执行期间保持 true，避免重入时再次拦截）。
2. **确认对话框**（`View` 内）：
   - 标题「放弃未保存的更改？」，正文「关闭后草稿会丢失，~/.weeco/config.json 保持原样。」
   - 按钮：「继续编辑」；「放弃更改并关闭」（Destructive，调用确认关闭回调）。
   - 与现有「放弃更改」对话框并存，不修改现有 `discard` 行为。
3. **窗口接线**（`desktop/main.go`）：
   - `mygo.NewWindow` 返回值保存为 `w`；`w.OnClose(func(e *mygo.CloseEvent){ if !a.ConfirmClose(func(){ w.Close() }) { e.PreventDefault() } })`。
   - `mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent){ if !a.ConfirmClose(func(){ mygo.App.Quit() }) { e.PreventDefault() } })`。
   - 只加这段接线，不改窗口尺寸、标题栏、菜单。
4. **侧栏未保存标记**（`desktop/ui/app.go` 的 `sidebar`）：
   - 成员项在 `isDirty()` 时显示徽标「未保存」，警告色（`warningBG`/`warningFg`），保存或放弃后消失。
   - 徽标加 `.Label("成员配置有未保存的更改")`，便于测试与无障碍。
   - 不改变侧栏宽度、标签字数与导航顺序。
5. **测试**（新增 `desktop/ui/close_guard_test.go`，不要改 `app_test.go`）：
   - `TestConfirmCloseBlocksDirtyDraft`：打开 App → 成员页 → 添加候选 → `ConfirmClose` 返回 false、对话框信号为 true；模拟点击「放弃更改并关闭」→ proceed 被调用一次。
   - `TestConfirmCloseAllowsCleanDraft`：无改动时 `ConfirmClose` 返回 true 且不打开对话框。
   - `TestConfirmCloseAllowsAfterSave`：改动后保存，再 `ConfirmClose` 返回 true。
   - `TestSidebarShowsUnsavedBadge`：添加候选后 `tt.Find("成员配置有未保存的更改")` 成功；保存后失败。用 `waitFor` 等信号落地，不 sleep 固定时长。
   - 若测试需要直接触发对话框按钮，优先用 `tt.Click("放弃更改并关闭")`；不要只断言信号就结束。

## 边界

- 只改 `desktop/ui/app.go`、`desktop/main.go`，新增 `desktop/ui/close_guard_test.go`。
- 不改 `page_members.go`、`theme.go`、`components.go`、其他页面、`app_test.go`、`cmd/screenshots`、仓库截图。
- 不把未保存内容自动写入配置；确认关闭就是丢弃草稿，配置保持原样。
- 不改全局权限、不新增窗口。

## 核验

- `gofmt -l desktop/ui desktop/main.go` 无输出；`go build ./...`、`go vet ./...`、`go test -count=1 ./...` 通过。
- 用 `go run ./cmd/screenshots -out /tmp/...` 查看 `members-dirty`：侧栏「未保存」徽标可见，保存栏仍在；浅色、深色、820×560 不溢出。
- `report --turn 1 --file <run 目录>`：改动文件、API、测试命令与输出、截图查看结论、未验证项（真实窗口关闭只能离屏验证到什么程度要写清）。

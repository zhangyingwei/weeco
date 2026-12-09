# 独立检查：成员配置 1–7 项业务优化

## 角色与目标

你是独立检查者。用户已授权完成上次评估的 1–7 项；请从原始需求与实际交付物出发逐项核对，不要复述实现者结论。只读，不修改仓库或全局技能文件。

## 工作目录

`/Users/zhangyw/.herdr/worktrees/vibe-coding-system/weeco-desktop-app`（分支 `weeco/desktop-app`，workspace w78）。构建/测试/截图在这里执行；临时文件只写 `/tmp`。

## 原始材料

- `.weeco/tasks/members-business-brief.md`：本轮共享基线与已定决策。
- `.weeco/tasks/members-business.md`、`.weeco/tasks/close-guard.md`：成员任务。
- 用户要求：完成上次评估的 1–7 项（等级语义、回退文案、非当前等级问题、候选可用性、未保存保护、画师语义、术语与重复信息）。
- `docs/weeco-team-model.md`、`docs/desktop-app/architecture.md` 第 6/7 节、`desktop/README.md`。
- 全局技能文案：`/Users/zhangyw/.claude/skills/weeco/SKILL.md`（只读核对，已由负责人改为「画师默认 Codex，可配置」）。

## 必须逐项核对

1. **等级语义**：页面是否有随等级变化的定级说明；默认等级是否注明「未指定等级时使用常规」；「默认」徽标是否有 tooltip；是否没有新增可配置默认等级控件。
2. **回退文案**：是否写「候选 1 为主选；启动失败后自动尝试下一个候选」；是否不再出现「失败后自动切换」；是否没有误述为运行期故障转移。
3. **非当前等级问题可见**：有问题的等级分段是否有可见红点/标记（不只是无障碍文本）；700×560 下四个分段是否仍在一行、在窗内；保存被阻止时是否能定位到问题等级。
4. **候选 Agent 可用性**：未安装 Agent 是否在候选组/画师下方显示警告；警告是否不阻止保存；检测报告未就绪/缺失时是否不误报；重检期间是否沿用上次报告的行为是否合理。
5. **未保存保护**：侧栏「成员」是否有「未保存」标记；保存/放弃后是否消失；关闭窗口与 Cmd+Q 是否被拦截并显示确认；「继续编辑」是否保留窗口；「放弃更改并关闭」是否丢弃草稿并关闭；重复请求是否不叠加对话框。负责人已在真实窗口验证，你要独立核对代码/测试并指出反例。
6. **画师语义**：界面是否说明默认 Codex、可换 Agent、单候选无备选；全局技能文案是否已改为一致说法；运行时/测试是否仍允许配置的 artist Agent。
7. **术语与重复信息**：界面是否保持高级/常规/轻量/临时；文档是否补了与 senior/mid/junior/temp（及资深/中级/初级）的映射；等级名是否不再在摘要中重复；是否有新的重复或矛盾。

## 通用检查

- `gofmt -l desktop/ui desktop/cmd desktop/main.go`、`go build ./...`、`go vet ./...`、`go tool mygo vet .`、`go test -count=1 ./...`（建议连跑两次，关注测试稳定性）。
- 阅读新增/修改测试，确认不是放宽断言绕过问题；特别检查问题圆点、可用性警告、关闭保护、700×560 边界。
- 生成截图到 `/tmp`：`cd desktop && go run ./cmd/screenshots -out /tmp/checker-biz`；查看 members 的 light/dark/narrow/senior/problems/problem-row/menu/dirty/artist、agents/overview/about 的 dark/narrow，检查新说明、圆点、未保存徽标、关闭对话框（可用离屏临时程序）。
- 查看仓库真实截图 `desktop/screenshots/real-*.png` 是否为当前成员页结构（说明行、摘要不重复等级名）。
- 反例优先：至少构造一个边界场景（如 700×560 + 四个问题圆点、深色 + 未保存徽标、检测加载中的可用性警告、关闭确认重复触发），给出证据；不能验证的写「未验证」。

## 边界

- 只读；不改仓库文件、不提交、不创建成员/tab/pane。
- 不改 `~/.weeco` 配置，不改全局技能文件。
- 截图/临时程序只写 `/tmp`。
- 用 `report --turn 1 --file ...` 报告：逐项通过/失败、命令与输出、截图证据、问题分级（阻塞/重要/建议）、未验证项。

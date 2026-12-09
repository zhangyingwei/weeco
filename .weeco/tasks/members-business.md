# 成员配置页业务逻辑优化

## 角色与等级

你是成员 A，负责 `desktop/ui/page_members.go` 与 `desktop/ui/app_test.go` 中成员相关测试。等级 `senior`。只读共享基线：`.weeco/tasks/members-business-brief.md`、`docs/weeco-team-model.md`、`docs/desktop-app/architecture.md` 第 6 节。

## UI 范围与原型

不做原型：整体视觉已确认，本轮只补业务信息、状态与文案。验收覆盖浅色/深色/820×560/700×560。

## 必须完成的 6 项

1. **等级语义进入界面**：
   - 在等级分组下方增加一条随当前等级变化的说明（13px 次要文字，可换行），内容取自 `docs/weeco-team-model.md` 第 2 节的定级标准：
     - senior：「高级：需求不全、跨模块、根因不明、方案设计或高风险任务。」
     - mid：「常规：需求明确、改动局限在一个模块或接口。」
     - junior：「轻量：机械、单文件、规则明确。」
     - temp：「临时：一次性信息或动作，没有可复用交付物。」
     - 当前等级为默认等级时，说明追加「未指定等级时使用常规。」
   - 面板标题的「默认」徽标加 `Tooltip("未指定等级时使用此等级")`。
   - 不新增可配置默认等级的控件。
2. **回退文案**：分组说明改为「候选 1 为主选；启动失败后自动尝试下一个候选。」不得再写「失败后自动切换」。
3. **非当前等级的问题可见**：等级分段里，当该等级 `levelProblemCount(name) > 0` 时，在等级文字后加一个 6px 红色圆点；给圆点 `.Label(fmt.Sprintf("%s有%d个问题", levelShort[name], n))` 以便测试与无障碍。分段宽度按需调整，700×560 下四个分段不得溢出。无障碍标签继续包含候选数与问题数。
4. **候选 Agent 可用性**：用现有 `a.report` / `a.agentByID`（`AgentReport.Installed`）在候选组下方显示警告行：
   - 该候选的 Agent 未安装时显示「未检测到 <Agent> CLI；这个候选启动时会失败。」；画师显示「未检测到 <Agent> CLI；画师启动会失败。」
   - 只在检测报告已生成（`GeneratedAt` 非零）且该 Agent 有报告时显示；检测加载中、报告缺失时不显示。
   - 使用警告色与 `iconWarning`，与现有校验/目录提示行同规格；不加入 `problems()`，不阻止保存。
5. **画师语义**：技能成员分组说明改为「画师默认使用 Codex，可换成其他 Agent；单候选，没有备选。」；保留可配置的 Agent/模型/强度控件。
6. **去重与术语**：
   - `levelSummary` 不再重复等级名，只显示「N 个候选」和「M 个问题」；等级名由分段与面板标题表达。
   - 界面术语保持 高级/常规/轻量/临时；不要在界面引入资深/中级/初级。
   - 不删除等级分段、候选计数、问题计数或「默认」徽标。

## 边界

- 只改 `desktop/ui/page_members.go` 和 `desktop/ui/app_test.go` 的成员测试；不改 `theme.go`、`components.go`、`app.go`、`main.go`、其他页面、`cmd/screenshots`、仓库截图。
- 需要新的共享组件或跨文件改动 → 先报告，不自行修改。
- 不为测试放宽断言；新增测试至少覆盖：问题圆点（`tt.Find("常规有…个问题")`）、未安装 Agent 警告（把候选 Agent 切到 mock 中未安装的 OMP）、700×560 下等级行不溢出、说明文案随等级变化。

## 交付

- `report --turn 1 --file <run 目录>` 报告：改动文件、逐项对照、测试命令与输出、查看过的截图、未验证项。
- 截图用 `cd desktop && go run ./cmd/screenshots -out /tmp/...`，只看不提交。

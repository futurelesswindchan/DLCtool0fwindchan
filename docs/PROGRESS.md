# 进度追踪

> 原体验优化方案（当时按 v2.1.0 规划）已移出 DECISIONS，原文见 `d1b5bb6` 的 `docs/DECISIONS.md`。
> 该方案顺延为 v2.2.0 发布，v2.1.0 改为 manifest 写入回归，版本规划见本文件后续章节。
>
> 开始日期：2026-09-04  
> 施工分支：feat/v2.1.0-ux-improvements（已于 `c477b1e` 合入 main。后续体验优化另开分支，建议 `feat/ux-polish`，分支名不带版本号）

---

## 版本规划（2026-11-27 确认）

| 版本 | 内容 | 状态 |
| :-- | :-- | :-- |
| `v2.1.0-rc.1` | 线 A 合入后的第一个 tag，验证发布流水线 | 已发布，A-6 通过（2026-11-28） |
| `v2.1.0` | 线 A + B + C，加上 `main` 上已有但未发布的改动（Bug #1 / #2、依赖安全升级） | 待发布 |
| `v2.1.x` | 只放 2.1.0 的缺陷修复，按需发布 | 预留 |
| `v2.2.0` | 下文的体验优化，量大时拆成 2.2.0、2.3.0 分批发 | 顺延 |

---

## v2.1.0：manifest 写入回归

### 线 A：CI 与发布（`ci/pipeline`）

- [x] A1 `docs(decisions): 发布改由 GitHub Actions 构建`（`fbf4c5a`）
- [x] A2 `chore: 新增 .gitattributes 与 .editorconfig`（`d68cc78`）
- [x] A3 `chore: 按 .gitattributes 归一化换行`：仓库内本来就是 LF，renormalize 无变化，该提交不存在
- [x] A4 `style: gofmt`（`dddf7ae`）
- [x] A5 `build: 修正 wails.json 并将构建资源入库`（`6856fb7`）
- [x] A6 `ci: 新增 CI 工作流与 Dependabot`（`8b47126`）
- [x] A7 `ci: 新增 tag 触发的发布工作流`（`1ba1d7b`）
- [x] A8 `docs: 发布流程改为 GitHub 先行`（`a5ab0b9`）
- [x] `docs: 重整 PROGRESS`（本文件的这次改版）
- [x] 合入 `main`（`097de8c`），发布 `v2.1.0-rc.1`。本地 SHA256 与发布清单一致，构建来源证明通过，关于页与诊断包均显示 `2.1.0-rc.1 (097de8c)`。资源管理器显示产品版本 `2.1.0`；PowerShell 读取 VersionInfo 字符串为空，按已知非阻塞项保留发布流程中的 warning。

### 线 B：manifest 准入与源退役（`feat/manifest-gate`）

- [x] B1 `docs(decisions): 在线源以带 manifest 为准入门槛`
- [x] B2 `feat(config): 退役不带 manifest 的 ManifestHub 源`（`8f39c80`，`go test ./...` 通过）
- [x] B3 `feat(repo): 在线清单包不含 manifest 时判为不可用`（`645d58e` 实现在线准入、Lua 与 MAU 文件过滤及错误分类；`04` §3.4 独立 DLC 分支的 manifest 留存因 `645d58e` 已推送，补为单独提交 `feat(repo): 留存独立 Depot DLC 分支的 manifest`。`go test ./...` 通过）
- [x] B4 `feat(import): 本地导入不含 manifest 时提示`（`80e9454`，`go test ./...` 通过，实机验收 B-5、B-6 通过）
- [x] B5 `docs: 同步源列表与 manifest 准入说明`
- [x] 合入 `main`（`992d644`，2026-11-28）。B-1～B-3、B-5、B-6 实机通过；B-4 未找到无 manifest 样本，跳过，由单测覆盖。A-7 校验拦截通过。

### 线 C：manifest 写入 depotcache（`feat/depotcache`）

- [x] C1 `docs(decisions): depotcache 引用记录存于 StoredPackage`（`c34ec04`）
- [x] C2 `feat(depotcache): 新增 depotcache 写入与释放组件`（`9d4a122`，`go test ./...` 通过）
- [x] C3 `feat(package-store): 留存记录 depotcache 认领文件`（`a7cb756`，`Save` 增加第三个参数，`frontend/wailsjs` 已重新生成）
- [x] C4 `feat(depotcache): 部署与卸载时写入和释放 manifest`（`24f48e0`，`go test ./...` 通过，含共享 Depot 的组合测试）
- [x] C5 `docs: 同步 depotcache 写入后的注释与架构文档`（`f4d0acb`）
- [x] 实机验收 `06` C-1～C-9 通过；线 C 合入 `main`（`56c8059`，2026-11-29）
- [x] README 铁律第一条与三层架构图同步（`07` §1），线 C 合入后、打 `v2.1.0` 前完成
- [x] 首页公告换为 v2.1.0 文案（`SearchPane.vue`），保留主人修改后的四张卡
- [x] 原交接中的已知问题摘出至 `docs/KNOWN-ISSUES.md`，供后续版本跟踪

### 随 v2.1.0 发布：Bug 修复（已在 `main`，`c477b1e` 合入）

- [x] Bug #1: GamePane 切换闪烁修复
  - 文件：`frontend/src/views/panes/GamePane.vue`
  - 工时：1h
  - 说明：增加 `switching` 标记防止切换瞬间状态跳变
  - 完成时间：2026-09-04
  - 额外：只修了一小部分，还没有完全解决闪烁问题，后续可能需要进一步优化

- [x] Bug #2: 实时多源状态追踪
  - 文件：`app_trial_run.go`, `frontend/src/views/panes/GamePane.vue`
  - 工时：3h（实际比预估多，因为需要实现完整的事件推送机制）
  - 说明：后端推送 `source:progress` 事件，前端实时显示各源状态（waiting → trying → success/failed）
  - 完成时间：2026-09-04
  - 实施细节：
    - 后端：在 `TrialSources` 初始化时推送所有源 `waiting` 状态
    - 后端：在 `trialOne` 中推送 `trying` / `success` / `failed` 状态
    - 前端：新增 `sourceStates` 响应式变量追踪实时状态
    - 前端：模板优先显示实时状态（⏳ ⌛ 🔄 ✅ ❌）
    - 样式：`trial--trying` 带呼吸动画，`trial--waiting` 半透明
  - 额外：目前只是能跑，实机效果太丑了，需要进一步设计排版与SVG资产

### 随 v2.1.0 发布：依赖安全升级（已在 `main`）

- [x] `116592b` Go 升级到 1.27.0，修复 15 个标准库漏洞
- [x] `d75b7bf` Wails 升级到 v2.15.0，配合 Go 1.27
- [x] `54895b1` postcss 升级到 8.5.28，修复 CVE-2026-45623

---

## v2.2.0 体验优化（顺延）

### 🎯 第一批：快速胜利（Day 1-2）

- [ ] A1.1: DLC 搜索框
  - 文件：`frontend/src/components/DlcList.vue`
  - 工时：1h
  - 说明：过滤 DLC 名称或 AppID

- [ ] A1.2: DLC 全选/反选
  - 文件：`frontend/src/components/DlcList.vue`
  - 工时：1h
  - 依赖：A1.1
  - 说明：全选/全不选作用于过滤后的列表

- [ ] C1.2: Hover 微浮起
  - 文件：`frontend/src/styles/tokens/interaction.css`
  - 工时：1.5h
  - 说明：GameCard 和 Button 添加 hover 效果

- [ ] C1.4: 加载态点点点动画
  - 文件：`frontend/src/components/ui/LoadingDots.vue`
  - 工时：2h
  - 说明：替代静态加载文本

- [ ] A3.1: 搜索历史
  - 文件：`frontend/src/stores/search.ts` + `frontend/src/views/SearchPane.vue`
  - 工时：1.5h
  - 说明：localStorage 存储最近 5 条搜索

- [ ] D1: 首次扫描提示
  - 文件：`frontend/src/views/panes/LibraryOverviewPane.vue`
  - 工时：0.5h
  - 说明：首次加载时显示友好提示

- [ ] A3.2: AppID 识别提示
  - 文件：`frontend/src/views/SearchPane.vue`
  - 工时：0.5h
  - 说明：纯数字输入显示提示

---

### 🆕 DLC 名称批量查询服务（Day 2）

- [ ] 后端：新增 `BatchGetDLCNames()` 方法
  - 文件：`store_client.go`
  - 工时：2h
  - 说明：并发查询 DLC 名称，8 秒超时

- [ ] 后端：MAU 路径集成
  - 文件：`repo_package.go`, `repo_client.go`
  - 工时：2h
  - 说明：收集需要查名称的 AppID，调用查询并回填

- [ ] 后端：Lua 路径兜底（可选）
  - 文件：`lua_parser.go`
  - 工时：0.5h
  - 说明：Hubcap 注释不全时兜底

- [ ] 测试：MAU 源 + Hubcap 源
  - 工时：1.5h
  - 验收：200 个 DLC 显示完整名称，非 "DLC {appID}"

---

### 🌟 第二批：体验完善（Day 3-5）

- [ ] C1.1: 成功微庆祝动画
  - 文件：`frontend/src/components/ToastHost.vue`
  - 工时：2h

- [ ] A4: 批量异常处理
  - 文件：`frontend/src/views/panes/LibraryOverviewPane.vue`
  - 工时：2h

- [ ] C3: 状态色"进行中蓝"
  - 文件：`frontend/src/styles/tokens/color.css`
  - 工时：1.5h

- [ ] A5.1: 全局快捷键
  - 文件：`frontend/src/composables/useKeyboard.ts`
  - 工时：3h

- [ ] C2.1: 骨架屏占位
  - 文件：`frontend/src/components/ui/UiSkeleton.vue`
  - 工时：3h

- [ ] A6: 侧栏折叠态搜索
  - 文件：`frontend/src/components/layout/Sidebar.vue`
  - 工时：1h

- [ ] C4.3: 空态聚光效果
  - 文件：`frontend/src/components/ui/UiEmptyState.vue`
  - 工时：1h

---

### 🎨 第三批：锦上添花（待排期）

- [ ] C1.3: 数字滚动动画（渐进增强）
- [ ] A5.2: 侧栏箭头导航
- [ ] 其他...

---

### ⚠️ 需后端配合（待联调）

- [ ] A2.2: 各源实时结果展示
  - 需新增 `source:result` 事件
- [ ] A2.3: 真实进度百分比
  - 需 `download:progress` 增加 `current`/`total` 字段

---

### 📊 进度统计（v2.2.0）

- 总计划项：24 项（原 26 项中 Bug #1、#2 已移到 v2.1.0）
- 已完成：0 项
- 进行中：0 项
- 待开始：24 项

---

## 📝 施工日志

### 2026-11-28

- ✅ 线 A（`ci/pipeline`）施工完成：A1–A8 已提交，CI 在该分支上全绿；
  gofmt 拦截已用临时分支验证（CI 在 gofmt 一步变红，探针分支已删除）
- ✅ 本地验收 A-1 至 A-5 通过：从零构建、图标、`wails dev` 热更新、构建后工作区干净、CI
- ⏳ 待办：合入 `main`，打 `v2.1.0-rc.1`，按验收清单 A-6 检查 Release 产物

### 2026-09-05

**上午-下午**

- ✅ Bug #1 深度修复：延迟清空数据 + 过期响应检测
  - 实现方案 A：切换时不立即清空 `pkg`，保持视觉连续性
  - 为所有异步加载函数添加过期响应检测机制
  - 修改涉及：`load()`, `loadDetail()`, `loadStored()`, `lookup()` 及所有调用点
  - 新增调试日志追踪切换流程
  
- ✅ Hero 区域布局优化：固定高度防跳动
  - 问题：不同游戏简介长度不同，导致 hero 区域高度跳变，封面图被拉伸
  - 方案：
    - 固定 `.hero__info` 高度与封面对齐（~108px）
    - 标题和 meta 限制一行，超出省略号
    - 描述区固定 3 行高度（`min-height`），即使内容不足也占位
    - 移除 `v-if`，让 `hero__desc` 始终渲染
  - 修改文件：`frontend/src/views/panes/GamePane.vue`

**待实施**

- 方案 B：路由守卫预加载（需测试方案 A 效果后再决定）
- ✅ 清理调试日志（2026-11-28 核实）：`GamePane.vue` 里已经没有 `console.log`。
  `app_trial_run.go` 第 127、133、236、249、280 行仍有 `[source:progress]` 开头的调试性质 Info 日志，
  对排查试下载有用，暂不删除。

### 2026-09-04

**上午**

- ✅ 创建 PROGRESS.md
- ✅ Bug #1: GamePane 切换闪烁修复（初步）
  - 增加 `switching` 标记，在 `watch(appID)` 中设置，防止切换瞬间 `viewState` 跳到错误状态
- ✅ Bug #2: 实时多源状态追踪
  - 后端：`app_trial_run.go` 添加 `runtime.EventsEmit` 推送逻辑
  - 前端：`GamePane.vue` 监听 `source:progress` 事件并实时更新 UI
  - 添加 `trial--waiting` 和 `trial--trying` 样式，trying 带呼吸动画

**待测试**

- 需要主人实机测试 Bug #1 和 Bug #2 的效果，确认无误后提交 commit

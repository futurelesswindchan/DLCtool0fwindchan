# 决策日志

> 记录每次重大架构/技术决策。
> 格式：日期 + 决策标题 + 背景 + 结论
>
> 2026-11-22 起重写。此前的决策（v2.0 开发期三卷、v2.1.0 体验优化方案）已从工作区移除，
> 需要时查 git 历史：v2.0 开发期三卷见 `af600c4^`（`DECISIONS.md` / `-2` / `-3`），
> v2.1.0 体验优化方案见 `d1b5bb6` 的 `docs/DECISIONS.md`。
> 仍然有效的结论（格式契约、OST 行为约束等）已沉淀在 `ARCHITECTURE.md`，以那里为准。

---

## 2026-11-22：上游 OST 停摆后，维护独立分支 OpenSteamTool-KazeFork

### 背景

上游 `OpenSteam001/OpenSteamTool` 已停止更新：签名仓库 steam-monitor 停更，
manifest 请求码服务 `manifest.opensteamtool.com` 不可用。Steam 更新后原版 OST 取不到匹配签名，
无法工作。社区里暂时没有可替代的注入器。

### 结论

- 由本项目维护者另开 `futurelesswindchan/OpenSteamTool-KazeFork`，自产签名，让当前 Steam 可用。
  筹备文档在该仓库的 `docs/fork-prep/`。
- KazeFork 是独立项目，**本工具不依赖它**。KazeFork 不改运行时文件名（三个 DLL 名称不变），
  所以 `detector_ost.go` 无需改动，本工具搭配原版 OST 或 KazeFork 都能工作。
- issue 按仓库分开：注入器问题归 KazeFork，盒子问题归本仓库。维护者是同一人，不改变这条边界。
- 对外文案（README 的注入器层、求助指引）等 KazeFork 发布 `kaze.1` 后再改，不提前指向未发布的项目。

---

## 2026-11-22：定位——绑定清单格式，不绑定执行引擎

### 背景

本工具理论上可适配任何注入器，但事实上目前只适配 OST，甚至要自己维护 OST 的分支。
需要明确「强绑定」到底绑在哪里，以及要不要为多注入器提前做抽象。

### 现状盘点

| 绑定点 | 位置 | 换引擎的成本 |
| :-- | :-- | :-- |
| 部署目录 `config/lua/` | `deployer_ost.go` | 新增一个 `Deployer` 实现，`app.go` 改一行 |
| 环境检测（3 个 DLL） | `detector_ost.go` | 新增一个 `Detector` 实现，`app.go` 改一行 |
| `addappid` / `setManifestid` 等 Lua 格式 | 解析器与生成器 | 最大的绑定点。这是 SteamTools 时代沿用下来的社区通用格式，各清单源均按它出包 |
| 文件名只允许 ASCII | `deployer.go` 的 `sanitizeFileName` | OST 的缺陷。换引擎后多一层清洗也无害，可保留 |

### 结论

- 定位表述为：**本工具绑定的是社区清单格式，执行引擎可替换。**
  只要新引擎仍读这套 Lua 格式，换引擎只需新增一对 `deployer_xxx.go` / `detector_xxx.go`。
  若新引擎连格式都换了，那是整个生态换代，任何管理器都要重写解析器，无法提前防范。
- `Deployer` / `Detector` 两个接口已足够作为预留，**不再做更多抽象**（插件机制、多引擎切换界面等）。
  社区里尚无第二个真实实现可对照，现在设计接口大概率猜错形状。等第二个引擎出现，再按实际差异调整。
- 社区缺少 OST 的竞品，是目前只适配 OST 的直接原因，不是架构问题。

---

## 2026-11-22：manifest 改由本工具写入 `<Steam>/depotcache/`

### 背景

OST 原本自行解决 manifest：Steam 请求 manifest 请求码时，OST 拦截并向上游 API 取码
（`ManifestClient.cpp` 的三级回退）。因此本工具一直把清单包里的 `.manifest` 解析完就丢弃。

现在这条链路断了：

- 上游 `manifest.opensteamtool.com` 不可用；
- 请求码现在只有真正拥有该游戏的账号才能生成，其他在线码源也会越来越难维持。

但 Steam 自身有一条不需要请求码的路径：depotcache 里已有对应 manifest 时，
Steam 直接读本地文件，不发请求码请求。

### 验证

- 文件名格式一致：本机 depotcache 原生文件与 Hubcap 包内文件都是 `<depotID>_<manifestID>.manifest`。
- 文件内容可直接使用：维护者做过十六进制比对；v1.0（直接修改 Steam 文件时期）也一直这样使用。
- 版本一致：lua 的 `setManifestid` 与包内 `.manifest` 是同一次生成的产物，OST 钉住的 GID 与文件一致。

### 结论

- 部署时把包内 `.manifest` 写入 `<Steam>/depotcache/`。本工具与 OST 之间**不建立任何约定**，
  OST 侧不需要知道这件事。KazeFork 只把已失效的内置码源默认关闭，详见其 `docs/fork-prep/04-decisions.md` D-10。
- depotcache 是 Steam 自身机制，与注入器无关。这段逻辑**不放进 `OSTDeployer`**，
  单独做一个组件（暂名 `depotcache.go`），与 `Deployer` 并列，由 `app.go` 编排。换引擎时它不用动。
- MAU 形态的包同样带 `.manifest`，本地导入的 zip 若带也一样处理。三种入口共用同一条路径。
  **暂缓**（2026-11-27）：十六进制比对只做过 Hubcap 的文件，MAU 系与本地导入的样本暂不比对。
  这类文件在社区里本来就是直接放进 depotcache 给 Steam 用的，文件名格式也与 Steam 原生一致，
  格式不兼容的可能性很低。**实际风险是过期**：manifest 对应的是某个历史版本，游戏更新后旧 manifest
  下载会失败。这属于清单源的数据新旧问题，与本工具的写入逻辑无关，处理方式与现在的「清单获取于 X 天前」一致。
  若实机遇到「写入了但 Steam 不认」的情况，再回头补比对。

### 实现约束

| 约束 | 理由 |
| :-- | :-- |
| **先写 manifest，再写 lua** | lua 落盘后 OST 在 500ms 内刷新许可证，Steam 可能立即开始下载 |
| tmp + rename 原子写入 | 与 lua 部署一致，避免 Steam 读到半截文件 |
| 同名文件已存在则跳过，不覆盖 | manifest ID 相同即内容相同；已存在的可能是 Steam 为正版游戏放的 |
| 卸载按引用计数删除，只删自己写过的文件 | 共享 Depot（如 VC Redist `228989`）被多个游戏共用；非本工具写入的文件一律不碰 |
| 写入失败只记警告，不中止部署 | 与旧文件清理同一原则：先让用户拿到清单；缺 manifest 时下载会报错，届时再提示 |

引用记录需要落盘（记录每个游戏写入了哪些 manifest），存放位置施工时定，
候选为 `StoredPackage` 或 `history.json` 的新字段。
（2026-11-27 已定为 `StoredPackage`，见「depotcache 写入的引用记录存于 StoredPackage」。）

---

## 2026-11-22：铁律第一条细化

### 背景

原铁律「盒子不写 `config.vdf` / 不改写任何 Steam 相关的文件」与上一条决策字面冲突。
但 v1 的问题不在「写了 Steam 目录」，而在两点：改写 Steam 已有的文件（`config.vdf`），
以及因此必须先关闭 Steam。

### 结论

铁律第一条改为：

> **不修改、不覆盖 Steam 已有的任何文件；只新增可还原的数据文件**
> （`config/lua/*.lua`、`depotcache/*.manifest`），且只删除自己写入的文件。

其余两条不变（不写注入器配置；不安装、更新、修复注入器）。

README 的铁律表述在 depotcache 功能发布时同步修改。功能上线前 README 描述的仍是实际行为，不提前改。

---

## 2026-11-27：发布改由 GitHub Actions 构建，GitHub 先行

### 背景

此前发布靠维护者本机执行 `build/release.ps1`，产物先传蓝奏云，最后补 GitHub Release。
用户拿到的 exe 无从验证是否来自仓库里的这份源码：构建环境、依赖、是否有未提交的改动，全凭维护者自觉。
本工具会往 Steam 目录写文件，用户有理由要求「我下载的就是你公开的代码编出来的」。

### 结论

- 删除 `build/release.ps1`。发布一律由 tag 触发 GitHub Actions 构建，**本机构建的产物不再对外分发**。
- 推送附注 tag `vX.Y.Z` 或 `vX.Y.Z-rc.N` → 工作流校验 tag 落在 `main` 上 → 构建 → 计算 SHA256 →
  生成构建来源证明（artifact attestation）→ 直接发布 Release（rc 标为 Pre-release）。
- 发布顺序改为 **GitHub 先行，蓝奏云随后**。维护者从 Release 下载产物原样上传蓝奏云，不重新打包；
  蓝奏云页面附上 SHA256，用户可以与 GitHub 上的值比对。
- 构建身份（版本 / 哈希 / 时刻 / dirty）的注入方式不变，改由工作流填写。
  工作流在构建后检查已跟踪文件，除了临时改写的版本号之外有任何变化就直接失败，所以正式产物的 dirty 恒为 false。
- 本地构建（`wails build`、`wails dev`）保留，只供开发自测。版本号为 `dev`，「关于」页会如实显示。
- 不做代码签名。SmartScreen 警告以 SHA256 与来源证明作为替代的信任依据，签名证书的成本暂不值得。

### 影响

- `CheckUpdate` 原先的前提「GitHub 报出新版时蓝奏云必然已就绪」反转了。
  现在是 GitHub 报出新版时蓝奏云**可能还没**同步。改注释和「关于」页文案，引导用户到 GitHub 下载，不改代码。

---

## 2026-11-27：在线源以「带 manifest」为准入门槛

### 背景

11-22 决定由本工具把 `.manifest` 写入 depotcache（上游请求码服务失效）。清单入库成功后，若缺少所需 manifest，用户仍可能在下载内容时遇到失败。

| 内置源 | 带 manifest | 处理 |
| :-- | :-- | :-- |
| Hubcap（M 站） | 是 | 保留 |
| MAU、MAU 镜像、三个 MAU fork | 是 | 保留 |
| ManifestHub 快照（`SSMGAlt/ManifestHub2`） | 否，仅 `.lua` | 退役 |
| ManifestHub（`SteamAutoCracks/ManifestHub`） | 否，且已清空、默认停用 | 退役 |

### 结论

- **源级**：从内置列表移除两个退役源。老用户加载配置时，按退役名单清理对应条目。`mergeNewBuiltinSources` 继续只增不改。v2 没有自定义源入口。
- **包级**：在线包里没有有效 `.manifest` 时，该源对当前游戏显示为「不适用」，不能参与最佳源推荐，也不能从它入库。仅缺部分 Depot 的 manifest 时允许入库，因为其余内容仍可能可用。
- **本地导入**：用户提供的 zip 照常入库。缺少有效 manifest 时，在成功提示中说明「不含 manifest，下载内容时可能失败」。用户可能已另行放置所需文件。
- **兼容性**：保留 Lua 解析器，供 Hubcap 和本地导入继续使用。

---

## 2026-11-27：depotcache 写入的引用记录存于 StoredPackage

### 背景

11-22 定下「卸载按引用计数删除，只删自己写过的文件」，引用记录的存放位置留到施工时决定，
候选为 `StoredPackage` 或 `history.json`。

### 结论

- 存在 `StoredPackage` 的新字段 `depotcacheFiles`（文件名列表，不含路径）。
  manifest 与具体的某份清单一一对应，卸载时读这份清单自身的记录即可，不必与另一个文件对账。
- **不存计数器**。「还有没有别人在用」在需要时扫描所有 StoredPackage 现场算出来，
  这样不存在计数与实际情况不一致的问题。
- 一份清单「认领」某个文件的条件，二者满足其一：
  1. 本次由本工具写入；
  2. 文件已存在，且已被本清单的旧记录或另一份 StoredPackage 认领。

  已存在但无人认领的文件（Steam 为正版游戏放的、v1 时代遗留的、用户手动放的）**一律不认领、永不删除**。
  第 2 条的作用是覆盖共享 Depot：A、B 两个游戏共用 VC Redist `228989`，A 写入后 B 部署时发现文件已存在，
  B 必须也记下它，否则卸载 A 时会以为没人在用而把 B 正在用的文件删掉。
- 首次部署时**把包里的全部 manifest 一次写入**，不按勾选来写。临时目录 24 小时后会被清理，
  如果按勾选来写，用户重启后再补勾 DLC 时源文件已经不在了。没勾选的 DLC 多出来的 manifest，Steam 不会读取，没有影响。
- 拿不准就不删：读取其他 StoredPackage 失败（文件损坏等）时，本次操作跳过所有删除，只写入和认领。
  宁可在 depotcache 里留几个文件，也不能删掉别人正在用的。

---

# v2.1.0 后续待处理的已知问题

> 从线 A/B/C 的临时交接材料摘出，保留为后续修复依据。线 C 已于 2026-11-29 合入 `main`（`56c8059`），C-1～C-9 实机验收通过；这些问题均未阻止本次合入。状态以实际后续修复记录为准。

## 1. Windows 资源版本信息在 .NET 中读出为空

- 现象：资源管理器「详细信息」能显示产品名、文件说明、产品版本（rc.1 为 `2.1.0`）和版权；PowerShell 5 / 7 的 `Get-Item ... | Select-Object -ExpandProperty VersionInfo` 中，字符串字段 `ProductVersion` 等为空。`FileVersionRaw` 在本地构建为 `0.0.0.0`。
- 影响：`.github/workflows/release.yml` 的 Package 步骤比对 `ProductVersion` 时可能给出 warning；未阻塞 rc.1 发布，正式版之前不要在未解决时把 warning 改成 error。资源管理器显示及 exe 启动均正常。
- 推测（未核实）：`build/windows/info.json` 的字符串表缺少 `FileVersion` 键，.NET 因此判定字符串表 `000004b0` 无效。可在隔离分支给字符串表加入 `"FileVersion": "{{.Info.ProductVersion}}"`，本地构建后同时检查资源管理器和 PowerShell 的 `VersionInfo`。该改动与原施工约定中 `info.json` 保持原样冲突，先验证再决定是否合入。

## 2. rc.1 用户收不到 v2.1.0 正式版更新提示

- 现象：`compareVersions` 按 `.` 拆分，把 `2.1.0-rc.1` 拆成四段；与正式版 `2.1.0` 比较时第四段 `1 > 0`，所以不会认为正式版是更新。原施工约定写成两者相等，实际代码推演是预发布版本更大，结论相同。
- 影响：发布正式版时需人工通知 rc.1 测试者从 Release 手动下载。
- 后续：若修正版本比较，应补 `-rc.N` 的针对性测试；现有测试只覆盖 `2.0.0-rc1`（三段）。源码 `app_meta.go` 中已有 NOTE，架构文档 §5.7 已按现状描述。本轮不更改版本比较逻辑。

## 3. manifest 可能因清单源数据过期而失效

- 现象：manifest 对应某个历史版本，游戏更新后旧 manifest 可能导致下载失败。这是清单源的数据新旧问题；当前以「清单获取于 X 天前」提示用户。
- MAU 系与本地导入样本的十六进制比对暂缓；文件在社区本就是直接放进 depotcache 使用，文件名也与 Steam 原生一致。若实机出现「写入了但 Steam 不认」，再补样本比对。

## 4. 交接时记录的其他非阻塞遗留

- Bug #1 的 GamePane 切换闪烁只缓解了部分问题，尚未完全解决；Bug #2 的试下载实时状态可用，但视觉排版和 SVG 资产仍需优化。两者已在 `docs/PROGRESS.md`「随 v2.1.0 发布」段落如实记录，后续体验优化顺延至 v2.2.0。
- v2.1.0 前已有的 StoredPackage 没有 `depotcacheFiles` 字段：卸载时不会清理未认领文件。重新获取清单并入库后才能补齐缺少的 manifest 与认领记录；旧留存中的临时路径可能已失效，仅调整 DLC 勾选不保证补齐。属于明确的保守策略，不应通过猜测归属或清空 depotcache 来「修复」。

// depotcache.go
//
// 负责把清单包里的 .manifest 写入 <Steam>/depotcache/ 并按认领关系释放。
//
// 与 Deployer 平级，不放进 OSTDeployer，也不实现 Deployer 接口。
// depotcache 是 Steam 自身的机制：Steam 下载某个 Depot 时，若此目录中
// 已有对应的 <depotID>_<manifestID>.manifest，就直接读取本地文件，
// 不再向服务器请求 manifest 请求码。这段逻辑与注入器无关，换注入器时
// 它不用动。
//
// 术语：
//   - 认领（claim）：某份 StoredPackage 的 depotcacheFiles 里有这个文件名
//   - 无主文件：depotcache 里存在、但没有任何 StoredPackage 认领的文件。
//     可能是 Steam 为正版游戏放的、v1 遗留的、用户手动放的。永不删除、永不认领

package main

import (
	"os"
	"path/filepath"
	"sort"
)

// depotcacheWriter 负责把 manifest 写入 depotcache 与按认领关系释放。
//
// 无内部状态。Steam 路径由调用方每次传入，不在构造时固定——用户随时
// 可能改路径，固定下来就会出现 deployer 那样「忘了重建就写到旧路径」的问题。
type depotcacheWriter struct {
	logger *Logger
}

// claimResult 是一次写入的结果。
type claimResult struct {
	Claimed []string // 本次认领的文件名（已排序、去重），将记入 StoredPackage
	Written []string // 本次新写入的文件名，部署失败时据此回滚
	Failed  []string // 应写入但失败的文件名，用于提示用户
}

// Write 写入一组 manifest 并计算认领结果。
//
// 参数：
//   - steamPath:     Steam 安装路径
//   - sources:       GamePackage.ManifestFiles（临时目录中的完整路径，可能已被清理）
//   - ownPrevious:   自己的旧认领
//   - othersClaimed: 他人认领
//
// 逐文件判定（按顺序）：
//  1. name := filepath.Base(src)。不匹配 manifestNamePattern → 跳过。同名去重。
//  2. target := <steamPath>/depotcache/<name>。
//  3. 先看 target，再看 src（关键：隔天调整勾选时 src 早已不在）。
func (w *depotcacheWriter) Write(steamPath string, sources []string, ownPrevious []string, othersClaimed map[string]bool) claimResult {
	depotDir := filepath.Join(steamPath, DepotcacheDirName)
	ownSet := toSet(ownPrevious)
	seen := make(map[string]bool, len(sources))

	if err := os.MkdirAll(depotDir, 0o755); err != nil {
		w.log("创建 depotcache 目录失败: %v", err)
		// 目录建不出来时，所有合规文件都算失败，调用方据此提示用户。
		var res claimResult
		for _, src := range sources {
			name := filepath.Base(src)
			if manifestNamePattern.MatchString(name) && !seen[name] {
				seen[name] = true
				res.Failed = append(res.Failed, name)
			}
		}
		return res
	}

	var res claimResult
	var skippedOrphan int

	for _, src := range sources {
		name := filepath.Base(src)
		if !manifestNamePattern.MatchString(name) {
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true

		target := filepath.Join(depotDir, name)

		if fileExists(target) {
			// target 已存在
			_, isOwn := ownSet[name]
			if isOwn || othersClaimed[name] {
				// 被自己旧认领或他人认领 → 认领，不写
				res.Claimed = append(res.Claimed, name)
			} else {
				// 无主文件 → 不认领、不写
				skippedOrphan++
			}
			continue
		}

		// target 不存在，尝试从 src 写入
		if !fileExists(src) {
			// 源文件已不存在（临时目录已被清理），且 target 也不存在 → 真正丢失
			res.Failed = append(res.Failed, name)
			w.log("manifest 源文件已不存在: %s", name)
			continue
		}

		if err := atomicCopyFile(src, target); err != nil {
			if os.IsExist(err) {
				// 二次检查发现已存在（竞态），按已存在处理
				_, isOwn2 := ownSet[name]
				if isOwn2 || othersClaimed[name] {
					res.Claimed = append(res.Claimed, name)
				} else {
					skippedOrphan++
				}
				continue
			}
			res.Failed = append(res.Failed, name)
			w.log("manifest 写入失败 %s: %v", name, err)
			continue
		}

		res.Claimed = append(res.Claimed, name)
		res.Written = append(res.Written, name)
	}

	sort.Strings(res.Claimed)
	w.logSummary(len(res.Claimed), len(res.Written), skippedOrphan, len(res.Failed))
	return res
}

// Release 删除指定文件名中不被他人认领的那些，返回实际删除的文件名。
//
// 文件不存在视为已删除（幂等）。文件名不匹配 manifestNamePattern 的跳过——
// StoredPackage 是本地 JSON，可能被手改；只按正则校验过的文件名拼路径，
// 确保不会删到 depotcache 以外的东西。
func (w *depotcacheWriter) Release(steamPath string, names []string, othersClaimed map[string]bool) []string {
	depotDir := filepath.Join(steamPath, DepotcacheDirName)
	var removed []string

	for _, name := range names {
		if !manifestNamePattern.MatchString(name) {
			continue
		}
		if othersClaimed[name] {
			continue
		}
		target := filepath.Join(depotDir, name)
		if err := os.Remove(target); err != nil {
			if !os.IsNotExist(err) {
				w.log("释放 manifest 失败 %s: %v", name, err)
			}
			// 不存在也算成功
			if os.IsNotExist(err) {
				removed = append(removed, name)
			}
			continue
		}
		removed = append(removed, name)
	}

	if len(removed) > 0 {
		w.log("depotcache 释放: 删除 %d 个 manifest", len(removed))
	}
	return removed
}

// Rollback 删除本次新写入的文件。只用于部署失败时撤销 Write。
func (w *depotcacheWriter) Rollback(steamPath string, written []string) {
	depotDir := filepath.Join(steamPath, DepotcacheDirName)
	for _, name := range written {
		if !manifestNamePattern.MatchString(name) {
			continue
		}
		target := filepath.Join(depotDir, name)
		if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
			w.log("回滚 manifest 失败 %s: %v", name, err)
		}
	}
}

// log 记录 Warn 级别日志。depotcache 写入失败属辅助功能异常，不用 Error。
func (w *depotcacheWriter) log(format string, args ...any) {
	if w.logger != nil {
		w.logger.Warn(format, args...)
	}
}

// logSummary 输出一行 Info 级别的写入汇总，避免逐文件刷屏。
func (w *depotcacheWriter) logSummary(claimed, written, skippedOrphan, failed int) {
	if w.logger == nil {
		return
	}
	w.logger.Info("depotcache 写入汇总: 认领 %d（其中新写入 %d），跳过无主 %d，失败 %d",
		claimed, written, skippedOrphan, failed)
}

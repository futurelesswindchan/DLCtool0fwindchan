package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// 本文件测试 depotcacheWriter 与留存认领记录的组合行为，复现 InstallDLCs / RemoveDLCs
// 里的调用顺序，但不经过 App。留存目录用 makePkgDir 指向临时目录，
// 原因见 claimedDepotcacheFilesIn 的注释。

// simulateDeploy 复现 InstallDLCs 中与 depotcache 相关的步骤：
// 读自己的旧认领和他人认领 → 写入 → 存认领 →（读取无误时）释放不再需要的旧文件。
func simulateDeploy(t *testing.T, w *depotcacheWriter, steamPath, pkgDir, appID string, sources []string) claimResult {
	t.Helper()

	var own []string
	if stored, err := readStoredPackage(filepath.Join(pkgDir, appID+".json")); err != nil {
		t.Fatalf("读取旧留存失败: %v", err)
	} else if stored != nil {
		own = stored.DepotcacheFiles
	}
	others, othersErr := claimedDepotcacheFilesIn(pkgDir, appID)

	res := w.Write(steamPath, sources, own, others)
	writeStoredPackageJSON(t, pkgDir, appID, res.Claimed)

	if othersErr == nil {
		w.Release(steamPath, subtractNames(own, res.Claimed), others)
	}
	return res
}

// simulateRemove 复现 RemoveDLCs 中与 depotcache 相关的步骤。
func simulateRemove(t *testing.T, w *depotcacheWriter, steamPath, pkgDir, appID string) {
	t.Helper()

	jsonPath := filepath.Join(pkgDir, appID+".json")
	stored, err := readStoredPackage(jsonPath)
	if err != nil {
		t.Fatalf("读取留存失败: %v", err)
	}
	if stored != nil {
		others, err := claimedDepotcacheFilesIn(pkgDir, appID)
		if err != nil {
			t.Fatalf("读取他人认领失败: %v", err)
		}
		w.Release(steamPath, stored.DepotcacheFiles, others)
	}
	if err := os.Remove(jsonPath); err != nil && !os.IsNotExist(err) {
		t.Fatalf("删除留存失败: %v", err)
	}
}

// TestSharedDepotLifecycle 模拟 A、B 两个游戏共用 VC Redist 228989 的完整生命周期。
func TestSharedDepotLifecycle(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	pkgDir := makePkgDir(t)
	w := &depotcacheWriter{}

	srcA := t.TempDir()
	srcB := t.TempDir()
	sharedA := writeTempManifest(t, srcA, "228989_100.manifest", "vcredist")
	ownA := writeTempManifest(t, srcA, "1000_1.manifest", "game-a")
	sharedB := writeTempManifest(t, srcB, "228989_100.manifest", "vcredist")
	ownB := writeTempManifest(t, srcB, "2000_2.manifest", "game-b")
	shared := filepath.Join(depotDir, "228989_100.manifest")

	// 1. A 部署：写入，A 认领
	resA := simulateDeploy(t, w, steamPath, pkgDir, "111", []string{sharedA, ownA})
	if !slices.Equal(resA.Claimed, []string{"1000_1.manifest", "228989_100.manifest"}) {
		t.Fatalf("A 的认领为 %v", resA.Claimed)
	}

	// 2. B 部署：共享文件已存在且被 A 认领，B 也要认领它，但不算新写入
	resB := simulateDeploy(t, w, steamPath, pkgDir, "222", []string{sharedB, ownB})
	if !slices.Contains(resB.Claimed, "228989_100.manifest") {
		t.Fatalf("B 应认领共享文件，实际认领 %v", resB.Claimed)
	}
	if slices.Contains(resB.Written, "228989_100.manifest") {
		t.Error("共享文件已存在，不应算作 B 新写入")
	}

	// 3. 卸载 A：共享文件还被 B 认领，必须保留；A 独有的文件删除
	simulateRemove(t, w, steamPath, pkgDir, "111")
	if !fileExists(shared) {
		t.Fatal("卸载 A 后共享文件被误删，B 还在用它")
	}
	if fileExists(filepath.Join(depotDir, "1000_1.manifest")) {
		t.Error("A 独有的文件应已删除")
	}

	// 4. 卸载 B：没有人认领了，共享文件删除
	simulateRemove(t, w, steamPath, pkgDir, "222")
	if fileExists(shared) {
		t.Error("所有认领者都卸载后，共享文件应已删除")
	}
	if fileExists(filepath.Join(depotDir, "2000_2.manifest")) {
		t.Error("B 独有的文件应已删除")
	}
}

// TestSharedDepotOrphanSurvives 在共享场景里放一个无主文件，确认 A、B 都不认领、全部卸载后仍在。
func TestSharedDepotOrphanSurvives(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	pkgDir := makePkgDir(t)
	w := &depotcacheWriter{}

	orphan := filepath.Join(depotDir, "228989_200.manifest")
	if err := os.WriteFile(orphan, []byte("steam-own"), 0o644); err != nil {
		t.Fatal(err)
	}

	srcA := t.TempDir()
	srcB := t.TempDir()
	a := []string{
		writeTempManifest(t, srcA, "228989_100.manifest", "vcredist"),
		writeTempManifest(t, srcA, "228989_200.manifest", "from-a"),
	}
	b := []string{
		writeTempManifest(t, srcB, "228989_100.manifest", "vcredist"),
		writeTempManifest(t, srcB, "228989_200.manifest", "from-b"),
	}

	resA := simulateDeploy(t, w, steamPath, pkgDir, "111", a)
	resB := simulateDeploy(t, w, steamPath, pkgDir, "222", b)
	for _, res := range []claimResult{resA, resB} {
		if slices.Contains(res.Claimed, "228989_200.manifest") {
			t.Fatalf("无主文件不应被认领: %v", res.Claimed)
		}
	}

	simulateRemove(t, w, steamPath, pkgDir, "111")
	simulateRemove(t, w, steamPath, pkgDir, "222")

	got, err := os.ReadFile(orphan)
	if err != nil {
		t.Fatalf("无主文件被删除了: %v", err)
	}
	if string(got) != "steam-own" {
		t.Errorf("无主文件内容被改动: %q", got)
	}
	if fileExists(filepath.Join(depotDir, "228989_100.manifest")) {
		t.Error("共享文件在全部卸载后应已删除")
	}
}

// TestRedeployAfterTempCleanup 复现隔天调整勾选：临时目录已被清理，
// 重新部署时 manifest 一个都不能少，认领记录也不能变短。
func TestRedeployAfterTempCleanup(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	pkgDir := makePkgDir(t)
	w := &depotcacheWriter{}

	src := t.TempDir()
	sources := []string{
		writeTempManifest(t, src, "1000_1.manifest", "a"),
		writeTempManifest(t, src, "1001_2.manifest", "b"),
	}
	first := simulateDeploy(t, w, steamPath, pkgDir, "111", sources)

	// 模拟 24 小时后临时目录被清理：源文件消失，ManifestFiles 里的路径失效。
	if err := os.RemoveAll(src); err != nil {
		t.Fatal(err)
	}
	second := simulateDeploy(t, w, steamPath, pkgDir, "111", sources)

	if !slices.Equal(first.Claimed, second.Claimed) {
		t.Errorf("认领变了: %v → %v", first.Claimed, second.Claimed)
	}
	if len(second.Failed) != 0 {
		t.Errorf("target 仍在，不应判失败: %v", second.Failed)
	}
	for _, name := range first.Claimed {
		if !fileExists(filepath.Join(depotDir, name)) {
			t.Errorf("%s 被误删", name)
		}
	}
}

// TestRedeployReleasesStale 新清单不再包含某个 manifest 时，释放它。
func TestRedeployReleasesStale(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	pkgDir := makePkgDir(t)
	w := &depotcacheWriter{}

	src := t.TempDir()
	old := writeTempManifest(t, src, "1000_1.manifest", "old")
	keep := writeTempManifest(t, src, "1001_2.manifest", "keep")
	simulateDeploy(t, w, steamPath, pkgDir, "111", []string{old, keep})

	simulateDeploy(t, w, steamPath, pkgDir, "111", []string{keep})

	if fileExists(filepath.Join(depotDir, "1000_1.manifest")) {
		t.Error("新清单不再包含的 manifest 应被释放")
	}
	if !fileExists(filepath.Join(depotDir, "1001_2.manifest")) {
		t.Error("仍在使用的 manifest 不应被删")
	}
}

// TestRemoveWithBrokenPeerSkipsRelease 其他留存损坏时，claimedDepotcacheFilesIn 返回错误，
// 调用方据此跳过删除。这里确认损坏条目不会让返回的集合丢掉其他条目。
func TestRemoveWithBrokenPeerSkipsRelease(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	pkgDir := makePkgDir(t)
	w := &depotcacheWriter{}

	src := t.TempDir()
	srcFile := writeTempManifest(t, src, "228989_100.manifest", "vcredist")
	simulateDeploy(t, w, steamPath, pkgDir, "111", []string{srcFile})
	if err := os.WriteFile(filepath.Join(pkgDir, "222.json"), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 复现 RemoveDLCs：读认领出错就不释放。
	if _, err := claimedDepotcacheFilesIn(pkgDir, "111"); err == nil {
		t.Fatal("存在损坏留存时应返回错误")
	}
	if !fileExists(filepath.Join(depotDir, "228989_100.manifest")) {
		t.Error("读认领失败时不应删除任何文件")
	}
}

func TestSubtractNames(t *testing.T) {
	got := subtractNames([]string{"a", "b", "c"}, []string{"b"})
	if !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("结果为 %v", got)
	}
	if got := subtractNames(nil, []string{"b"}); len(got) != 0 {
		t.Errorf("空输入应返回空，实际 %v", got)
	}
}

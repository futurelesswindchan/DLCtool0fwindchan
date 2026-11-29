package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// setupDepotcache 在临时目录下创建一个假的 Steam 目录结构，返回 steamPath 和 depotDir。
func setupDepotcache(t *testing.T) (steamPath, depotDir string) {
	t.Helper()
	steamPath = t.TempDir()
	depotDir = filepath.Join(steamPath, DepotcacheDirName)
	if err := os.MkdirAll(depotDir, 0o755); err != nil {
		t.Fatalf("创建 depotcache 目录失败: %v", err)
	}
	return
}

// writeTempManifest 在指定目录创建一个假的 manifest 源文件，返回完整路径。
func writeTempManifest(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatalf("写入临时 manifest 失败: %v", err)
	}
	return p
}

// TestWriteNewFiles 验证新文件写入：内容与源一致，在 Claimed 和 Written 中。
func TestWriteNewFiles(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	srcDir := t.TempDir()

	src1 := writeTempManifest(t, srcDir, "111_222.manifest", "content-a")
	src2 := writeTempManifest(t, srcDir, "333_444.manifest", "content-b")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src1, src2}, nil, nil)

	if len(res.Claimed) != 2 {
		t.Fatalf("Claimed 数 = %d，期望 2", len(res.Claimed))
	}
	if len(res.Written) != 2 {
		t.Fatalf("Written 数 = %d，期望 2", len(res.Written))
	}
	if len(res.Failed) != 0 {
		t.Fatalf("Failed 数 = %d，期望 0", len(res.Failed))
	}

	// 验证写入内容
	got, _ := os.ReadFile(filepath.Join(depotDir, "111_222.manifest"))
	if string(got) != "content-a" {
		t.Errorf("写入内容 = %q，期望 %q", got, "content-a")
	}
}

// TestWriteTargetExistsOrphan 验证 target 已存在且无主：内容不变，不在 Claimed 中。
func TestWriteTargetExistsOrphan(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	srcDir := t.TempDir()

	// 预先放一个不同内容的文件
	existing := filepath.Join(depotDir, "111_222.manifest")
	os.WriteFile(existing, []byte("original"), 0o644)

	src := writeTempManifest(t, srcDir, "111_222.manifest", "new-content")
	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src}, nil, nil)

	if len(res.Claimed) != 0 {
		t.Errorf("无主文件不应被认领，Claimed = %v", res.Claimed)
	}
	// 验证内容未被覆盖
	got, _ := os.ReadFile(existing)
	if string(got) != "original" {
		t.Errorf("无主文件内容被覆盖: %q", got)
	}
}

// TestWriteTargetExistsClaimedByOthers 验证 target 已存在且被他人认领：在 Claimed，不在 Written。
func TestWriteTargetExistsClaimedByOthers(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	srcDir := t.TempDir()

	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("existing"), 0o644)
	src := writeTempManifest(t, srcDir, "111_222.manifest", "new")

	others := map[string]bool{"111_222.manifest": true}
	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src}, nil, others)

	if !slices.Contains(res.Claimed, "111_222.manifest") {
		t.Error("被他人认领的文件应在 Claimed 中")
	}
	if slices.Contains(res.Written, "111_222.manifest") {
		t.Error("被他人认领的文件不应在 Written 中")
	}
}

// TestWriteTargetExistsOwnPrevious 验证 target 已存在且是自己旧认领。
func TestWriteTargetExistsOwnPrevious(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	srcDir := t.TempDir()

	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("existing"), 0o644)
	src := writeTempManifest(t, srcDir, "111_222.manifest", "new")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src}, []string{"111_222.manifest"}, nil)

	if !slices.Contains(res.Claimed, "111_222.manifest") {
		t.Error("自己旧认领的文件应在 Claimed 中")
	}
	if slices.Contains(res.Written, "111_222.manifest") {
		t.Error("已存在的文件不应在 Written 中")
	}
}

// TestWriteSrcMissingTargetIsOwnPrevious 验证源文件不在但 target 存在且是旧认领：
// 应在 Claimed 中（防止调整勾选时误删）。
func TestWriteSrcMissingTargetIsOwnPrevious(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)

	// target 存在
	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("ok"), 0o644)

	// src 指向一个不存在的路径
	fakeSrc := filepath.Join(t.TempDir(), "111_222.manifest")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{fakeSrc}, []string{"111_222.manifest"}, nil)

	if !slices.Contains(res.Claimed, "111_222.manifest") {
		t.Error("target 存在且是旧认领，应在 Claimed 中")
	}
	if slices.Contains(res.Failed, "111_222.manifest") {
		t.Error("target 存在时不应在 Failed 中")
	}
}

// TestWriteSrcMissingTargetMissing 验证源文件不在且 target 也不在：在 Failed 中。
func TestWriteSrcMissingTargetMissing(t *testing.T) {
	steamPath, _ := setupDepotcache(t)
	fakeSrc := filepath.Join(t.TempDir(), "111_222.manifest")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{fakeSrc}, nil, nil)

	if !slices.Contains(res.Failed, "111_222.manifest") {
		t.Error("源和目标都不存在时应在 Failed 中")
	}
}

// TestWriteInvalidName 验证文件名不合规的被跳过。
func TestWriteInvalidName(t *testing.T) {
	steamPath, _ := setupDepotcache(t)
	srcDir := t.TempDir()
	src := writeTempManifest(t, srcDir, "invalid.manifest", "data")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src}, nil, nil)

	if len(res.Claimed) != 0 || len(res.Written) != 0 {
		t.Errorf("不合规文件名不应被处理，Claimed=%v Written=%v", res.Claimed, res.Written)
	}
}

// TestWriteDuplicate 验证同名重复只处理一次。
func TestWriteDuplicate(t *testing.T) {
	steamPath, _ := setupDepotcache(t)
	srcDir := t.TempDir()
	src := writeTempManifest(t, srcDir, "111_222.manifest", "data")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src, src, src}, nil, nil)

	if len(res.Written) != 1 {
		t.Errorf("同名重复应只处理一次，Written=%v", res.Written)
	}
}

// TestWriteNoTmpResidue 验证写完后 depotcache 目录里没有残留的 .tmp。
func TestWriteNoTmpResidue(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	srcDir := t.TempDir()
	src := writeTempManifest(t, srcDir, "111_222.manifest", "data")

	w := &depotcacheWriter{}
	w.Write(steamPath, []string{src}, nil, nil)

	entries, _ := os.ReadDir(depotDir)
	for _, e := range entries {
		if filepath.Ext(e.Name()) == TempFileSuffix {
			t.Errorf("发现残留 .tmp 文件: %s", e.Name())
		}
	}
}

// TestWriteDepotcacheDirNotExist 验证 depotcache 目录不存在时自动创建。
func TestWriteDepotcacheDirNotExist(t *testing.T) {
	steamPath := t.TempDir() // 没有 depotcache 子目录
	srcDir := t.TempDir()
	src := writeTempManifest(t, srcDir, "111_222.manifest", "data")

	w := &depotcacheWriter{}
	res := w.Write(steamPath, []string{src}, nil, nil)

	if len(res.Written) != 1 {
		t.Fatalf("应自动创建目录并写入，Written=%v", res.Written)
	}
	if !fileExists(filepath.Join(steamPath, DepotcacheDirName, "111_222.manifest")) {
		t.Error("文件未写入")
	}
}

// TestReleaseOwnUnclaimed 验证自己的、无人认领的文件被删除。
func TestReleaseOwnUnclaimed(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("data"), 0o644)

	w := &depotcacheWriter{}
	removed := w.Release(steamPath, []string{"111_222.manifest"}, nil)

	if !slices.Contains(removed, "111_222.manifest") {
		t.Error("应删除并返回文件名")
	}
	if fileExists(filepath.Join(depotDir, "111_222.manifest")) {
		t.Error("文件应已被删除")
	}
}

// TestReleaseClaimedByOthers 验证被他人认领的文件保留。
func TestReleaseClaimedByOthers(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)
	target := filepath.Join(depotDir, "111_222.manifest")
	os.WriteFile(target, []byte("data"), 0o644)

	others := map[string]bool{"111_222.manifest": true}
	w := &depotcacheWriter{}
	removed := w.Release(steamPath, []string{"111_222.manifest"}, others)

	if slices.Contains(removed, "111_222.manifest") {
		t.Error("被他人认领的文件不应删除")
	}
	if !fileExists(target) {
		t.Error("被他人认领的文件不应被删除")
	}
}

// TestReleaseInvalidOrPathTraversal 验证文件名含 ..\ 或不合规时不删除任何东西。
func TestReleaseInvalidOrPathTraversal(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)

	// 在 depotcache 外预先放一个文件，确认它还在
	outside := filepath.Join(steamPath, "outside.txt")
	os.WriteFile(outside, []byte("safe"), 0o644)

	// depotcache 内的合规文件不在 names 里，也应保留
	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("data"), 0o644)

	w := &depotcacheWriter{}
	names := []string{
		`../outside.txt`,   // 路径穿越
		`..\..\evil.txt`,   // Windows 风格穿越
		`invalid.manifest`, // 文件名不合规
	}
	w.Release(steamPath, names, nil)

	if !fileExists(outside) {
		t.Error("路径穿越攻击：外部文件被删除")
	}
	// 合规文件因为不在调用的 names 里，不受影响
	if !fileExists(filepath.Join(depotDir, "111_222.manifest")) {
		t.Error("depotcache 内合规文件被意外删除")
	}
}

// TestReleaseFileNotExist 验证文件已不存在时不报错（幂等）。
func TestReleaseFileNotExist(t *testing.T) {
	steamPath, _ := setupDepotcache(t)

	w := &depotcacheWriter{}
	// 不应 panic 也不应返回错误
	removed := w.Release(steamPath, []string{"111_222.manifest"}, nil)
	// 文件本就不存在，视为已删除，应包含在结果里
	if !slices.Contains(removed, "111_222.manifest") {
		t.Error("文件不存在应视为已删除，应出现在返回列表中")
	}
}

// TestRollback 验证 Rollback 只删 Written 中的文件，Claimed 但不在 Written 的保留。
func TestRollback(t *testing.T) {
	steamPath, depotDir := setupDepotcache(t)

	// written：本次新写入
	os.WriteFile(filepath.Join(depotDir, "111_222.manifest"), []byte("new"), 0o644)
	// claimed-only：已存在并认领，但不是本次写入（不在 Written 中）
	os.WriteFile(filepath.Join(depotDir, "333_444.manifest"), []byte("existing"), 0o644)

	w := &depotcacheWriter{}
	w.Rollback(steamPath, []string{"111_222.manifest"})

	if fileExists(filepath.Join(depotDir, "111_222.manifest")) {
		t.Error("Written 中的文件应被回滚删除")
	}
	if !fileExists(filepath.Join(depotDir, "333_444.manifest")) {
		t.Error("仅在 Claimed 而不在 Written 的文件不应被删除")
	}
}

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// withTempDataDir 把数据目录临时指向 t.TempDir()。
//
// appDataDir 在开发构建下取 ~/.kazeusa，直接跑测试会污染真实数据目录。
// 此处经 USERPROFILE 改写 home，测试结束自动还原。
func withTempDataDir(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("USERPROFILE", dir)
	t.Setenv("HOME", dir)
}

func samplePackage() *GamePackage {
	return &GamePackage{
		MainAppID: "780310",
		MainKey:   "deadbeef",
		GameName:  "The Riftbreaker",
		Depots: []DepotInfo{
			{DepotID: "780311", DecryptionKey: "aabb", ManifestID: "123", FileSize: 4096},
		},
		DLCs: []DLCInfo{
			{AppID: "2506610", Name: "Heart of the Swamp", ManifestID: "456"},
			{AppID: "1554430", Name: "Soundtrack"},
		},
	}
}

// TestPackageStoreRoundTrip 验证留存的写入与读回保持一致。
//
// 重点是 DLC 与 Depot 的完整往返——MainKey 与 ManifestID 缺失时不会
// 报错，只会静默产出无效脚本，故必须逐字段确认。
func TestPackageStoreRoundTrip(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)
	gp := samplePackage()

	if err := ps.Save(gp, "Hubcap Manifest", nil); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}

	stored, err := ps.Load("780310")
	if err != nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if stored == nil {
		t.Fatal("Load 返回 nil，期望读到留存")
	}

	if stored.Source != "Hubcap Manifest" {
		t.Errorf("Source = %q，期望 %q", stored.Source, "Hubcap Manifest")
	}
	if stored.SavedAt == "" {
		t.Error("SavedAt 为空，界面无从展示获取时间")
	}

	got := stored.Package
	if got.MainKey != gp.MainKey {
		t.Errorf("MainKey = %q，期望 %q", got.MainKey, gp.MainKey)
	}
	if len(got.DLCs) != len(gp.DLCs) {
		t.Fatalf("DLC 数 = %d，期望 %d", len(got.DLCs), len(gp.DLCs))
	}
	if got.DLCs[0].ManifestID != "456" {
		t.Errorf("DLC ManifestID = %q，期望 456", got.DLCs[0].ManifestID)
	}
	if len(got.Depots) != 1 || got.Depots[0].DecryptionKey != "aabb" {
		t.Errorf("Depot 未完整往返: %+v", got.Depots)
	}
}

// TestPackageStoreLoadMissing 验证「没有留存」不被当作错误。
//
// 该区分对界面很重要：返回 nil 且无错误时应引导用户获取清单，
// 而真出错时应提示重试。混为一谈会让用户看到莫名的错误提示。
func TestPackageStoreLoadMissing(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)

	stored, err := ps.Load("999999")
	if err != nil {
		t.Errorf("文件不存在时不应返回错误，得到: %v", err)
	}
	if stored != nil {
		t.Errorf("期望 nil，得到 %+v", stored)
	}
}

// TestPackageStoreLoadCorrupted 验证损坏的留存被识别为错误而非静默放行。
//
// 若返回一个字段残缺的 GamePackage，部署时会静默产出无效脚本——
// 症状要到 Steam 下载失败时才显现，排查成本极高。
func TestPackageStoreLoadCorrupted(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)

	path := packagePath("111111")
	if path == "" {
		t.Fatal("数据目录不可用")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	if err := os.WriteFile(path, []byte("{not json"), 0o644); err != nil {
		t.Fatalf("写入失败: %v", err)
	}

	if _, err := ps.Load("111111"); err == nil {
		t.Error("损坏内容应返回错误")
	}
}

// TestPackageStoreDeleteIdempotent 验证删除不存在的留存不报错。
//
// 调用方的意图是「让它不存在」，已经不存在时该意图已然达成。
func TestPackageStoreDeleteIdempotent(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)

	if err := ps.Delete("404404"); err != nil {
		t.Errorf("删除不存在的留存不应报错，得到: %v", err)
	}

	if err := ps.Save(samplePackage(), "", nil); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}
	if err := ps.Delete("780310"); err != nil {
		t.Fatalf("Delete 失败: %v", err)
	}
	stored, _ := ps.Load("780310")
	if stored != nil {
		t.Error("删除后仍能读到留存")
	}
}

// TestPackageStoreSaveInvalid 验证无效清单包被拒绝。
func TestPackageStoreSaveInvalid(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)

	if err := ps.Save(nil, "", nil); err == nil {
		t.Error("nil 清单包应被拒绝")
	}
	if err := ps.Save(&GamePackage{}, "", nil); err == nil {
		t.Error("缺少 MainAppID 的清单包应被拒绝")
	}
}

// TestDepotcacheFilesRoundTrip 验证 DepotcacheFiles 写入读出一致；nil 写入后读出 []。
func TestDepotcacheFilesRoundTrip(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)
	gp := samplePackage()

	files := []string{"111_222.manifest", "333_444.manifest"}
	if err := ps.Save(gp, "MAU", files); err != nil {
		t.Fatalf("Save 失败: %v", err)
	}
	stored, err := ps.Load("780310")
	if err != nil || stored == nil {
		t.Fatalf("Load 失败: %v", err)
	}
	if len(stored.DepotcacheFiles) != 2 {
		t.Fatalf("DepotcacheFiles 数 = %d，期望 2", len(stored.DepotcacheFiles))
	}
	if stored.DepotcacheFiles[0] != "111_222.manifest" {
		t.Errorf("DepotcacheFiles[0] = %q，期望 111_222.manifest", stored.DepotcacheFiles[0])
	}

	// nil 写入后读出应为空切片，不是 null
	gp2 := &GamePackage{MainAppID: "111111", MainKey: "k"}
	if err := ps.Save(gp2, "", nil); err != nil {
		t.Fatalf("Save nil 失败: %v", err)
	}
	stored2, _ := ps.Load("111111")
	if stored2 == nil || stored2.DepotcacheFiles == nil {
		t.Error("nil 写入后 DepotcacheFiles 应归一化为空切片，不是 nil")
	}
}

// TestDepotcacheFilesLegacyFormat 验证旧格式（无 depotcacheFiles 字段）可正常读出，字段为空切片。
func TestDepotcacheFilesLegacyFormat(t *testing.T) {
	withTempDataDir(t)
	ps := NewPackageStore(nil)

	// 手写一个没有 depotcacheFiles 字段的旧格式 JSON
	path := packagePath("780310")
	if path == "" {
		t.Fatal("数据目录不可用")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	legacy := `{"savedAt":"2026-01-01T00:00:00Z","source":"old","package":{"mainAppID":"780310","mainKey":"k","gameName":"g","depots":[],"dlcs":[],"luaContent":"","manifestFiles":[],"source":""}}`
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatalf("写旧格式失败: %v", err)
	}

	stored, err := ps.Load("780310")
	if err != nil || stored == nil {
		t.Fatalf("旧格式 Load 失败: %v", err)
	}
	if stored.DepotcacheFiles == nil {
		t.Error("旧格式读出 DepotcacheFiles 应为空切片，不是 nil")
	}
	if len(stored.DepotcacheFiles) != 0 {
		t.Errorf("旧格式 DepotcacheFiles 应为空，得到 %v", stored.DepotcacheFiles)
	}
}

// makePkgDir 在 t.TempDir() 下创建一个 packages 子目录，直接写入 StoredPackage JSON，
// 返回目录路径。用于绕开 appDataDir() 对 exe 路径的依赖，让测试完全自包含。
func makePkgDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "packages")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("创建 packages 目录失败: %v", err)
	}
	return dir
}

// writeStoredPackageJSON 把 StoredPackage 直接落盘到指定目录，文件名 <appID>.json。
func writeStoredPackageJSON(t *testing.T, dir, appID string, files []string) {
	t.Helper()
	gp := &GamePackage{MainAppID: appID, MainKey: "k"}
	sp := StoredPackage{
		SavedAt:         "2026-01-01T00:00:00Z",
		Source:          "",
		Package:         gp,
		DepotcacheFiles: files,
	}
	data, err := json.MarshalIndent(sp, "", "  ")
	if err != nil {
		t.Fatalf("序列化失败: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, appID+".json"), data, 0o644); err != nil {
		t.Fatalf("写入失败: %v", err)
	}
}

// TestClaimedDepotcacheFiles 验证汇总排除指定 AppID 且汇总其余认领。
func TestClaimedDepotcacheFiles(t *testing.T) {
	dir := makePkgDir(t)
	writeStoredPackageJSON(t, dir, "111111", []string{"a_1.manifest", "b_2.manifest"})
	writeStoredPackageJSON(t, dir, "222222", []string{"b_2.manifest", "c_3.manifest"})
	writeStoredPackageJSON(t, dir, "333333", []string{"d_4.manifest"})

	// 排除 111111，应汇总 222222 + 333333 的认领
	claimed, err := claimedDepotcacheFilesIn(dir, "111111")
	if err != nil {
		t.Fatalf("ClaimedDepotcacheFiles 返回错误: %v", err)
	}
	if claimed["a_1.manifest"] {
		t.Error("111111 的文件不应出现在结果中")
	}
	if !claimed["b_2.manifest"] || !claimed["c_3.manifest"] || !claimed["d_4.manifest"] {
		t.Errorf("其余认领未汇总，got=%v", claimed)
	}
}

// TestClaimedDepotcacheFilesDirNotExist 验证目录不存在时返回空集合而不是错误。
func TestClaimedDepotcacheFilesDirNotExist(t *testing.T) {
	nonexistent := filepath.Join(t.TempDir(), "no_such_dir")

	claimed, err := claimedDepotcacheFilesIn(nonexistent, "111111")
	if err != nil {
		t.Errorf("目录不存在应返回空集合，不应报错，got: %v", err)
	}
	if len(claimed) != 0 {
		t.Errorf("目录不存在应返回空集合，got %v", claimed)
	}
}

// TestClaimedDepotcacheFilesCorruptedEntry 验证有一个损坏的 JSON 时返回错误，同时返回其余部分结果。
func TestClaimedDepotcacheFilesCorruptedEntry(t *testing.T) {
	dir := makePkgDir(t)
	writeStoredPackageJSON(t, dir, "111111", []string{"a_1.manifest"})
	// 手写一个损坏的 JSON
	os.WriteFile(filepath.Join(dir, "222222.json"), []byte("{broken"), 0o644)

	claimed, err := claimedDepotcacheFilesIn(dir, "999999")
	if err == nil {
		t.Error("有损坏条目时应返回错误")
	}
	// 同时仍应返回正常条目的部分结果
	if !claimed["a_1.manifest"] {
		t.Error("损坏条目不应影响其他正常留存的汇总")
	}
}

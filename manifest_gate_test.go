package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestManifestGateTrialClassification(t *testing.T) {
	err := fmt.Errorf("404: %w", ErrNoManifest)
	status, msg := classifyTrialError(err)
	if status != TrialUnsupported || msg != "该源的清单不含 manifest，装上后无法下载" {
		t.Fatalf("错误分类为 %q，提示为 %q", status, msg)
	}
}

func TestManifestGateLuaArchive(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, entry := range []struct{ name, body string }{
		{"sample.lua", "-- sample"}, {"1_2.manifest", "sample"},
		{"invalid.manifest", "sample"}, {"1_3.manifest", ""},
		{"first/1_4.manifest", "sample"}, {"last/1_4.manifest", ""},
	} {
		w, err := zw.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(t.TempDir(), "sample.zip")
	if err := os.WriteFile(archive, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	_, files, err := (&App{}).unzipFile(archive, dir)
	if err != nil || !slices.Equal(files, []string{filepath.Join(dir, "1_2.manifest")}) {
		t.Fatalf("manifest 列表为 %v，错误为 %v", files, err)
	}
}

func TestManifestGateMAUFiles(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"config.json": `{"appId":1}`, "1_2.manifest": "sample", "1_3.manifest": "", "invalid.manifest": "sample"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	src, err := collectMAUSources(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(src.files, []string{filepath.Join(dir, "1_2.manifest")}) || src.manifests["1"] != "2" {
		t.Fatalf("manifest 列表为 %v，索引为 %v", src.files, src.manifests)
	}
}

func TestInstallSuccessMessage(t *testing.T) {
	const (
		plain    = "已入库 2 个 DLC，Steam 库将在几秒内自动刷新"
		conflict = "已入库 2 个 DLC。注意：另有 1 个清单文件也声明了这个游戏（other.lua），" +
			"注入器只会采用其中一份密钥。若下载时提示解密失败，请删除多余的文件"
		warning = "。注意：这个清单包不含 manifest 文件，Steam 下载游戏内容时可能失败"
	)
	const failedWarning = "。有 3 个 manifest 未能写入 Steam 目录，相关内容可能无法下载"
	cases := []struct {
		name       string
		external   []string
		noManifest bool
		failed     int
		want       string
	}{
		{"无附加提示", nil, false, 0, plain},
		{"仅外部声明", []string{"other.lua"}, false, 0, conflict},
		{"仅缺 manifest", nil, true, 0, plain + warning},
		{"外部声明与缺 manifest", []string{"other.lua"}, true, 0, conflict + warning},
		{"仅写入失败", nil, false, 3, plain + failedWarning},
		{"三者同时出现", []string{"other.lua"}, true, 3, conflict + warning + failedWarning},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := installSuccessMessage(2, c.external, c.noManifest, c.failed); got != c.want {
				t.Errorf("提示为 %q，期望 %q", got, c.want)
			}
		})
	}
}

// TestDLCBranchManifestRetained 模拟 fetchDLCDepot 的本地部分：
// 从假的 DLC 分支目录取凭据，删除分支目录后 manifest 仍然可用，并被追加到清单包。
func TestDLCBranchManifestRetained(t *testing.T) {
	// 把系统临时目录指到测试目录，retainManifestFile 新建的目录随测试一起清理。
	tmpRoot := t.TempDir()
	t.Setenv("TMP", tmpRoot)
	t.Setenv("TEMP", tmpRoot)

	branch := t.TempDir()
	files := map[string]string{
		"Key.vdf":              `"1792750" { "DecryptionKey" "abcdef01" }`,
		"1792750_111.manifest": "dlc-manifest",
		"1792751_222.manifest": "other-depot",
		"1792750_333.manifest": "", // 0 字节，不算有效 manifest
		"1792750_bad.manifest": "invalid-name",
		"config.json":          `{"appId":1792750}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(branch, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cred, err := readDepotCredentials(branch, "1792750")
	if err != nil {
		t.Fatal(err)
	}
	if cred.key != "abcdef01" || cred.manifestID != "111" ||
		cred.manifestPath != filepath.Join(branch, "1792750_111.manifest") {
		t.Fatalf("凭据为 %+v", cred)
	}

	kept, err := retainManifestFile(cred.manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(kept) != "1792750_111.manifest" ||
		!strings.HasPrefix(filepath.Base(filepath.Dir(kept)), TempDirPrefix) {
		t.Fatalf("留存路径为 %s", kept)
	}
	// 分支目录随 fetchDLCDepot 的 defer 删除，留存的文件不受影响。
	if err := os.RemoveAll(branch); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(kept); err != nil || string(data) != "dlc-manifest" {
		t.Fatalf("留存文件内容为 %q，错误为 %v", data, err)
	}

	cred.manifestPath = kept
	gp := &GamePackage{
		ManifestFiles: []string{filepath.Join(tmpRoot, "main", "1364781_999.manifest")},
		DLCs:          []DLCInfo{{AppID: "1792750"}, {AppID: "1792751"}},
	}
	filled, added := applyDLCCredentials(gp, []dlcCredential{{appID: "1792750", cred: cred}, {}})
	if filled != 1 || added != 1 {
		t.Fatalf("补齐 %d 项，追加 %d 个", filled, added)
	}
	if !slices.Equal(gp.ManifestFiles, []string{filepath.Join(tmpRoot, "main", "1364781_999.manifest"), kept}) {
		t.Fatalf("manifest 列表为 %v", gp.ManifestFiles)
	}
	if d := gp.DLCs[0]; !d.HasKey || d.DecryptionKey != "abcdef01" || d.ManifestID != "111" {
		t.Fatalf("DLC 为 %+v", d)
	}
	if gp.DLCs[1].HasKey {
		t.Fatal("补齐失败的 DLC 不应被标为有密钥")
	}
}

// TestDLCBranchWithoutManifest 验证分支里只有密钥时照常补齐，不追加 manifest。
func TestDLCBranchWithoutManifest(t *testing.T) {
	branch := t.TempDir()
	if err := os.WriteFile(filepath.Join(branch, "Key.vdf"),
		[]byte(`"1792750" { "DecryptionKey" "abcdef01" }`), 0o600); err != nil {
		t.Fatal(err)
	}
	cred, err := readDepotCredentials(branch, "1792750")
	if err != nil || cred.manifestPath != "" || cred.manifestID != "" {
		t.Fatalf("凭据为 %+v，错误为 %v", cred, err)
	}

	gp := &GamePackage{ManifestFiles: []string{}, DLCs: []DLCInfo{{AppID: "1792750"}}}
	filled, added := applyDLCCredentials(gp, []dlcCredential{{appID: "1792750", cred: cred}})
	if filled != 1 || added != 0 || len(gp.ManifestFiles) != 0 {
		t.Fatalf("补齐 %d 项，追加 %d 个，列表为 %v", filled, added, gp.ManifestFiles)
	}
}

// TestApplyDLCCredentialsDedup 验证主包里已有同名 manifest 时不重复追加。
func TestApplyDLCCredentialsDedup(t *testing.T) {
	gp := &GamePackage{
		ManifestFiles: []string{filepath.Join("a", "1792750_111.manifest")},
		DLCs:          []DLCInfo{{AppID: "1792750"}},
	}
	cred := depotCredentials{key: "k", manifestID: "111", manifestPath: filepath.Join("b", "1792750_111.manifest")}
	if _, added := applyDLCCredentials(gp, []dlcCredential{{appID: "1792750", cred: cred}}); added != 0 || len(gp.ManifestFiles) != 1 {
		t.Fatalf("追加 %d 个，列表为 %v", added, gp.ManifestFiles)
	}
}

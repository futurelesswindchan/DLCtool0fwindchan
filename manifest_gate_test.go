package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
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
	cases := []struct {
		name       string
		external   []string
		noManifest bool
		want       string
	}{
		{"无附加提示", nil, false, plain},
		{"仅外部声明", []string{"other.lua"}, false, conflict},
		{"仅缺 manifest", nil, true, plain + warning},
		{"两者同时出现", []string{"other.lua"}, true, conflict + warning},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := installSuccessMessage(2, c.external, c.noManifest); got != c.want {
				t.Errorf("提示为 %q，期望 %q", got, c.want)
			}
		})
	}
}

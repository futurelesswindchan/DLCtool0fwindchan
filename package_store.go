// package_store.go
//
// 清单解析结果的本地留存。
//
// 存在意义：压缩包在 %TEMP% 内处理后即删，若不留下 GamePackage，用户
// 重启应用后就无法再调整已入库游戏的 DLC 勾选——只能重新联网下载一次
// 清单，既耗流量也消耗认证型源的每日额度。
//
// 序列化后的 GamePackage 比压缩包小两三个数量级，且已是可直接使用的
// 状态（无需再解析），故以 JSON 逐游戏落盘。
//
// 时效处理：本层只负责存取与记录写入时刻，不做任何过期判定。是否需要
// 重新获取由界面结合 SavedAt 呈现给用户决定——清单「旧」不等于「无效」，
// 多数情况下几个月前的清单依然可用。
//
// NOTE: 有意不在此处引入版本号或来源优先级等概念。清单源的探索仍在进行，
// 未来可能出现携带更多元数据的源，届时扩展 StoredPackage 的字段即可，
// 不必推翻存储结构。
//
// DepotcacheFiles：记录本清单认领的 depotcache 文件名（不含路径），供
// 卸载或重新部署时判断哪些文件是本工具为这个游戏写入的。详见 depotcache.go。

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

const (
	// packagesDirName 是清单解析结果的子目录名，位于数据目录下。
	packagesDirName = "packages"
)

// StoredPackage 是 GamePackage 的落盘格式。
//
// 外层包一层元信息而非直接序列化 GamePackage，是为了记录「何时、从哪
// 获取」——二者都是界面需要展示的信息，且无法从 GamePackage 本身推得。
//
// 字段说明：
//   - SavedAt:          写入时刻，RFC 3339 字符串
//   - Source:           获取来源的源名称，本地导入时为空
//   - Package:          清单解析结果
//   - DepotcacheFiles:  本清单认领的 depotcache 文件名（不含路径）
//
// NOTE: SavedAt 用字符串而非 time.Time——本结构会跨 Wails 边界暴露给
// 前端，标准库复合类型会让 wails generate module 静默丢字段。
type StoredPackage struct {
	SavedAt string       `json:"savedAt"`
	Source  string       `json:"source"`
	Package *GamePackage `json:"package"`

	// DepotcacheFiles 是本清单认领的 depotcache 文件名（不含路径）。
	//
	// 卸载或重新部署时，据此判断哪些文件是本工具为这个游戏写入的。
	// 没有出现在任何留存里的文件一律视为他人的，永不删除。
	// 旧版留存没有这个字段，读出来是 nil，等价于「什么都没认领」。
	DepotcacheFiles []string `json:"depotcacheFiles"`
}

// PackageStore 管理清单解析结果的本地留存。
//
// 无内部可变状态，所有方法可并发调用。文件写入经 atomicWriteFile，
// 因此即使在写入过程中断电，也不会留下半截的 JSON。
type PackageStore struct {
	logger *Logger
}

// NewPackageStore 创建清单留存管理器。
func NewPackageStore(logger *Logger) *PackageStore {
	return &PackageStore{logger: logger}
}

func (p *PackageStore) log(format string, args ...any) {
	if p.logger != nil {
		p.logger.Info(format, args...)
	}
}

// packagePath 返回指定主游戏 AppID 的留存文件路径。
//
// 数据目录不可用时返回空字符串，调用方据此跳过留存——它是便利功能，
// 拿不到目录不该让部署失败。
func packagePath(mainAppID string) string {
	dir, err := appDataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, packagesDirName, mainAppID+".json")
}

// Save 留存一份清单解析结果。
//
// 参数：
//   - gp:               清单解析结果，MainAppID 为空时直接返回错误
//   - source:           获取来源的源名称，本地导入时传空
//   - depotcacheFiles:  本次认领的 depotcache 文件名列表，nil 存为空数组
//
// 返回值：
//   - error: 写入失败的原因。调用方应记日志而非中断流程——清单已经
//     部署成功了，没有理由因为留存失败而告知用户部署失败
func (p *PackageStore) Save(gp *GamePackage, source string, depotcacheFiles []string) error {
	if gp == nil || gp.MainAppID == "" {
		return fmt.Errorf("清单包无效，无法留存")
	}

	path := packagePath(gp.MainAppID)
	if path == "" {
		return fmt.Errorf("数据目录不可用")
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建留存目录失败: %w", err)
	}

	// nil 存为空数组，前端拿到的永远是数组而非 null。
	files := depotcacheFiles
	if files == nil {
		files = []string{}
	}

	data, err := json.MarshalIndent(StoredPackage{
		SavedAt:         time.Now().Format(time.RFC3339),
		Source:          source,
		Package:         gp,
		DepotcacheFiles: files,
	}, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化清单失败: %w", err)
	}

	if err := atomicWriteFile(path, data); err != nil {
		return fmt.Errorf("写入清单留存失败: %w", err)
	}

	p.log("清单已留存: AppID %s（%d 个 DLC，来源 %s）",
		gp.MainAppID, len(gp.DLCs), sourceLabel(source))
	return nil
}

// Load 读取指定主游戏的留存清单。
//
// 返回值：
//   - *StoredPackage: 留存内容。不存在或已损坏时为 nil
//   - error:          仅在文件存在但无法使用时返回；「没有留存」不是错误
//
// 不做过期判定：清单旧不等于无效，多数情况下几个月前的清单依然可用。
// 是否重新获取交由用户按 SavedAt 自行判断。
func (p *PackageStore) Load(mainAppID string) (*StoredPackage, error) {
	if mainAppID == "" {
		return nil, nil
	}

	path := packagePath(mainAppID)
	if path == "" {
		return nil, nil
	}

	return readStoredPackage(path)
}

// readStoredPackage 读取并校验一个留存文件。
//
// 从 Load 中拆出，使 ClaimedDepotcacheFiles 可以按目录扫描而不经
// packagePath，测试也能直接指定目录。
//
// 返回值与 Load 相同：文件不存在时返回 nil, nil。
func readStoredPackage(path string) (*StoredPackage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("读取清单留存失败: %w", err)
	}

	var stored StoredPackage
	if err := json.Unmarshal(data, &stored); err != nil {
		return nil, fmt.Errorf("清单留存内容已损坏: %w", err)
	}
	if stored.Package == nil || stored.Package.MainAppID == "" {
		return nil, fmt.Errorf("清单留存内容不完整")
	}

	// 旧版留存没有 DepotcacheFiles 字段，读出来是 nil，归一化成空切片。
	if stored.DepotcacheFiles == nil {
		stored.DepotcacheFiles = []string{}
	}

	return &stored, nil
}

// Delete 删除指定主游戏的留存清单。
//
// 文件不存在视为成功——调用方的意图是「让它不存在」，已经不存在时
// 该意图已然达成。
func (p *PackageStore) Delete(mainAppID string) error {
	path := packagePath(mainAppID)
	if path == "" {
		return nil
	}

	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("删除清单留存失败: %w", err)
	}
	return nil
}

// packagesDirPattern 匹配合法的留存文件名：纯数字 + .json。
var packagesDirPattern = regexp.MustCompile(`^\d+\.json$`)

// ClaimedDepotcacheFiles 汇总除 exceptAppID 外所有留存认领的 depotcache 文件名。
//
// 参数：
//   - exceptAppID: 要排除的主游戏 AppID（通常是当前正在操作的游戏）
//
// 返回值：
//   - map[string]bool: 文件名集合
//   - error:           任一留存文件读取或解析失败时返回。调用方必须据此跳过
//     所有删除操作——读不出来的那份留存可能正认领着某个文件，
//     此时删除就可能删掉别的游戏正在用的 manifest
//
// 读取其他留存失败时仍返回已收集的部分（供写入时的认领判断使用），
// 只有涉及删除时才必须完全信任返回值与 error 的组合。
func (p *PackageStore) ClaimedDepotcacheFiles(exceptAppID string) (map[string]bool, error) {
	dir, err := appDataDir()
	if err != nil {
		// 数据目录不可用时 Save 也必然失败，不可能存在任何认领记录。
		return map[string]bool{}, nil
	}
	return claimedDepotcacheFilesIn(filepath.Join(dir, packagesDirName), exceptAppID)
}

// claimedDepotcacheFilesIn 是 ClaimedDepotcacheFiles 的实现，扫描指定目录。
//
// 拆出来是为了测试：正式构建（非 dev 标签）下 appDataDir 取 exe 同级目录，
// 改 USERPROFILE 无法隔离，同一次 go test 的各用例会共享留存目录。
func claimedDepotcacheFilesIn(pkgDir, exceptAppID string) (map[string]bool, error) {
	entries, err := os.ReadDir(pkgDir)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]bool{}, nil
		}
		return map[string]bool{}, err
	}

	result := make(map[string]bool)
	var firstErr error

	for _, entry := range entries {
		if entry.IsDir() || !packagesDirPattern.MatchString(entry.Name()) {
			continue
		}
		// 去掉 .json 后缀得到 AppID
		appID := entry.Name()[:len(entry.Name())-5]
		if appID == exceptAppID {
			continue
		}

		stored, err := readStoredPackage(filepath.Join(pkgDir, entry.Name()))
		if err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		if stored == nil {
			continue
		}
		for _, name := range stored.DepotcacheFiles {
			result[name] = true
		}
	}

	return result, firstErr
}

// sourceLabel 把可能为空的来源名转成便于阅读的日志文本。
func sourceLabel(source string) string {
	if source == "" {
		return "本地导入"
	}
	return source
}

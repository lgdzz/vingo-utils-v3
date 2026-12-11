// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/11
// 描述: 路径处理辅助方法
// *****************************************************************************

package file

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// uniquePath 返回不冲突的路径：目标不存在时原样返回，存在时依次追加 _1、_2 等后缀。
// 如果无法判断目标是否存在，则原样返回，避免陷入无限循环。
func uniquePath(path string) string {
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return path
		}
		return path
	}

	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)

	for i := 1; ; i++ {
		newPath := base + "_" + strconv.Itoa(i) + ext
		if _, err := os.Stat(newPath); err != nil {
			if os.IsNotExist(err) {
				return newPath
			}
			return path
		}
	}
}

// removeIfExists 删除已存在的目标；目标不存在时不做任何操作。
// path 为空时直接返回 nil，文件和目录均可删除。
func removeIfExists(path string) error {
	if path == "" {
		return nil
	}
	if _, err := os.Lstat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.RemoveAll(path)
}

// resolveCopyTarget 解析复制/移动的实际目标路径：目标为目录时取源文件基本名。
func resolveCopyTarget(src, dst string) string {
	if info, err := os.Stat(dst); err == nil && info.IsDir() {
		return filepath.Join(dst, filepath.Base(src))
	}
	return dst
}

// samePath 判断两个路径是否指向同一位置，先转绝对路径再比较。
func samePath(a, b string) bool {
	pa, err := filepath.Abs(a)
	if err != nil {
		return false
	}
	pb, err := filepath.Abs(b)
	if err != nil {
		return false
	}
	return filepath.Clean(pa) == filepath.Clean(pb)
}

// unzipTargetDir 计算解压目标目录：指定了 dst 则采用，否则取压缩文件同目录下的同名文件夹。
func unzipTargetDir(src string, dst ...string) string {
	if len(dst) > 0 && dst[0] != "" {
		return dst[0]
	}

	dir := filepath.Dir(src)
	name := filepath.Base(src)

	// 去除压缩扩展名
	switch {
	case strings.HasSuffix(name, ".tar.gz"):
		name = strings.TrimSuffix(name, ".tar.gz")
	case strings.HasSuffix(name, ".tgz"):
		name = strings.TrimSuffix(name, ".tgz")
	case strings.HasSuffix(name, ".tar"):
		name = strings.TrimSuffix(name, ".tar")
	case strings.HasSuffix(name, ".zip"):
		name = strings.TrimSuffix(name, ".zip")
	case strings.HasSuffix(name, ".gz"):
		name = strings.TrimSuffix(name, ".gz")
	case strings.HasSuffix(name, ".rar"):
		name = strings.TrimSuffix(name, ".rar")
	case strings.HasSuffix(name, ".7z"):
		name = strings.TrimSuffix(name, ".7z")
	}

	return filepath.Join(dir, name)
}

// safeArchivePath 将归档条目名拼到目标目录下，并校验结果仍在目标目录内。
// 第二个返回值为 false 表示条目存在路径穿越风险，调用方应跳过该条目。
func safeArchivePath(dst, name string) (string, bool) {
	target := filepath.Join(dst, name)
	rel, err := filepath.Rel(dst, target)
	if err != nil || rel == ".." || filepath.IsAbs(rel) ||
		strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", false
	}
	return target, true
}

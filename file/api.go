// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/7/29
// 描述：文件操作公开接口
// *****************************************************************************

package file

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Mkdir 创建目录并自动创建父目录。
// path 已存在时会自动改名（追加 _1、_2 等后缀），返回实际创建的路径。
func Mkdir(path string, mode os.FileMode) (string, error) {
	path = uniquePath(path)
	if err := os.MkdirAll(path, mode); err != nil {
		return "", err
	}
	return path, nil
}

// CreateText 创建空白文本文件，自动创建父目录。
// path 已存在时会自动改名，返回实际创建的文件路径；创建后文件立即关闭。
func CreateText(path string, mode os.FileMode) (string, error) {
	path = uniquePath(path)

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return "", err
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, mode)
	if err != nil {
		return "", err
	}
	defer file.Close()

	return path, nil
}

// Chmod 设置文件或目录的权限。
func Chmod(path string, mode os.FileMode) error {
	return os.Chmod(path, mode)
}

// Copy 复制文件或目录，返回实际复制后的路径。
// 如果 dst 是已存在的目录，则复制到 dst/源文件基本名；目标已存在时自动改名。
func Copy(src, dst string) (string, error) {
	info, err := os.Stat(src)
	if err != nil {
		return "", err
	}

	if dstInfo, err := os.Stat(dst); err == nil && dstInfo.IsDir() {
		dst = filepath.Join(dst, filepath.Base(src))
	}

	dst = uniquePath(dst)

	if info.IsDir() {
		err = copyDir(src, dst)
	} else {
		err = copyFile(src, dst)
	}
	if err != nil {
		return "", err
	}

	return dst, nil
}

// Move 移动文件或目录，返回实际移动后的路径。
// 目标已存在时自动改名；跨磁盘移动时降级为复制后删除源文件。
func Move(src, dst string) (string, error) {
	if _, err := os.Stat(src); err != nil {
		return "", err
	}

	if dstInfo, err := os.Stat(dst); err == nil && dstInfo.IsDir() {
		dst = filepath.Join(dst, filepath.Base(src))
	}

	dst = uniquePath(dst)

	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return "", err
	}

	if err := os.Rename(src, dst); err == nil {
		return dst, nil
	}

	// 跨磁盘移动，降级复制删除
	newPath, err := Copy(src, dst)
	if err != nil {
		return "", err
	}

	err = Delete(src)
	return newPath, err
}

// Rename 重命名文件或目录，newName 为新的基本名。
// 新路径已存在时自动改名，返回实际使用的新路径。
func Rename(path, newName string) (string, error) {
	newPath := filepath.Join(filepath.Dir(path), newName)
	newPath = uniquePath(newPath)

	err := os.Rename(path, newPath)
	return newPath, err
}

// Delete 删除文件或目录，目录会递归删除。
func Delete(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if info.IsDir() {
		return os.RemoveAll(path)
	}
	return os.Remove(path)
}

// ReadText 读取文本文件全部内容。
func ReadText(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteText 写入文本文件，自动创建父目录，文件已存在时直接覆盖，权限固定为 0644。
func WriteText(path string, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// Zip 压缩文件或目录，method 支持 zip（默认）、tar、tar.gz/tgz。
// 未指定 dst 时自动按源文件名生成压缩包路径；目标已存在时自动改名，返回实际压缩包路径。
func Zip(src []string, dst string, method ...string) (string, error) {
	if len(src) == 0 {
		return "", fmt.Errorf("没有需要压缩的文件")
	}

	zipMethod := "zip"
	if len(method) > 0 && method[0] != "" {
		zipMethod = strings.ToLower(method[0])
	}

	dst = buildArchivePath(src, dst, zipMethod)

	switch zipMethod {
	case "zip":
		return zipFileCreate(src, dst)
	case "tar":
		return tarCreate(src, dst)
	case "tar.gz", "tgz":
		return tarGzCreate(src, dst)
	default:
		return "", fmt.Errorf("不支持的压缩格式: %s", zipMethod)
	}
}

// Unzip 解压 zip/tar/tar.gz/tgz/gz 文件，以及通过外部命令处理 7z/rar。
// dst 未指定时解压到压缩包同目录下的同名文件夹；目标目录已存在时自动改名。
func Unzip(src string, dst ...string) error {
	ok, _, err := isArchiveFile(src)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("文件不是压缩文件: %s", src)
	}

	targetDir := unzipTargetDir(src, dst...)
	targetDir = uniquePath(targetDir)

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return err
	}

	ext := strings.ToLower(src)
	switch {
	case strings.HasSuffix(ext, ".zip"):
		return unzipZip(src, targetDir)
	case strings.HasSuffix(ext, ".tar.gz"), strings.HasSuffix(ext, ".tgz"):
		return unzipTarGz(src, targetDir)
	case strings.HasSuffix(ext, ".tar"):
		return unzipTar(src, targetDir)
	case strings.HasSuffix(ext, ".gz"):
		return unzipGzip(src, targetDir)
	case strings.HasSuffix(ext, ".7z"):
		return commandUnzip([]string{"7z", "x", src, "-o" + targetDir})
	case strings.HasSuffix(ext, ".rar"):
		return commandUnzip([]string{"unrar", "x", src, targetDir})
	default:
		return fmt.Errorf("不支持的压缩格式: %s", src)
	}
}

// Size 获取文件或目录占用的字节数，目录会递归统计其中所有普通文件。
func Size(path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if !info.IsDir() {
		return info.Size(), nil
	}

	var size int64
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		size += info.Size()
		return nil
	})
	if err != nil {
		return 0, err
	}
	return size, nil
}

// MkdirOverwrite 创建目录。目录已存在时不做任何操作并返回原路径；
// 路径被普通文件占用时先删除该文件再创建。
func MkdirOverwrite(path string, mode os.FileMode) (string, error) {
	info, err := os.Stat(path)
	if err == nil {
		if info.IsDir() {
			return path, nil
		}
		if err := removeIfExists(path); err != nil {
			return "", err
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}
	return Mkdir(path, mode)
}

// CreateTextOverwrite 创建空白文本文件。目标已存在时先删除再创建，
// 目标是目录时返回错误。
func CreateTextOverwrite(path string, mode os.FileMode) (string, error) {
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		return "", fmt.Errorf("目标路径是目录: %s", path)
	}
	if err := removeIfExists(path); err != nil {
		return "", err
	}
	return CreateText(path, mode)
}

// CopyOverwrite 复制文件或目录，目标已存在时先删除目标再复制。
// 源与目标指向同一路径时不做任何操作，直接返回源路径。
func CopyOverwrite(src, dst string) (string, error) {
	target := resolveCopyTarget(src, dst)
	if samePath(target, src) {
		return src, nil
	}
	if err := removeIfExists(target); err != nil {
		return "", err
	}
	return Copy(src, dst)
}

// MoveOverwrite 移动文件或目录，目标已存在时先删除目标再移动。
// 源与目标指向同一路径时不做任何操作，直接返回源路径。
func MoveOverwrite(src, dst string) (string, error) {
	target := resolveCopyTarget(src, dst)
	if samePath(target, src) {
		return src, nil
	}
	if err := removeIfExists(target); err != nil {
		return "", err
	}
	return Move(src, dst)
}

// RenameOverwrite 重命名文件或目录，新路径已存在时先删除再重命名。
// 新路径与源文件相同时不做任何操作，直接返回原路径。
func RenameOverwrite(path, newName string) (string, error) {
	newPath := filepath.Join(filepath.Dir(path), newName)
	if samePath(newPath, path) {
		return path, nil
	}
	if err := removeIfExists(newPath); err != nil {
		return "", err
	}
	return Rename(path, newName)
}

// UnzipOverwrite 解压文件，目标目录已存在时先递归删除再解压。
func UnzipOverwrite(src string, dst ...string) error {
	targetDir := unzipTargetDir(src, dst...)
	if err := removeIfExists(targetDir); err != nil {
		return err
	}
	return Unzip(src, dst...)
}

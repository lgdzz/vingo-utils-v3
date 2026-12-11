// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/11
// 描述: 压缩功能内部实现
// *****************************************************************************

package file

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/lgdzz/vingo-utils-v3/vingo"
)

// buildArchivePath 计算压缩包目标路径。
// 指定 dst 时自动补齐扩展名并避免重名；未指定时按源文件名生成，多个源文件使用随机名称。
func buildArchivePath(src []string, dst string, method string) string {
	ext := getCompressExt(method)

	if dst != "" {
		if filepath.Ext(dst) == "" {
			dst += ext
		}
		return uniquePath(dst)
	}

	if len(src) == 1 {
		path := src[0]
		name := filepath.Base(path)

		// 单个文件时去掉原扩展名，目录保留原名
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			name = strings.TrimSuffix(name, filepath.Ext(name))
		}

		return uniquePath(filepath.Join(filepath.Dir(path), name+ext))
	}

	return filepath.Join(filepath.Dir(src[0]), vingo.RandomString(5)+ext)
}

// getCompressExt 根据压缩方式返回对应扩展名，未知方式回退为 .zip。
func getCompressExt(method string) string {
	switch strings.ToLower(method) {
	case "tar":
		return ".tar"
	case "tar.gz", "tgz":
		return ".tar.gz"
	case "zip", "":
		return ".zip"
	default:
		return ".zip"
	}
}

// zipFileCreate 创建 zip 压缩包，返回实际压缩包路径。
// 写入完成后会检查 writer 和 file 的 Close 错误，避免静默生成损坏归档。
func zipFileCreate(src []string, dst string) (result string, err error) {
	file, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	writer := zip.NewWriter(file)
	defer func() {
		if closeErr := writer.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	for _, path := range src {
		info, err := os.Stat(path)
		if err != nil {
			return "", err
		}

		base := filepath.Base(path)
		if info.IsDir() {
			err = zipDir(writer, path, base)
		} else {
			err = writeZipFile(writer, path, base)
		}
		if err != nil {
			return "", err
		}
	}

	return dst, nil
}

// writeZipFile 将单个文件写入 zip 归档，name 为归档内的条目名。
func writeZipFile(writer *zip.Writer, src string, name string) error {
	entry, err := writer.Create(name)
	if err != nil {
		return err
	}

	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(entry, file)
	return err
}

// zipDir 递归将目录写入 zip 归档，条目名统一使用正斜杠。
func zipDir(writer *zip.Writer, dir string, base string) error {
	return filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}

		name := filepath.ToSlash(filepath.Join(base, rel))

		if d.IsDir() {
			if rel == "." {
				return nil
			}
			_, err := writer.Create(name + "/")
			return err
		}

		return writeZipFile(writer, path, name)
	})
}

// tarCreate 创建 tar 压缩包，返回实际压缩包路径。
func tarCreate(src []string, dst string) (result string, err error) {
	file, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	writer := tar.NewWriter(file)
	defer func() {
		if closeErr := writer.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	for _, path := range src {
		if err := writeTar(writer, path, filepath.Base(path)); err != nil {
			return "", err
		}
	}

	return dst, nil
}

// tarGzCreate 创建 tar.gz 压缩包，返回实际压缩包路径。
func tarGzCreate(src []string, dst string) (result string, err error) {
	file, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	defer func() {
		if closeErr := file.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	gz := gzip.NewWriter(file)
	defer func() {
		if closeErr := gz.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	writer := tar.NewWriter(gz)
	defer func() {
		if closeErr := writer.Close(); closeErr != nil && err == nil {
			err = closeErr
		}
	}()

	for _, path := range src {
		if err := writeTar(writer, path, filepath.Base(path)); err != nil {
			return "", err
		}
	}

	return dst, nil
}

// writeTar 将文件或目录写入 tar 流，base 为归档内的条目名。
func writeTar(writer *tar.Writer, src string, base string) error {
	info, err := os.Stat(src)
	if err != nil {
		return err
	}

	if info.IsDir() {
		return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			rel, err := filepath.Rel(src, path)
			if err != nil {
				return err
			}

			fileInfo, err := d.Info()
			if err != nil {
				return err
			}

			header, err := tar.FileInfoHeader(fileInfo, "")
			if err != nil {
				return err
			}

			header.Name = filepath.ToSlash(filepath.Join(base, rel))
			if err := writer.WriteHeader(header); err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}
			return copyTarContent(writer, path)
		})
	}

	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return err
	}

	header.Name = filepath.ToSlash(base)
	if err := writer.WriteHeader(header); err != nil {
		return err
	}

	return copyTarContent(writer, src)
}

// copyTarContent 将文件内容复制到 tar 流。
func copyTarContent(writer io.Writer, src string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = io.Copy(writer, file)
	return err
}

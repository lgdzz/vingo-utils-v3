// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/11
// 描述: 解压功能内部实现
// *****************************************************************************

package file

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// unzipZip 解压 zip 文件到 dst，跳过存在路径穿越风险的条目，
// 同名文件通过 uniquePath 改名，保留原有解压行为。
func unzipZip(src, dst string) error {
	reader, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, file := range reader.File {
		path, ok := safeArchivePath(dst, file.Name)
		if !ok {
			continue
		}

		if file.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0755); err != nil {
				return err
			}
			continue
		}

		path = uniquePath(path)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}

		srcFile, err := file.Open()
		if err != nil {
			return err
		}

		dstFile, err := os.Create(path)
		if err != nil {
			srcFile.Close()
			return err
		}

		_, err = io.Copy(dstFile, srcFile)
		dstCloseErr := dstFile.Close()
		srcCloseErr := srcFile.Close()

		if err != nil {
			return err
		}
		if dstCloseErr != nil {
			return dstCloseErr
		}
		if srcCloseErr != nil {
			return srcCloseErr
		}
	}

	return nil
}

// unzipTarGz 解压 tar.gz 文件到 dst。
func unzipTarGz(src, dst string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()

	return extractTar(gz, dst)
}

// unzipTar 解压 tar 文件到 dst。
func unzipTar(src, dst string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	return extractTar(file, dst)
}

// extractTar 从 tar 流中解出目录和普通文件，跳过存在路径穿越风险的条目。
// 其他类型条目（如符号链接）按原有行为忽略。
func extractTar(reader io.Reader, dst string) error {
	tr := tar.NewReader(reader)

	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		target, ok := safeArchivePath(dst, header.Name)
		if !ok {
			continue
		}

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}

		case tar.TypeReg:
			target = uniquePath(target)
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				return err
			}

			file, err := os.Create(target)
			if err != nil {
				return err
			}

			_, err = io.Copy(file, tr)
			closeErr := file.Close()

			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}

	return nil
}

// unzipGzip 解压单个 gz 文件到 dst，文件名取压缩包去掉 .gz 后的基本名。
func unzipGzip(src, dst string) error {
	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	gz, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer gz.Close()

	name := strings.TrimSuffix(filepath.Base(src), ".gz")
	target := uniquePath(filepath.Join(dst, name))

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, gz)
	return err
}

// commandUnzip 调用外部命令解压，args 为完整命令及参数。
func commandUnzip(args []string) error {
	cmd := exec.Command(args[0], args[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("解压失败: %v %s", err, string(output))
	}
	return nil
}

// isArchiveFile 通过文件头判断是否为 zip/gzip/tar 归档。
// 第二个返回值是识别出的类型（zip/gzip/tar）。当前不识别 7z/rar。
func isArchiveFile(path string) (bool, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, "", err
	}
	defer file.Close()

	buf := make([]byte, 512)
	n, err := file.Read(buf)
	if err != nil && err != io.EOF {
		return false, "", err
	}
	buf = buf[:n]

	kind := http.DetectContentType(buf)
	switch kind {
	case "application/zip":
		return true, "zip", nil
	case "application/x-gzip":
		return true, "gzip", nil
	}

	// tar 没有固定 mime，通过 tar 头判断
	if isTar(buf) {
		return true, "tar", nil
	}

	return false, "", nil
}

// isTar 通过 ustar 标识判断缓冲区是否为 tar 文件头。
func isTar(buf []byte) bool {
	if len(buf) < 262 {
		return false
	}
	return string(buf[257:262]) == "ustar"
}

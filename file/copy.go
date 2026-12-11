// *****************************************************************************
// 作者: lgdz
// 创建时间: 2026/12/11
// 描述: 文件与目录复制的内部实现
// *****************************************************************************

package file

import (
	"io"
	"os"
	"path/filepath"
)

// copyFile 复制单个文件，自动创建目标文件的父目录。
// 目标文件已存在时由 os.Create 直接截断覆盖。
func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

// copyDir 递归复制目录，子目录直接沿用同名目标路径，文件则通过 uniquePath 避免冲突。
func copyDir(src, dst string) error {
	if err := os.MkdirAll(dst, 0755); err != nil {
		return err
	}

	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		srcPath := filepath.Join(src, entry.Name())
		dstPath := filepath.Join(dst, entry.Name())

		if entry.IsDir() {
			err = copyDir(srcPath, dstPath)
		} else {
			dstPath = uniquePath(dstPath)
			err = copyFile(srcPath, dstPath)
		}

		if err != nil {
			return err
		}
	}

	return nil
}

//go:build windows

package updater

import (
	"errors"
	"fmt"
	"os"
)

func replaceExecutable(targetPath string, candidatePath string) (string, error) {
	backupPath := targetPath + ".old"
	if err := os.Remove(backupPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("清理旧版本备份 %s 失败: %w", backupPath, err)
	}
	if err := os.Rename(targetPath, backupPath); err != nil {
		return "", fmt.Errorf("暂存当前可执行文件 %s 失败: %w", targetPath, err)
	}
	if err := os.Rename(candidatePath, targetPath); err != nil {
		rollbackErr := os.Rename(backupPath, targetPath)
		if rollbackErr != nil {
			return "", errors.Join(
				fmt.Errorf("安装新版本 %s 失败: %w", targetPath, err),
				fmt.Errorf("恢复旧版本 %s 失败: %w", targetPath, rollbackErr),
			)
		}
		return "", fmt.Errorf("安装新版本 %s 失败，已恢复旧版本: %w", targetPath, err)
	}
	if err := os.Remove(backupPath); err != nil {
		// Windows 通常不允许删除正在运行的旧映像，留下固定备份路径供下次更新清理。
		return backupPath, nil
	}
	return "", nil
}

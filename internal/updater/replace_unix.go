//go:build !windows

package updater

import (
	"fmt"
	"os"
)

func replaceExecutable(targetPath string, candidatePath string) (string, error) {
	if err := os.Rename(candidatePath, targetPath); err != nil {
		return "", fmt.Errorf("替换可执行文件 %s 失败: %w", targetPath, err)
	}
	return "", nil
}

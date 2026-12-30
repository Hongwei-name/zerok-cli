package cmd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Hongwei-name/zerok-cli/internal/buildinfo"
	"github.com/Hongwei-name/zerok-cli/internal/updater"
	"github.com/spf13/cobra"
)

const (
	githubTokenEnvironment         = "GH_TOKEN"
	fallbackGitHubTokenEnvironment = "GITHUB_TOKEN"
	updateAPIEnvironment           = "ZEROK_UPDATE_API_URL"
	progressBarWidth               = 24
	bytesPerMB                     = 1024 * 1024
)

func newUpdateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "检查并更新到最新正式版",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			onProgress, finishProgress := newProgressReporter(cmd.OutOrStdout())
			result, err := updater.Run(cmd.Context(), updater.Request{
				CurrentVersion: buildinfo.Version,
				Repository:     buildinfo.Repository,
				APIBaseURL:     os.Getenv(updateAPIEnvironment),
				Token:          updateToken(),
				OnProgress:     onProgress,
			})
			finishProgress()
			if err != nil {
				return err
			}
			if !result.Updated {
				if _, err := fmt.Fprintf(
					cmd.OutOrStdout(),
					"当前版本 %s，已是最新正式版 %s\n",
					result.CurrentVersion,
					result.LatestVersion,
				); err != nil {
					return fmt.Errorf("输出更新结果失败: %w", err)
				}
				return nil
			}
			if _, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"更新成功：%s → %s（资源：%s）\n",
				result.CurrentVersion,
				result.LatestVersion,
				result.AssetName,
			); err != nil {
				return fmt.Errorf("输出更新结果失败: %w", err)
			}
			if result.BackupPath != "" {
				if _, err := fmt.Fprintf(
					cmd.OutOrStdout(),
					"旧版本备份保留在 %s，下次更新时自动清理\n",
					result.BackupPath,
				); err != nil {
					return fmt.Errorf("输出备份路径失败: %w", err)
				}
			}
			return nil
		},
	}
}

func newProgressReporter(writer io.Writer) (updater.ProgressFunc, func()) {
	if !isTerminalWriter(writer) {
		return nil, func() {}
	}
	printed := false
	onProgress := func(downloaded int64, total int64) {
		printed = true
		if total <= 0 {
			_, _ = fmt.Fprintf(writer, "\r正在下载: %.2f MB", float64(downloaded)/bytesPerMB)
			return
		}
		percent := float64(downloaded) / float64(total) * 100
		if percent > 100 {
			percent = 100
		}
		filled := int(percent / 100 * progressBarWidth)
		if filled > progressBarWidth {
			filled = progressBarWidth
		}
		bar := strings.Repeat("=", filled) + strings.Repeat(" ", progressBarWidth-filled)
		_, _ = fmt.Fprintf(
			writer,
			"\r正在下载 [%s] %5.1f%% (%.2f / %.2f MB)",
			bar,
			percent,
			float64(downloaded)/bytesPerMB,
			float64(total)/bytesPerMB,
		)
	}
	finish := func() {
		if printed {
			_, _ = fmt.Fprintln(writer)
		}
	}
	return onProgress, finish
}

func isTerminalWriter(writer io.Writer) bool {
	file, ok := writer.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return (info.Mode() & os.ModeCharDevice) != 0
}

func updateToken() string {
	for _, name := range []string{githubTokenEnvironment, fallbackGitHubTokenEnvironment} {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token
		}
	}
	return ""
}

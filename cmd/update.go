package cmd

import (
	"fmt"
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
)

func newUpdateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "检查并更新到最新正式版",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			result, err := updater.Run(cmd.Context(), updater.Request{
				CurrentVersion: buildinfo.Version,
				Repository:     buildinfo.Repository,
				APIBaseURL:     os.Getenv(updateAPIEnvironment),
				Token:          updateToken(),
			})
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

func updateToken() string {
	for _, name := range []string{githubTokenEnvironment, fallbackGitHubTokenEnvironment} {
		if token := strings.TrimSpace(os.Getenv(name)); token != "" {
			return token
		}
	}
	return ""
}

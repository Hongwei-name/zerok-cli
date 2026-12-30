package cmd

import (
	"fmt"
	"strings"

	"github.com/Hongwei-name/zerok-cli/internal/scaffold"
	"github.com/Hongwei-name/zerok-cli/templates"
	"github.com/spf13/cobra"
)

func newNewCommand(catalog *scaffold.Catalog) *cobra.Command {
	templateID := templates.MavenCustomID
	command := &cobra.Command{
		Use:   "new <project-name>",
		Short: "使用内置模板创建项目",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return createProject(cmd, catalog, args[0], templateID)
		},
	}
	command.Flags().StringVarP(&templateID, "type", "t", templates.MavenCustomID, templateFlagUsage(catalog))
	command.Flags().StringP("output", "o", ".", "项目父目录（默认为当前目录）")
	command.Flags().StringP("group-id", "g", "", "Java 项目 GroupID / 基础包名（默认 com.zerok）")
	return command
}

func createProject(cmd *cobra.Command, catalog *scaffold.Catalog, projectName string, templateID string) error {
	destination, err := cmd.Flags().GetString("output")
	if err != nil {
		return fmt.Errorf("读取 output 参数失败: %w", err)
	}
	groupID, err := cmd.Flags().GetString("group-id")
	if err != nil {
		return fmt.Errorf("读取 group-id 参数失败: %w", err)
	}
	result, err := catalog.Create(cmd.Context(), scaffold.Request{
		TemplateID:  templateID,
		ProjectName: projectName,
		Destination: destination,
		GroupID:     groupID,
	})
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.OutOrStdout(), "项目 %s 创建成功：%s（模板：%s）\n",
		result.ProjectName,
		result.Path,
		result.TemplateID,
	)
	if err != nil {
		return fmt.Errorf("输出创建结果失败: %w", err)
	}
	return nil
}

func templateFlagUsage(catalog *scaffold.Catalog) string {
	descriptors := catalog.Templates()
	identifiers := make([]string, 0, len(descriptors))
	for _, descriptor := range descriptors {
		identifiers = append(identifiers, descriptor.ID)
	}
	return "模板标识（可选：" + strings.Join(identifiers, "、") + "）"
}

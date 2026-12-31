package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Hongwei-name/zerok-cli/internal/envdetect"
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
	command.Flags().StringP("java-version", "j", "", "Java 目标版本（未指定且在终端运行时交互选择）")
	command.Flags().StringP("frontend", "f", "", "前端框架（仅 monorepo-fullstack 生效，未指定时交互选择）")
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
	javaVersion, err := cmd.Flags().GetString("java-version")
	if err != nil {
		return fmt.Errorf("读取 java-version 参数失败: %w", err)
	}
	frontend, err := cmd.Flags().GetString("frontend")
	if err != nil {
		return fmt.Errorf("读取 frontend 参数失败: %w", err)
	}

	env := envdetect.Detect()
	if frontend == "" && templateID == templates.MonorepoFullstackID && isInteractiveTerminal() {
		picked, err := promptFrontendFramework()
		if err != nil {
			return err
		}
		frontend = picked
	}
	if javaVersion == "" && isInteractiveTerminal() && (templateID == templates.MavenCustomID || templateID == templates.SpringBootCustomID || templateID == templates.MonorepoFullstackID) {
		picked, err := promptJavaVersion(env.JavaVersion)
		if err != nil {
			return err
		}
		javaVersion = picked
	}

	result, err := catalog.Create(cmd.Context(), scaffold.Request{
		TemplateID:  templateID,
		ProjectName: projectName,
		Destination: destination,
		GroupID:     groupID,
		JavaVersion: javaVersion,
		Frontend:    frontend,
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
	if templateID == templates.SpringBootCustomID || templateID == templates.MonorepoFullstackID {
		if err := warnBuildJDK(cmd, env.JavaVersion, result.JavaVersion); err != nil {
			return err
		}
	}
	if templateID == templates.MonorepoFullstackID {
		message := "前端：" + result.Frontend
		if frontend == "vue-ts" || frontend == "react-ts" {
			message += "（旧参数 " + frontend + " 继续使用静态 Node 基线）"
		}
		_, err = fmt.Fprintln(cmd.OutOrStdout(), message)
		if err != nil {
			return fmt.Errorf("输出提示信息失败: %w", err)
		}
	}
	return nil
}

func warnBuildJDK(cmd *cobra.Command, detected, target string) error {
	localVersion, localErr := strconv.Atoi(detected)
	targetVersion, targetErr := strconv.Atoi(target)
	if localErr != nil || targetErr != nil || localVersion >= targetVersion {
		return nil
	}
	_, err := fmt.Fprintf(cmd.ErrOrStderr(),
		"检测到当前 Java %s，项目目标为 Java %s。构建前请设置 JAVA_HOME 和 PATH，并用 mvn -version 确认 Maven 使用 JDK %s 或更高版本。\n",
		detected, target, target)
	if err != nil {
		return fmt.Errorf("输出 JDK 提示失败: %w", err)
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

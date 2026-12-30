package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/Hongwei-name/zerok-cli/internal/buildinfo"
	"github.com/Hongwei-name/zerok-cli/internal/scaffold"
	"github.com/Hongwei-name/zerok-cli/templates"
	"github.com/spf13/cobra"
)

const operationTimeout = 3 * time.Minute

// NewRootCommand builds the command tree with an explicit template catalog.
func NewRootCommand(catalog *scaffold.Catalog) (*cobra.Command, error) {
	if catalog == nil {
		return nil, errors.New("模板目录不能为空")
	}
	root := &cobra.Command{
		Use:           "zerok",
		Short:         "按自定义规范生成项目骨架",
		Long:          rootDescription(catalog),
		Version:       buildinfo.Version,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newListCommand(catalog))
	root.AddCommand(newNewCommand(catalog))
	root.AddCommand(newUpdateCommand())
	return root, nil
}

// Execute runs the CLI and returns the process exit code.
func Execute() int {
	ctx, cancel := context.WithTimeout(context.Background(), operationTimeout)
	defer cancel()
	return execute(ctx, os.Args[1:], os.Stdout, os.Stderr)
}

func execute(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	catalog, err := scaffold.NewCatalog(templates.Builtins()...)
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	root, err := NewRootCommand(catalog)
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	if err := root.ExecuteContext(ctx); err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	return 0
}

func rootDescription(catalog *scaffold.Catalog) string {
	var description strings.Builder
	description.WriteString("zerok 是面向个人开发规范的命令行项目脚手架，通过内置模板生成可扩展的工程骨架。\n\n内置模板：\n")
	for _, templateInfo := range catalog.Templates() {
		fmt.Fprintf(&description, "  %-20s %s\n", templateInfo.ID, templateInfo.Summary)
	}
	description.WriteString("\n常用示例：\n")
	description.WriteString("  zerok list                                      查看所有内置模板\n")
	description.WriteString("  zerok new demo-app                              使用默认模板创建项目\n")
	description.WriteString("  zerok new demo-app -t springboot-custom         交互式创建 Spring Boot 项目\n")
	description.WriteString("  zerok new demo-app -g com.myteam.demo           指定 Java 基础包名\n")
	description.WriteString("  zerok update                                    检查并更新到最新版本\n")
	return description.String()
}

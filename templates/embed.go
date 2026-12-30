package templates

import (
	"embed"

	"github.com/Hongwei-name/zerok-cli/internal/scaffold"
)

const (
	// MavenCustomID identifies the standalone Maven template.
	MavenCustomID = "maven-custom"
	// MonorepoFullstackID identifies the separated frontend and backend template.
	MonorepoFullstackID = "monorepo-fullstack"
	// SpringBootCustomID identifies the standalone Spring Boot template.
	SpringBootCustomID = "springboot-custom"
)

//go:embed all:maven-custom all:monorepo-fullstack all:springboot-custom
var builtinFiles embed.FS

// Builtins returns the templates compiled into the zerok executable.
func Builtins() []scaffold.Definition {
	return []scaffold.Definition{
		{
			ID:      MavenCustomID,
			Summary: "Java 17 Maven 单工程基线，只生成主代码，不创建测试模块",
			Files:   builtinFiles,
			Root:    MavenCustomID,
		},
		{
			ID:      MonorepoFullstackID,
			Summary: "前后端分离的 monorepo 基线：Maven 后端与 Node 前端",
			Files:   builtinFiles,
			Root:    MonorepoFullstackID,
		},
		{
			ID:      SpringBootCustomID,
			Summary: "Spring Boot 4.2 Maven 基线：Java 17、Web、Validation 与 Lombok",
			Files:   builtinFiles,
			Root:    SpringBootCustomID,
		},
	}
}

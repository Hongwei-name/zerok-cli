package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Hongwei-name/zerok-cli/internal/buildinfo"
)

func executeForTest(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := execute(ctx, args, &stdout, &stderr)
	return exitCode, stdout.String(), stderr.String()
}

func readFileForTest(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func TestExecuteNewUsesDefaultMavenTemplate(t *testing.T) {
	destination := t.TempDir()
	exitCode, stdout, stderr := executeForTest(t, "new", "sample-app", "--output", destination)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	for _, fragment := range []string{"sample-app", "maven-custom", "创建成功"} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("stdout does not contain %q: %q", fragment, stdout)
		}
	}
	pomPath := filepath.Join(destination, "sample-app", "pom.xml")
	if pom := readFileForTest(t, pomPath); !strings.Contains(pom, "<artifactId>sample-app</artifactId>") {
		t.Errorf("generated pom.xml does not contain the rendered artifact ID")
	}
}

func TestExecuteNewSelectsMonorepoTemplate(t *testing.T) {
	destination := t.TempDir()
	exitCode, stdout, stderr := executeForTest(
		t,
		"new",
		"portal",
		"-t",
		"monorepo-fullstack",
		"-o",
		destination,
	)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" && !strings.Contains(stderr, "项目目标为 Java 17") {
		t.Errorf("unexpected stderr: %q", stderr)
	}
	if !strings.Contains(stdout, "monorepo-fullstack") {
		t.Errorf("stdout does not name the selected template: %q", stdout)
	}
	packagePath := filepath.Join(destination, "portal", "frontend", "package.json")
	if packageJSON := readFileForTest(t, packagePath); !strings.Contains(packageJSON, "\"name\": \"portal-frontend\"") {
		t.Errorf("generated package.json does not contain the rendered package name")
	}
}

func TestExecuteNewRejectsUnknownTemplateWithoutCreatingFiles(t *testing.T) {
	destination := t.TempDir()
	exitCode, stdout, stderr := executeForTest(
		t,
		"new",
		"sample-app",
		"--type",
		"missing-template",
		"--output",
		destination,
	)
	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "模板不存在") {
		t.Errorf("stderr does not explain the missing template: %q", stderr)
	}
	entries, err := os.ReadDir(destination)
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("destination entry count = %d, want 0", len(entries))
	}
}

func TestExecuteNewHelpListsFlagsAndTemplates(t *testing.T) {
	exitCode, stdout, stderr := executeForTest(t, "new", "--help")
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	for _, fragment := range []string{
		"--type",
		"--output",
		"--group-id",
		"maven-custom",
		"monorepo-fullstack",
		"springboot-custom",
	} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("help output does not contain %q: %q", fragment, stdout)
		}
	}
}

func TestExecuteNewUsesProvidedGroupID(t *testing.T) {
	destination := t.TempDir()
	exitCode, _, stderr := executeForTest(t,
		"new", "sample-app", "-g", "org.example.team", "-o", destination)
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	projectPath := filepath.Join(destination, "sample-app")
	if pom := readFileForTest(t, filepath.Join(projectPath, "pom.xml")); !strings.Contains(pom, "<groupId>org.example.team</groupId>") {
		t.Errorf("generated pom.xml does not contain the provided GroupID")
	}
	if _, err := os.Stat(filepath.Join(projectPath, "src", "main", "java", "org", "example", "team", "Application.java")); err != nil {
		t.Errorf("generated Java source path: %v", err)
	}
}

func TestExecuteRootHelpListsTemplateDescriptions(t *testing.T) {
	exitCode, stdout, stderr := executeForTest(t, "--help")
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	for _, fragment := range []string{
		"maven-custom",
		"Java 17 Maven 单工程基线",
		"monorepo-fullstack",
		"前后端分离的 monorepo 基线",
		"update",
		"检查并更新到最新正式版",
	} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("root help does not contain %q: %q", fragment, stdout)
		}
	}
}

func TestExecuteVersionReportsBuildVersion(t *testing.T) {
	exitCode, stdout, stderr := executeForTest(t, "--version")
	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	expected := "zerok version " + buildinfo.Version + "\n"
	if stdout != expected {
		t.Errorf("version output = %q, want %q", stdout, expected)
	}
}

func TestExecuteUpdateRejectsInsecureAPIURL(t *testing.T) {
	t.Setenv("GH_TOKEN", "unused-primary")
	t.Setenv("GITHUB_TOKEN", "unused-fallback")
	t.Setenv("ZEROK_UPDATE_API_URL", "http://127.0.0.1:1")
	exitCode, stdout, stderr := executeForTest(t, "update")
	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "HTTPS") {
		t.Errorf("stderr does not explain the HTTPS requirement: %q", stderr)
	}
}

func TestUpdateTokenPrefersGHToken(t *testing.T) {
	t.Setenv("GH_TOKEN", "primary-value")
	t.Setenv("GITHUB_TOKEN", "fallback-value")
	if token := updateToken(); token != "primary-value" {
		t.Errorf("updateToken() = %q, want %q", token, "primary-value")
	}
	t.Setenv("GH_TOKEN", "   ")
	if token := updateToken(); token != "fallback-value" {
		t.Errorf("updateToken() fallback = %q, want %q", token, "fallback-value")
	}
}

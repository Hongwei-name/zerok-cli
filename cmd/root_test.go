package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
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
		"maven-custom",
		"monorepo-fullstack",
	} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("help output does not contain %q: %q", fragment, stdout)
		}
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
	} {
		if !strings.Contains(stdout, fragment) {
			t.Errorf("root help does not contain %q: %q", fragment, stdout)
		}
	}
}

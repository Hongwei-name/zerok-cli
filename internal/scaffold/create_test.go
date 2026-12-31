package scaffold_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Hongwei-name/zerok-cli/internal/scaffold"
	"github.com/Hongwei-name/zerok-cli/templates"
)

func newBuiltinCatalog(t *testing.T) *scaffold.Catalog {
	t.Helper()
	catalog, err := scaffold.NewCatalog(templates.Builtins()...)
	if err != nil {
		t.Fatalf("NewCatalog() error = %v", err)
	}
	return catalog
}

func readGeneratedFile(t *testing.T, root string, relativePath string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relativePath)))
	if err != nil {
		t.Fatalf("read generated file %s: %v", relativePath, err)
	}
	return string(content)
}

func assertFileContains(t *testing.T, root string, relativePath string, fragments ...string) {
	t.Helper()
	content := readGeneratedFile(t, root, relativePath)
	for _, fragment := range fragments {
		if !strings.Contains(content, fragment) {
			t.Errorf("%s does not contain %q", relativePath, fragment)
		}
	}
}

func collectGeneratedPaths(t *testing.T, root string) []string {
	t.Helper()
	paths := make([]string, 0)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relativePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		paths = append(paths, filepath.ToSlash(relativePath))
		return nil
	})
	if err != nil {
		t.Fatalf("walk generated project: %v", err)
	}
	return paths
}

func TestCatalogCreateMavenCustomProject(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	destination := t.TempDir()
	result, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  templates.MavenCustomID,
		ProjectName: "order-center",
		Destination: destination,
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	expectedPath := filepath.Join(destination, "order-center")
	if result.Path != expectedPath {
		t.Errorf("created path = %q, want %q", result.Path, expectedPath)
	}
	expectedPaths := []string{
		".gitignore",
		"README.md",
		"pom.xml",
		"src/main/java/com/zerok/Application.java",
	}
	actualPaths := collectGeneratedPaths(t, expectedPath)
	if !slices.Equal(actualPaths, expectedPaths) {
		t.Fatalf("generated files = %v, want %v", actualPaths, expectedPaths)
	}
	assertFileContains(t, expectedPath, "pom.xml",
		"<groupId>com.zerok</groupId>",
		"<artifactId>order-center</artifactId>",
		"<name>order-center</name>",
		"<finalName>order-center</finalName>",
		"<mainClass>com.zerok.Application</mainClass>",
	)
	assertFileContains(t, expectedPath, "src/main/java/com/zerok/Application.java",
		"package com.zerok;",
		"System.out.println(\"Hello from order-center!\");",
	)
	assertFileContains(t, expectedPath, "README.md", "java -jar target/order-center.jar")
}

func TestCatalogCreateMavenCustomProjectWithGroupID(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	result, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  templates.MavenCustomID,
		ProjectName: "order-center",
		Destination: t.TempDir(),
		GroupID:     "com.myteam.shop",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	assertFileContains(t, result.Path, "pom.xml",
		"<groupId>com.myteam.shop</groupId>",
		"<mainClass>com.myteam.shop.Application</mainClass>",
	)
	assertFileContains(t, result.Path, "src/main/java/com/myteam/shop/Application.java",
		"package com.myteam.shop;",
	)
}

func TestCatalogCreateRejectsInvalidGroupID(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	for _, groupID := range []string{"Com.example", "com..example", "com.example.", "com.example_name", "com/../example"} {
		t.Run(groupID, func(t *testing.T) {
			destination := t.TempDir()
			_, err := catalog.Create(context.Background(), scaffold.Request{
				TemplateID:  templates.MavenCustomID,
				ProjectName: "sample-app",
				Destination: destination,
				GroupID:     groupID,
			})
			if err == nil {
				t.Fatalf("Create() accepted invalid GroupID %q", groupID)
			}
			entries, readErr := os.ReadDir(destination)
			if readErr != nil {
				t.Fatalf("read destination: %v", readErr)
			}
			if len(entries) != 0 {
				t.Errorf("destination entry count = %d, want 0", len(entries))
			}
		})
	}
}

func TestCatalogCreateMonorepoFullstackProject(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	destination := t.TempDir()
	result, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  templates.MonorepoFullstackID,
		ProjectName: "Order.Center",
		Destination: destination,
		Frontend:    "static",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	expectedPaths := []string{
		".gitignore",
		"README.md",
		"backend/.gitignore",
		"backend/AGENTS.md",
		"backend/README.md",
		"backend/pom.xml",
		"backend/src/main/java/com/zerok/Application.java",
		"backend/src/main/java/com/zerok/HealthController.java",
		"backend/src/main/resources/application.yml",
		"frontend/package.json",
		"frontend/public/app.js",
		"frontend/public/index.html",
		"frontend/public/styles.css",
		"frontend/server.mjs",
	}
	actualPaths := collectGeneratedPaths(t, result.Path)
	if !slices.Equal(actualPaths, expectedPaths) {
		t.Fatalf("generated files = %v, want %v", actualPaths, expectedPaths)
	}
	assertFileContains(t, result.Path, "backend/pom.xml",
		"<artifactId>order-center-backend</artifactId>",
		"<name>Order.Center Backend</name>",
		"<finalName>order-center-backend</finalName>",
		"<artifactId>spring-boot-starter-parent</artifactId>",
	)
	assertFileContains(t, result.Path, "backend/src/main/java/com/zerok/HealthController.java",
		"\"/api/health\"", "new HealthVO(\"ok\", \"Order.Center\")",
	)
	assertFileContains(t, result.Path, "frontend/package.json",
		"\"name\": \"order-center-frontend\"",
		"\"check\": \"node --check server.mjs && node --check public/app.js\"",
	)
	assertFileContains(t, result.Path, "frontend/public/index.html", "<h1>Order.Center</h1>")
	assertFileContains(t, result.Path, "README.md", "java -jar backend/target/order-center-backend.jar")
}

func TestCatalogCreateSpringBootCustomProject(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	result, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  templates.SpringBootCustomID,
		ProjectName: "Order.Center",
		Destination: t.TempDir(),
		GroupID:     "org.example.team",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	expectedPaths := []string{
		".gitignore",
		"AGENTS.md",
		"README.md",
		"pom.xml",
		"src/main/java/org/example/team/Application.java",
		"src/main/resources/application.yml",
	}
	actualPaths := collectGeneratedPaths(t, result.Path)
	if !slices.Equal(actualPaths, expectedPaths) {
		t.Fatalf("generated files = %v, want %v", actualPaths, expectedPaths)
	}
	assertFileContains(t, result.Path, "pom.xml",
		"<groupId>org.example.team</groupId>",
		"<artifactId>order-center</artifactId>",
		"<version>4.2.1</version>",
		"<java.version>17</java.version>",
		"<artifactId>spring-boot-starter-webmvc</artifactId>",
		"<artifactId>spring-boot-starter-validation</artifactId>",
		"<artifactId>lombok</artifactId>",
		"<finalName>order-center</finalName>",
	)
	assertFileContains(t, result.Path, "src/main/java/org/example/team/Application.java",
		"package org.example.team;",
		"@SpringBootApplication",
		"SpringApplication.run(Application.class, args);",
	)
	assertFileContains(t, result.Path, "src/main/resources/application.yml", "name: order-center", "port: 8080")
	assertFileContains(t, result.Path, "AGENTS.md", "https://nav.chwmwh.cn/AGENTS.md")
}

func TestCatalogCreateRejectsExistingTarget(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	destination := t.TempDir()
	existingPath := filepath.Join(destination, "occupied")
	if err := os.Mkdir(existingPath, 0o755); err != nil {
		t.Fatalf("create existing target: %v", err)
	}
	sentinelPath := filepath.Join(existingPath, "keep.txt")
	if err := os.WriteFile(sentinelPath, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write sentinel file: %v", err)
	}
	_, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  templates.MavenCustomID,
		ProjectName: "occupied",
		Destination: destination,
	})
	if !errors.Is(err, scaffold.ErrTargetExists) {
		t.Fatalf("Create() error = %v, want ErrTargetExists", err)
	}
	content, err := os.ReadFile(sentinelPath)
	if err != nil {
		t.Fatalf("read sentinel file: %v", err)
	}
	if string(content) != "keep" {
		t.Errorf("existing content = %q, want %q", content, "keep")
	}
	entries, err := os.ReadDir(existingPath)
	if err != nil {
		t.Fatalf("read existing target: %v", err)
	}
	if len(entries) != 1 {
		t.Errorf("existing target entry count = %d, want 1", len(entries))
	}
}

func TestCatalogCreateRejectsUnknownTemplate(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	destination := t.TempDir()
	_, err := catalog.Create(context.Background(), scaffold.Request{
		TemplateID:  "missing-template",
		ProjectName: "sample-app",
		Destination: destination,
	})
	if !errors.Is(err, scaffold.ErrTemplateNotFound) {
		t.Fatalf("Create() error = %v, want ErrTemplateNotFound", err)
	}
	entries, err := os.ReadDir(destination)
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("destination entry count = %d, want 0", len(entries))
	}
}

func TestCatalogCreateRejectsInvalidProjectNames(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	testCases := []struct {
		label string
		name  string
	}{
		{label: "empty", name: ""},
		{label: "dot", name: "."},
		{label: "parent", name: ".."},
		{label: "slash", name: "parent/child"},
		{label: "backslash", name: `parent\child`},
		{label: "hidden", name: ".hidden"},
		{label: "trailing dot", name: "project."},
		{label: "space", name: "project name"},
		{label: "reserved device", name: "CON"},
		{label: "reserved device with suffix", name: "com1.txt"},
		{label: "too long", name: strings.Repeat("a", 65)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.label, func(t *testing.T) {
			destination := t.TempDir()
			_, err := catalog.Create(context.Background(), scaffold.Request{
				TemplateID:  templates.MavenCustomID,
				ProjectName: testCase.name,
				Destination: destination,
			})
			if err == nil {
				t.Fatalf("Create() accepted invalid project name %q", testCase.name)
			}
			entries, readErr := os.ReadDir(destination)
			if readErr != nil {
				t.Fatalf("read destination: %v", readErr)
			}
			if len(entries) != 0 {
				t.Errorf("destination entry count = %d, want 0", len(entries))
			}
		})
	}
}

func TestCatalogCreateRejectsCanceledContext(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	destination := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := catalog.Create(ctx, scaffold.Request{
		TemplateID:  templates.MavenCustomID,
		ProjectName: "sample-app",
		Destination: destination,
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Create() error = %v, want context.Canceled", err)
	}
	entries, err := os.ReadDir(destination)
	if err != nil {
		t.Fatalf("read destination: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("destination entry count = %d, want 0", len(entries))
	}
}

func TestNewCatalogRejectsDuplicateDefinitions(t *testing.T) {
	definitions := templates.Builtins()
	definitions = append(definitions, templates.Builtins()...)
	_, err := scaffold.NewCatalog(definitions...)
	if err == nil {
		t.Fatal("NewCatalog() accepted duplicate template identifiers")
	}
}

func TestCatalogTemplatesListsBuiltinsInOrder(t *testing.T) {
	catalog := newBuiltinCatalog(t)
	templateInfos := catalog.Templates()
	if len(templateInfos) != 3 {
		t.Fatalf("template count = %d, want 3", len(templateInfos))
	}
	if templateInfos[0].ID != templates.MavenCustomID ||
		templateInfos[1].ID != templates.MonorepoFullstackID ||
		templateInfos[2].ID != templates.SpringBootCustomID {
		t.Errorf("template order = %q, %q, %q", templateInfos[0].ID, templateInfos[1].ID, templateInfos[2].ID)
	}
	for _, templateInfo := range templateInfos {
		if strings.TrimSpace(templateInfo.Summary) == "" {
			t.Errorf("template %q has an empty summary", templateInfo.ID)
		}
	}
}

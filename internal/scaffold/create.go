package scaffold

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"
)

const (
	directoryMode        fs.FileMode = 0o755
	fileMode             fs.FileMode = 0o644
	executableFileMode   fs.FileMode = 0o755
	maxProjectNameLength             = 64
	templateFileSuffix               = ".tpl"
	defaultGroupID                   = "com.zerok"
	defaultJavaVersion               = "17"
	defaultFrontend                  = "vue"
	groupPathPlaceholder             = "__group_path__"
)

var (
	projectNamePattern         = regexp.MustCompile(`^[A-Za-z0-9]+([._-][A-Za-z0-9]+)*$`)
	groupIDPattern             = regexp.MustCompile(`^[a-z][a-z0-9]*(\.[a-z][a-z0-9]*)*$`)
	windowsReservedNamePattern = regexp.MustCompile(`(?i)^(con|prn|aux|nul|com[1-9]|lpt[1-9])(\..*)?$`)
	nonSlugPattern             = regexp.MustCompile(`[^a-z0-9]+`)
	utf8BOM                    = []byte{0xEF, 0xBB, 0xBF}
	supportedJavaVersions      = map[string]struct{}{
		"17": {},
		"21": {},
		"25": {},
	}
	supportedFrontends = map[string]struct{}{
		"vue-ts":   {},
		"vue":      {},
		"react-ts": {},
		"react":    {},
		"uniapp":   {},
		"static":   {},
	}
)

type outputKind uint8

const (
	outputFile outputKind = iota + 1
	outputDirectory
)

type renderData struct {
	ProjectName      string
	ProjectSlug      string
	GroupID          string
	GroupPath        string
	JavaVersion      string
	Frontend         string
	FullstackBackend bool
}

type outputEntry struct {
	relativePath string
	kind         outputKind
	content      []byte
	mode         fs.FileMode
}

// Request describes one project generation attempt.
type Request struct {
	TemplateID  string
	ProjectName string
	Destination string
	GroupID     string
	JavaVersion string
	Frontend    string
}

// Result reports the created project path and the template that produced it.
type Result struct {
	TemplateID  string
	ProjectName string
	Path        string
	Frontend    string
	JavaVersion string
}

// Create renders the selected template and writes it to a new project directory.
func (catalog *Catalog) Create(ctx context.Context, request Request) (result Result, err error) {
	if ctx == nil {
		return Result{}, errors.New("上下文不能为空")
	}
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("创建项目已取消: %w", err)
	}
	definition, exists := catalog.definitions[request.TemplateID]
	if !exists {
		return Result{}, fmt.Errorf("%w: %q", ErrTemplateNotFound, request.TemplateID)
	}
	if err := validateProjectName(request.ProjectName); err != nil {
		return Result{}, err
	}
	destination, err := normalizeDestination(ctx, request.Destination)
	if err != nil {
		return Result{}, err
	}
	targetPath := filepath.Join(destination, request.ProjectName)
	if err := ensureTargetAvailable(ctx, targetPath); err != nil {
		return Result{}, err
	}
	data, err := buildRenderData(request.ProjectName, request.GroupID, request.JavaVersion, request.Frontend)
	if err != nil {
		return Result{}, err
	}
	entries, err := buildPlan(ctx, definition.files, data)
	if err != nil {
		return Result{}, err
	}
	if definition.backend != nil {
		entries, err = appendBackend(ctx, definition.backend, entries, data)
		if err != nil {
			return Result{}, err
		}
	}
	if definition.frontends != nil && data.Frontend != "static" {
		entries, err = replaceFrontend(ctx, definition.frontends, entries, data)
		if err != nil {
			return Result{}, err
		}
	}
	if err := os.Mkdir(targetPath, directoryMode); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return Result{}, fmt.Errorf("%w: %s", ErrTargetExists, targetPath)
		}
		return Result{}, fmt.Errorf("创建目标目录 %s 失败: %w", targetPath, err)
	}
	defer func() {
		if err == nil {
			return
		}
		if cleanupErr := os.RemoveAll(targetPath); cleanupErr != nil {
			err = errors.Join(err, fmt.Errorf("清理未完成的目标目录 %s 失败: %w", targetPath, cleanupErr))
		}
	}()
	if err := applyPlan(ctx, targetPath, entries); err != nil {
		return Result{}, err
	}
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("创建项目已取消: %w", err)
	}
	return Result{
		TemplateID:  definition.id,
		ProjectName: request.ProjectName,
		Path:        targetPath,
		Frontend:    data.Frontend,
		JavaVersion: data.JavaVersion,
	}, nil
}

func appendBackend(ctx context.Context, files fs.FS, entries []outputEntry, data renderData) ([]outputEntry, error) {
	data.ProjectSlug += "-backend"
	data.ProjectName += " Backend"
	data.FullstackBackend = true
	backendEntries, err := buildPlan(ctx, files, data)
	if err != nil {
		return nil, err
	}
	for _, entry := range backendEntries {
		entry.relativePath = path.Join("backend", entry.relativePath)
		entries = append(entries, entry)
	}
	return entries, nil
}

func replaceFrontend(ctx context.Context, files fs.FS, entries []outputEntry, data renderData) ([]outputEntry, error) {
	frontend, err := fs.Sub(files, path.Join("frontend", data.Frontend))
	if err != nil {
		return nil, fmt.Errorf("打开前端模板 %q 失败: %w", data.Frontend, err)
	}
	frontendEntries, err := buildPlan(ctx, frontend, data)
	if err != nil {
		return nil, err
	}
	result := make([]outputEntry, 0, len(entries)+len(frontendEntries))
	for _, entry := range entries {
		if !strings.HasPrefix(entry.relativePath, "frontend/") {
			result = append(result, entry)
		}
	}
	for _, entry := range frontendEntries {
		entry.relativePath = path.Join("frontend", entry.relativePath)
		result = append(result, entry)
	}
	return result, nil
}

func validateProjectName(projectName string) error {
	if projectName == "" {
		return errors.New("项目名称不能为空")
	}
	if len(projectName) > maxProjectNameLength {
		return fmt.Errorf("项目名称长度不能超过 %d 个字符", maxProjectNameLength)
	}
	if !projectNamePattern.MatchString(projectName) {
		return fmt.Errorf("项目名称 %q 只能包含英文字母、数字和单个 . _ - 分隔符，且须以字母或数字开头结尾",
			projectName,
		)
	}
	if windowsReservedNamePattern.MatchString(projectName) {
		return fmt.Errorf("项目名称 %q 是 Windows 保留名称", projectName)
	}
	return nil
}

func normalizeDestination(ctx context.Context, destination string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("创建项目已取消: %w", err)
	}
	if strings.TrimSpace(destination) == "" {
		return "", errors.New("输出目录不能为空")
	}
	absolutePath, err := filepath.Abs(destination)
	if err != nil {
		return "", fmt.Errorf("解析输出目录 %q 失败: %w", destination, err)
	}
	info, err := os.Stat(absolutePath)
	if err != nil {
		return "", fmt.Errorf("读取输出目录 %s 失败: %w", absolutePath, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("输出路径 %s 不是目录", absolutePath)
	}
	return absolutePath, nil
}

func ensureTargetAvailable(ctx context.Context, targetPath string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("创建项目已取消: %w", err)
	}
	_, statErr := os.Lstat(targetPath)
	if statErr == nil {
		return fmt.Errorf("%w: %s", ErrTargetExists, targetPath)
	}
	if !errors.Is(statErr, fs.ErrNotExist) {
		return fmt.Errorf("检查目标目录 %s 失败: %w", targetPath, statErr)
	}
	return nil
}

func buildRenderData(projectName string, rawGroupID string, rawJavaVersion string, rawFrontend string) (renderData, error) {
	slug := nonSlugPattern.ReplaceAllString(strings.ToLower(projectName), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		return renderData{}, fmt.Errorf("项目名称 %q 无法生成模板标识", projectName)
	}
	groupID, err := normalizeGroupID(rawGroupID)
	if err != nil {
		return renderData{}, err
	}
	javaVersion, err := normalizeJavaVersion(rawJavaVersion)
	if err != nil {
		return renderData{}, err
	}
	frontend, err := normalizeFrontend(rawFrontend)
	if err != nil {
		return renderData{}, err
	}
	return renderData{
		ProjectName: projectName,
		ProjectSlug: slug,
		GroupID:     groupID,
		GroupPath:   strings.ReplaceAll(groupID, ".", "/"),
		JavaVersion: javaVersion,
		Frontend:    frontend,
	}, nil
}
func normalizeGroupID(rawGroupID string) (string, error) {
	groupID := strings.TrimSpace(rawGroupID)
	if groupID == "" {
		return defaultGroupID, nil
	}
	if !groupIDPattern.MatchString(groupID) {
		return "", fmt.Errorf("GroupID %q 不合法，需为全小写字母和数字并以 . 分隔（如 com.zerok）", groupID)
	}
	return groupID, nil
}

func normalizeJavaVersion(rawJavaVersion string) (string, error) {
	version := strings.TrimSpace(rawJavaVersion)
	if version == "" {
		return defaultJavaVersion, nil
	}
	if _, ok := supportedJavaVersions[version]; !ok {
		return "", fmt.Errorf("不支持的 Java 版本 %q，可选值：17、21、25", version)
	}
	return version, nil
}

func normalizeFrontend(rawFrontend string) (string, error) {
	frontend := strings.TrimSpace(rawFrontend)
	if frontend == "" {
		return defaultFrontend, nil
	}
	if _, ok := supportedFrontends[frontend]; !ok {
		return "", fmt.Errorf("不支持的前端框架 %q，可选值：vue、react、uniapp、static", frontend)
	}
	if frontend == "vue-ts" || frontend == "react-ts" {
		return "static", nil
	}
	return frontend, nil
}

func buildPlan(ctx context.Context, files fs.FS, data renderData) ([]outputEntry, error) {
	entries := make([]outputEntry, 0)
	plannedKinds := make(map[string]outputKind)
	walkErr := fs.WalkDir(files, ".", func(templatePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if templatePath == "." {
			return nil
		}
		if err := validateTemplatePath(templatePath); err != nil {
			return err
		}
		resolvedPath := strings.ReplaceAll(templatePath, groupPathPlaceholder, data.GroupPath)
		if err := validateTemplatePath(resolvedPath); err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return fmt.Errorf("读取模板条目 %q 的信息失败: %w", templatePath, err)
		}
		if entry.IsDir() {
			if err := reserveOutputPath(plannedKinds, resolvedPath, outputDirectory); err != nil {
				return err
			}
			entries = append(entries, outputEntry{relativePath: resolvedPath, kind: outputDirectory})
			return nil
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("模板条目 %q 只能是目录或普通文件", templatePath)
		}
		outputPath := resolvedPath
		render := strings.HasSuffix(templatePath, templateFileSuffix)
		if render {
			outputPath = strings.TrimSuffix(resolvedPath, templateFileSuffix)
			if outputPath == "" {
				return fmt.Errorf("模板文件 %q 缺少输出文件名", templatePath)
			}
		}
		if err := reserveOutputPath(plannedKinds, outputPath, outputFile); err != nil {
			return err
		}
		content, err := fs.ReadFile(files, templatePath)
		if err != nil {
			return fmt.Errorf("读取模板文件 %q 失败: %w", templatePath, err)
		}
		if render {
			content, err = renderTemplate(templatePath, content, data)
			if err != nil {
				return err
			}
		}
		mode := fileMode
		if info.Mode().Perm()&0o111 != 0 {
			mode = executableFileMode
		}
		entries = append(entries, outputEntry{
			relativePath: outputPath,
			kind:         outputFile,
			content:      content,
			mode:         mode,
		})
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return entries, nil
}

func validateTemplatePath(templatePath string) error {
	if !fs.ValidPath(templatePath) || strings.ContainsAny(templatePath, "\\:\x00") {
		return fmt.Errorf("模板路径 %q 不是可移植的相对路径", templatePath)
	}
	for _, segment := range strings.Split(templatePath, "/") {
		if strings.HasSuffix(segment, ".") || strings.HasSuffix(segment, " ") {
			return fmt.Errorf("模板路径 %q 的路径段 %q 不能以点或空格结尾", templatePath, segment)
		}
		if windowsReservedNamePattern.MatchString(segment) {
			return fmt.Errorf("模板路径 %q 使用了 Windows 保留名称 %q", templatePath, segment)
		}
	}
	return nil
}

func reserveOutputPath(planned map[string]outputKind, relativePath string, kind outputKind) error {
	if _, exists := planned[relativePath]; exists {
		return fmt.Errorf("模板输出路径冲突: %q 被重复生成", relativePath)
	}
	for parent := path.Dir(relativePath); parent != "."; parent = path.Dir(parent) {
		if planned[parent] == outputFile {
			return fmt.Errorf("模板输出路径冲突: %q 位于文件 %q 之下", relativePath, parent)
		}
	}
	if kind == outputFile {
		prefix := relativePath + "/"
		for existingPath := range planned {
			if strings.HasPrefix(existingPath, prefix) {
				return fmt.Errorf("模板输出路径冲突: 文件 %q 与目录 %q 冲突", relativePath, existingPath)
			}
		}
	}
	planned[relativePath] = kind
	return nil
}

func renderTemplate(templatePath string, content []byte, data renderData) ([]byte, error) {
	parsed, err := template.New(templatePath).Option("missingkey=error").Parse(string(content))
	if err != nil {
		return nil, fmt.Errorf("解析模板文件 %q 失败: %w", templatePath, err)
	}
	var rendered bytes.Buffer
	if err := parsed.Execute(&rendered, data); err != nil {
		return nil, fmt.Errorf("渲染模板文件 %q 失败: %w", templatePath, err)
	}
	return rendered.Bytes(), nil
}

func applyPlan(ctx context.Context, root string, entries []outputEntry) error {
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("写入项目文件已取消: %w", err)
		}
		outputPath := filepath.Join(root, filepath.FromSlash(entry.relativePath))
		relativePath, err := filepath.Rel(root, outputPath)
		if err != nil {
			return fmt.Errorf("计算输出路径 %q 失败: %w", entry.relativePath, err)
		}
		if relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("模板输出路径 %q 越出目标目录", entry.relativePath)
		}
		if entry.kind == outputDirectory {
			if err := os.MkdirAll(outputPath, directoryMode); err != nil {
				return fmt.Errorf("创建目录 %s 失败: %w", outputPath, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(outputPath), directoryMode); err != nil {
			return fmt.Errorf("创建目录 %s 失败: %w", filepath.Dir(outputPath), err)
		}
		content := entry.content
		if strings.EqualFold(filepath.Ext(outputPath), ".md") && !bytes.HasPrefix(content, utf8BOM) {
			content = append(append([]byte{}, utf8BOM...), content...)
		}
		if err := os.WriteFile(outputPath, content, entry.mode); err != nil {
			return fmt.Errorf("写入文件 %s 失败: %w", outputPath, err)
		}
	}
	return nil
}

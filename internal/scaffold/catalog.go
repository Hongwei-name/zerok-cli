package scaffold

import (
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strings"
)

var (
	// ErrTemplateNotFound reports a request for an unregistered template identifier.
	ErrTemplateNotFound = errors.New("模板不存在")
	// ErrTargetExists reports that project creation would overwrite an existing path.
	ErrTargetExists = errors.New("目标目录已存在")
)

var templateIDPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Definition describes a template source supplied to a Catalog.
type Definition struct {
	ID          string
	Summary     string
	Files       fs.FS
	Root        string
	Frontends   fs.FS
	BackendRoot string
}

// TemplateInfo is the public metadata used to list registered templates.
type TemplateInfo struct {
	ID      string
	Summary string
}

type preparedDefinition struct {
	id        string
	summary   string
	files     fs.FS
	frontends fs.FS
	backend   fs.FS
}

// Catalog holds the registered templates and provides project creation.
type Catalog struct {
	definitions map[string]preparedDefinition
}

// NewCatalog validates and registers all supplied template definitions.
func NewCatalog(definitions ...Definition) (*Catalog, error) {
	if len(definitions) == 0 {
		return nil, errors.New("至少需要一个模板定义")
	}
	catalog := &Catalog{
		definitions: make(map[string]preparedDefinition, len(definitions)),
	}
	for _, definition := range definitions {
		prepared, err := prepareDefinition(definition)
		if err != nil {
			return nil, err
		}
		if _, exists := catalog.definitions[prepared.id]; exists {
			return nil, fmt.Errorf("模板标识重复: %q", prepared.id)
		}
		catalog.definitions[prepared.id] = prepared
	}
	return catalog, nil
}

// Templates returns registered template metadata ordered by identifier.
func (catalog *Catalog) Templates() []TemplateInfo {
	infos := make([]TemplateInfo, 0, len(catalog.definitions))
	for _, definition := range catalog.definitions {
		infos = append(infos, TemplateInfo{
			ID:      definition.id,
			Summary: definition.summary,
		})
	}
	sort.Slice(infos, func(left int, right int) bool {
		return infos[left].ID < infos[right].ID
	})
	return infos
}

func prepareDefinition(definition Definition) (preparedDefinition, error) {
	if !templateIDPattern.MatchString(definition.ID) {
		return preparedDefinition{}, fmt.Errorf("模板标识 %q 只能由小写字母、数字和单个连字符组成", definition.ID)
	}
	summary := strings.TrimSpace(definition.Summary)
	if summary == "" {
		return preparedDefinition{}, fmt.Errorf("模板 %q 缺少说明", definition.ID)
	}
	if definition.Files == nil {
		return preparedDefinition{}, fmt.Errorf("模板 %q 缺少文件源", definition.ID)
	}
	if !fs.ValidPath(definition.Root) {
		return preparedDefinition{}, fmt.Errorf("模板 %q 的根路径 %q 不合法", definition.ID, definition.Root)
	}
	files, err := fs.Sub(definition.Files, definition.Root)
	if err != nil {
		return preparedDefinition{}, fmt.Errorf("打开模板 %q 的根路径失败: %w", definition.ID, err)
	}
	info, err := fs.Stat(files, ".")
	if err != nil {
		return preparedDefinition{}, fmt.Errorf("读取模板 %q 的根路径失败: %w", definition.ID, err)
	}
	if !info.IsDir() {
		return preparedDefinition{}, fmt.Errorf("模板 %q 的根路径不是目录", definition.ID)
	}
	var backend fs.FS
	if definition.BackendRoot != "" {
		backend, err = fs.Sub(definition.Files, definition.BackendRoot)
		if err != nil {
			return preparedDefinition{}, fmt.Errorf("打开模板 %q 的后端失败: %w", definition.ID, err)
		}
	}
	return preparedDefinition{
		id:        definition.ID,
		summary:   summary,
		files:     files,
		frontends: definition.Frontends,
		backend:   backend,
	}, nil
}

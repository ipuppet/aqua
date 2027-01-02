package logic

import (
	_ "embed"
	"encoding/json"
)

// 内嵌前端菜单与用户表格结构元数据，随二进制发布。

//go:embed menu.json
var menuJSON []byte

//go:embed structure.json
var structureJSON []byte

// LoadMenus returns the embedded menu metadata.
func LoadMenus() ([]map[string]any, error) {
	menus := []map[string]any{}
	if err := json.Unmarshal(menuJSON, &menus); err != nil {
		return nil, err
	}
	return menus, nil
}

// LoadStructure returns the embedded user-table structure metadata.
func LoadStructure() (map[string]any, error) {
	data := map[string]any{}
	if err := json.Unmarshal(structureJSON, &data); err != nil {
		return nil, err
	}
	return data, nil
}

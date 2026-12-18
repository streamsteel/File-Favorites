// Package store persists only the catalog. Importing never repairs or
// renames the source; recovery is exclusive to loading the active config.
package store

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/streamsteel/File-Favorites/internal/model"
)

const Env = "FILE_FAVORITES_CONFIG"

func Path() (string, error) {
	if p := os.Getenv(Env); p != "" {
		abs, err := filepath.Abs(p)
		if err != nil {
			return "", fmt.Errorf("无法解析配置路径：%w", err)
		}
		return abs, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("无法获取用户配置目录，请设置 %s：%w", Env, err)
	}
	return filepath.Join(dir, "FileFavorites", "favorites.json"), nil
}

// Load returns the backup name only when an invalid file has been moved
// aside. Other I/O errors must block writes until the user can recover.
func Load(path string) (model.Config, string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return model.Empty(), "", nil
	}
	if err != nil {
		return model.Config{}, "", fmt.Errorf("无法读取配置，请检查权限：%w", err)
	}
	c, err := decode(data)
	if err == nil {
		return c, "", nil
	}
	stamp := time.Now().Format("20060102-150405.000000000")
	backup := path + ".broken-" + stamp + "-" + rand.Text() + ".json"
	if moveErr := os.Rename(path, backup); moveErr != nil {
		return model.Config{}, "", fmt.Errorf("配置无效（%v），备份失败，已暂停保存：%w", err, moveErr)
	}
	return model.Empty(), backup, nil
}

// Required fields must be present even when their valid zero value is
// indistinguishable from an omitted field in a Go struct.
func checkFields(data []byte) error {
	var raw struct {
		Groups []map[string]json.RawMessage `json:"groups"`
		Items  []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("JSON 结构无效：%w", err)
	}
	check := func(kind string, rows []map[string]json.RawMessage, keys ...string) error {
		for i, row := range rows {
			for _, k := range keys {
				if len(row[k]) == 0 || bytes.Equal(row[k], []byte("null")) {
					return fmt.Errorf("%s[%d] 缺少 %s", kind, i, k)
				}
			}
		}
		return nil
	}
	if err := check("groups", raw.Groups, "id", "name", "order"); err != nil {
		return err
	}
	return check("items", raw.Items, "id", "name", "path", "groupId", "note", "order", "createdAt")
}

func decode(data []byte) (model.Config, error) {
	if !utf8.Valid(data) {
		return model.Config{}, errors.New("配置须为 UTF-8 编码")
	}
	var c model.Config
	if err := json.Unmarshal(data, &c); err != nil {
		return model.Config{}, fmt.Errorf("无法解析 JSON，请检查字段和时间格式：%w", err)
	}
	if err := checkFields(data); err != nil {
		return model.Config{}, err
	}
	if err := c.Normalize(); err != nil {
		return model.Config{}, fmt.Errorf("配置校验失败：%w", err)
	}
	return c, nil
}

type Mode int

const (
	Merge Mode = iota
	Replace
)

func Import(path string, current model.Config, mode Mode) (model.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Config{}, fmt.Errorf("无法读取导入文件：%w", err)
	}
	other, err := decode(data)
	if err != nil {
		return model.Config{}, fmt.Errorf("导入失败，请检查所选配置：%w", err)
	}
	switch mode {
	case Merge:
		return current.Merge(other), nil
	case Replace:
		return other, nil
	default:
		return model.Config{}, errors.New("请选择合并或替换")
	}
}

// Export protects the files referred to by the catalog, including aliases
// to an existing file. The OS save panel handles overwrite confirmation.
func Export(path string, c model.Config) error {
	dst, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("无法检查目标文件：%w", err)
	}
	key := model.PathKey(path)
	for _, it := range c.Items {
		if key == model.PathKey(it.Path) {
			return errors.New("不能覆盖收藏的源文件，请另选导出位置")
		}
		if dst != nil {
			if src, err := os.Stat(it.Path); err == nil && os.SameFile(src, dst) {
				return errors.New("导出位置指向收藏的源文件，请另选位置")
			}
		}
	}
	return Save(path, c)
}

func Save(path string, c model.Config) error {
	c = c.Clone()
	if err := c.Normalize(); err != nil {
		return fmt.Errorf("配置无效，未保存：%w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("无法编码收藏配置：%w", err)
	}
	if err := writeAtomic(path, append(data, '\n')); err != nil {
		return fmt.Errorf("保存失败，请检查目录权限和磁盘空间：%w", err)
	}
	return nil
}

func writeAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("创建配置目录：%w", err)
	}
	f, err := os.CreateTemp(dir, ".favorites-*.tmp")
	if err != nil {
		return fmt.Errorf("创建临时文件：%w", err)
	}
	defer func() {
		if err != nil {
			if cleanupErr := os.Remove(f.Name()); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("清理临时文件：%w", cleanupErr))
			}
		}
	}()
	_, writeErr := f.Write(data)
	if writeErr == nil {
		writeErr = f.Sync()
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		return fmt.Errorf("写入临时配置：%w", err)
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("替换配置文件：%w", err)
	}
	return nil
}

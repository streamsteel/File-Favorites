package store

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/settings"
)

// ErrConfigCollision prevents startup recovery from renaming the other config.
var ErrConfigCollision = fmt.Errorf("收藏配置与设置文件重名，请将 %s 指向其他文件", Env)

// SettingsPath reserves a sibling file. Check aliases before recovery can
// rename a file or a save can replace one.
func SettingsPath(favorites string) (string, error) {
	favorites, err := model.Absolute(favorites)
	if err != nil {
		return "", fmt.Errorf("无法确定设置目录，请检查收藏配置路径：%w", err)
	}
	path := filepath.Join(filepath.Dir(favorites), "settings.json")
	if strings.EqualFold(filepath.Base(favorites), "settings.json") {
		return "", ErrConfigCollision
	}
	dst, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return path, nil
	}
	if err != nil {
		return "", fmt.Errorf("无法检查设置文件，请检查权限：%w", err)
	}
	src, err := os.Stat(favorites)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("无法检查收藏配置，请检查权限：%w", err)
	}
	if err == nil && os.SameFile(src, dst) {
		return "", ErrConfigCollision
	}
	return path, nil
}

// LoadSettings backs up invalid data only on startup. A read or backup error
// must keep saves disabled until the user can recover the file.
func LoadSettings(path string) (settings.Config, string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings.Default(), "", nil
	}
	if err != nil {
		return settings.Config{}, "", fmt.Errorf("无法读取设置，请检查权限：%w", err)
	}
	c, err := decodeSettings(data)
	if err == nil {
		return c, "", nil
	}
	stamp := time.Now().Format("20060102-150405.000000000")
	backup := path + ".broken-" + stamp + "-" + rand.Text() + ".json"
	if moveErr := os.Rename(path, backup); moveErr != nil {
		return settings.Config{}, "", fmt.Errorf("设置无效（%v），备份失败，已暂停保存：%w", err, moveErr)
	}
	return settings.Default(), backup, nil
}

func decodeSettings(data []byte) (settings.Config, error) {
	if !utf8.Valid(data) {
		return settings.Config{}, errors.New("设置须为 UTF-8 编码")
	}
	var c settings.Config
	if err := json.Unmarshal(data, &c); err != nil {
		return settings.Config{}, fmt.Errorf("无法解析设置 JSON：%w", err)
	}
	// In particular, distinguish a disabled shortcut ("") and switches
	// explicitly set to false from missing or null values.
	fields, err := settingsFields(data, "version", "enabled", "theme", "login", "closeToTray",
		"shortcut", "size", "opacity", "halfHide", "position")
	if err != nil {
		return settings.Config{}, err
	}
	if _, err := settingsFields(fields["position"], "placed", "displayId", "x", "y", "edge"); err != nil {
		return settings.Config{}, fmt.Errorf("悬浮球位置无效：%w", err)
	}
	if err := c.Validate(); err != nil {
		return settings.Config{}, err
	}
	return c, nil
}

func settingsFields(data []byte, keys ...string) (map[string]json.RawMessage, error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, fmt.Errorf("设置结构无效：%w", err)
	}
	for _, key := range keys {
		if len(fields[key]) == 0 || bytes.Equal(fields[key], []byte("null")) {
			return nil, fmt.Errorf("缺少设置字段 %s", key)
		}
	}
	return fields, nil
}

func SaveSettings(path string, c settings.Config) error {
	if err := c.Validate(); err != nil {
		return fmt.Errorf("设置无效，未保存：%w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("无法编码设置：%w", err)
	}
	if err := writeAtomic(path, append(data, '\n')); err != nil {
		return fmt.Errorf("设置未保存，请检查目录权限和磁盘空间：%w", err)
	}
	return nil
}

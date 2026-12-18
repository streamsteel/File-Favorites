// Package model manages favorite references without touching their targets.
package model

import (
	"cmp"
	"crypto/rand"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	Version   = 1
	All       = "*"
	Ungrouped = ""
)

type Config struct {
	Version int     `json:"version"`
	Groups  []Group `json:"groups"`
	Items   []Item  `json:"items"`
}

type Group struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Order int    `json:"order"`
}

type Item struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Path      string    `json:"path"`
	GroupID   string    `json:"groupId"`
	Note      string    `json:"note"`
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"createdAt"`
	IsDir     bool      `json:"isDir,omitempty"`
}

func Empty() Config { return Config{Version: Version, Groups: []Group{}, Items: []Item{}} }

func (c Config) Clone() Config {
	c.Groups = slices.Clone(c.Groups)
	c.Items = slices.Clone(c.Items)
	return c
}

func Absolute(path string) (string, error) {
	if path == "" {
		return "", errors.New("请输入文件或文件夹路径")
	}
	if !utf8.ValidString(path) || strings.ContainsRune(path, 0) {
		return "", errors.New("路径含有无效字符")
	}
	if !filepath.IsAbs(path) {
		return "", errors.New("请输入绝对路径，不能使用相对路径或 ~")
	}
	return filepath.Clean(path), nil
}

func PathKey(path string) string { return pathKey(path, runtime.GOOS == "windows") }

func pathKey(path string, fold bool) string {
	path = filepath.Clean(path)
	if fold {
		return strings.ToUpper(path)
	}
	return path
}

func (c Config) GroupName(id string) string {
	switch id {
	case All:
		return "全部收藏"
	case Ungrouped:
		return "未分组"
	}
	for _, g := range c.Groups {
		if g.ID == id {
			return g.Name
		}
	}
	return ""
}

func (c Config) Item(id string) (Item, bool) {
	for _, it := range c.Items {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

func (c Config) Counts() map[string]int {
	m := map[string]int{All: len(c.Items)}
	for _, it := range c.Items {
		m[it.GroupID]++
	}
	return m
}

// Normalize validates a decoded config, then restores a single stable order.
// A group's custom order is the subsequence of this order belonging to it.
func (c *Config) Normalize() error {
	if c.Version != Version {
		return fmt.Errorf("不支持配置版本 %d，需要版本 1", c.Version)
	}
	if c.Groups == nil || c.Items == nil {
		return errors.New("groups 和 items 必须是数组")
	}
	groups := map[string]bool{Ungrouped: true}
	names := map[string]bool{"全部收藏": true, "未分组": true}
	for i, g := range c.Groups {
		name := strings.TrimSpace(g.Name)
		if g.ID == All || strings.TrimSpace(g.ID) == "" || groups[g.ID] || name == "" || names[name] || g.Order < 0 {
			return fmt.Errorf("第 %d 个分组的 ID、名称或顺序无效或重复", i+1)
		}
		c.Groups[i].Name = name
		groups[g.ID] = true
		names[name] = true
	}
	ids, paths := map[string]bool{}, map[string]bool{}
	for i, it := range c.Items {
		if strings.TrimSpace(it.ID) == "" || ids[it.ID] || strings.TrimSpace(it.Name) == "" || it.Order < 0 || it.CreatedAt.IsZero() || !groups[it.GroupID] {
			return fmt.Errorf("第 %d 条收藏的 ID、名称、顺序、时间或所属分组无效", i+1)
		}
		path, err := Absolute(it.Path)
		if err != nil {
			return fmt.Errorf("第 %d 条收藏路径无效：%w", i+1, err)
		}
		key := PathKey(path)
		if paths[key] {
			return fmt.Errorf("第 %d 条收藏路径重复：%s", i+1, path)
		}
		c.Items[i].Path = path
		ids[it.ID], paths[key] = true, true
	}
	slices.SortStableFunc(c.Groups, func(a, b Group) int { return cmp.Compare(a.Order, b.Order) })
	slices.SortStableFunc(c.Items, func(a, b Item) int { return cmp.Compare(a.Order, b.Order) })
	c.renumber()
	return nil
}

func (c *Config) renumber() {
	for i := range c.Groups {
		c.Groups[i].Order = i
	}
	for i := range c.Items {
		c.Items[i].Order = i
	}
}

func (c *Config) SaveGroup(id, name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", errors.New("请输入分组名称")
	}
	if name == "全部收藏" || name == "未分组" {
		return "", errors.New("该名称为系统分组，请换一个名称")
	}
	idx := -1
	for i, g := range c.Groups {
		if g.ID == id {
			idx = i
		} else if g.Name == name {
			return "", errors.New("已有同名分组，请换一个名称")
		}
	}
	if id == "" {
		id = "g-" + rand.Text()
		c.Groups = append(c.Groups, Group{ID: id, Name: name, Order: len(c.Groups)})
	} else if idx >= 0 {
		c.Groups[idx].Name = name
	} else {
		return "", errors.New("分组不存在")
	}
	return id, nil
}

func (c *Config) DeleteGroup(id string) error {
	i := slices.IndexFunc(c.Groups, func(g Group) bool { return g.ID == id })
	if i < 0 {
		return errors.New("不能删除该分组")
	}
	c.Groups = slices.Delete(c.Groups, i, i+1)
	for j := range c.Items {
		if c.Items[j].GroupID == id {
			c.Items[j].GroupID = Ungrouped
		}
	}
	c.renumber()
	return nil
}

func (c *Config) MoveGroup(id, target string) error {
	i := slices.IndexFunc(c.Groups, func(g Group) bool { return g.ID == id })
	j := slices.IndexFunc(c.Groups, func(g Group) bool { return g.ID == target })
	if i < 0 || j < 0 {
		return errors.New("无法移动该分组")
	}
	g := c.Groups[i]
	c.Groups = slices.Insert(slices.Delete(c.Groups, i, i+1), j, g)
	c.renumber()
	return nil
}

type File struct {
	Path  string
	IsDir bool
}

type Added struct {
	New        int
	Duplicates int
	Focus      string
}

// Add accepts files already inspected by the caller. An existing item is
// revealed instead of changing its group or overwriting its metadata.
func (c *Config) Add(files []File, group string) (Added, error) {
	if group == All {
		group = Ungrouped
	}
	if c.GroupName(group) == "" {
		return Added{}, errors.New("添加目标分组不存在")
	}
	byPath := make(map[string]string, len(c.Items))
	for _, it := range c.Items {
		byPath[PathKey(it.Path)] = it.ID
	}
	var result Added
	var fresh []Item
	for _, f := range files {
		path, err := Absolute(f.Path)
		if err != nil {
			return Added{}, err
		}
		key := PathKey(path)
		if id, ok := byPath[key]; ok {
			if result.Duplicates == 0 {
				result.Focus = id
			}
			result.Duplicates++
			continue
		}
		it := Item{
			ID: "i-" + rand.Text(), Path: path, Name: filepath.Base(path),
			IsDir: f.IsDir, GroupID: group, Order: len(c.Items) + len(fresh),
			CreatedAt: time.Now().Round(0),
		}
		byPath[key] = it.ID
		if result.Focus == "" {
			result.Focus = it.ID
		}
		fresh = append(fresh, it)
	}
	result.New = len(fresh)
	c.Items = append(c.Items, fresh...)
	return result, nil
}

func (c *Config) Remove(id string) error {
	i := slices.IndexFunc(c.Items, func(it Item) bool { return it.ID == id })
	if i < 0 {
		return errors.New("收藏不存在")
	}
	c.Items = slices.Delete(c.Items, i, i+1)
	c.renumber()
	return nil
}

func (c *Config) Relocate(id string, f File) error {
	path, err := Absolute(f.Path)
	if err != nil {
		return err
	}
	key := PathKey(path)
	index := -1
	for i, it := range c.Items {
		if it.ID == id {
			index = i
		} else if PathKey(it.Path) == key {
			return fmt.Errorf("该路径已收藏为「%s」", it.Name)
		}
	}
	if index < 0 {
		return errors.New("收藏不存在")
	}
	it := &c.Items[index]
	if it.Name == filepath.Base(it.Path) {
		it.Name = filepath.Base(path)
	}
	it.Path, it.IsDir = path, f.IsDir
	return nil
}

func (c Config) Position(id string) int {
	it, ok := c.Item(id)
	if !ok {
		return 0
	}
	n := 0
	for _, v := range c.Items {
		if v.GroupID == it.GroupID {
			n++
		}
		if v.ID == id {
			return n
		}
	}
	return 0
}

// Edit takes a one-based group position. Zero appends to the destination.
func (c *Config) Edit(id, name, note, group string, position int) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("请输入显示名")
	}
	if group == All || c.GroupName(group) == "" {
		return errors.New("请选择有效分组")
	}
	it, ok := c.Item(id)
	if !ok {
		return errors.New("收藏不存在")
	}
	size := c.Counts()[group]
	if group != it.GroupID {
		size++
	}
	if position < 0 || position > size {
		return fmt.Errorf("组内位置应为 1 到 %d", size)
	}
	if position == 0 {
		position = size
	}
	oldPos := c.Position(id)
	idx := it.Order
	if it.GroupID != group || position != oldPos {
		c.Items = slices.Delete(c.Items, idx, idx+1)
		idx = len(c.Items)
		n := 0
		for i, v := range c.Items {
			if v.GroupID == group {
				n++
				if n == position {
					idx = i
					break
				}
				idx = i + 1
			}
		}
		c.Items = slices.Insert(c.Items, idx, it)
	}
	c.Items[idx].Name, c.Items[idx].Note, c.Items[idx].GroupID = name, note, group
	c.renumber()
	return nil
}

// Reorder only replaces the slots visible in a filtered view.
func (c *Config) Reorder(ordered []Item) error {
	byID := make(map[string]Item, len(ordered))
	for _, it := range ordered {
		byID[it.ID] = it
	}
	var slots []int
	for i, it := range c.Items {
		if _, ok := byID[it.ID]; ok {
			slots = append(slots, i)
			byID[it.ID] = it
		}
	}
	if len(slots) != len(ordered) {
		return errors.New("列表已变更，请重新排序")
	}
	for i, slot := range slots {
		c.Items[slot] = byID[ordered[i].ID]
	}
	c.renumber()
	return nil
}

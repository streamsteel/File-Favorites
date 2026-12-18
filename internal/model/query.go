package model

import (
	"cmp"
	"crypto/rand"
	"path/filepath"
	"slices"
	"strings"
)

type Sort int

const (
	Custom Sort = iota
	Name
	Created
	Type
)

func (it Item) Kind() string {
	if it.IsDir {
		return "文件夹"
	}
	ext := strings.TrimPrefix(filepath.Ext(it.Path), ".")
	if ext == "" || filepath.Base(it.Path) == "."+ext {
		return "文件"
	}
	return strings.ToUpper(ext)
}

func (c Config) Filter(group, query string, order Sort) []Item {
	query = strings.ToLower(strings.TrimSpace(query))
	result := make([]Item, 0, len(c.Items))
	for _, it := range c.Items {
		if group != All && group != it.GroupID {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(it.Name), query) &&
			!strings.Contains(strings.ToLower(it.Path), query) && !strings.Contains(strings.ToLower(it.Note), query) {
			continue
		}
		result = append(result, it)
	}
	if order != Custom {
		slices.SortStableFunc(result, func(a, b Item) int {
			switch order {
			case Created:
				if n := b.CreatedAt.Compare(a.CreatedAt); n != 0 {
					return n
				}
				return cmp.Compare(b.Order, a.Order)
			case Type:
				if n := strings.Compare(a.Kind(), b.Kind()); n != 0 {
					return n
				}
			}
			return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
		})
	}
	return result
}

// Merge assumes both configurations have been validated. IDs from unrelated
// exports may collide. Local metadata always wins for an existing path.
func (c Config) Merge(other Config) Config {
	out := c.Clone()
	groupIDs, remap, byName := map[string]bool{}, map[string]string{}, map[string]string{}
	for _, g := range out.Groups {
		groupIDs[g.ID] = true
		byName[g.Name] = g.ID
	}
	for _, g := range other.Groups {
		old := g.ID
		if id, ok := byName[g.Name]; ok {
			remap[old] = id
			continue
		}
		if groupIDs[old] {
			g.ID = "g-" + rand.Text()
		}
		remap[old] = g.ID
		groupIDs[g.ID] = true
		g.Order = len(out.Groups)
		out.Groups = append(out.Groups, g)
	}
	ids, paths := map[string]bool{}, map[string]bool{}
	for _, it := range out.Items {
		ids[it.ID] = true
		paths[PathKey(it.Path)] = true
	}
	for _, it := range other.Items {
		if paths[PathKey(it.Path)] {
			continue
		}
		if ids[it.ID] {
			it.ID = "i-" + rand.Text()
		}
		it.GroupID = remap[it.GroupID]
		it.Order = len(out.Items)
		ids[it.ID] = true
		paths[PathKey(it.Path)] = true
		out.Items = append(out.Items, it)
	}
	return out
}

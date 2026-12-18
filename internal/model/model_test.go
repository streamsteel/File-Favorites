package model

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func sample(t *testing.T) (Config, string) {
	t.Helper()
	base := t.TempDir()
	c := Empty()
	id, err := c.SaveGroup("", "工作")
	if err != nil {
		t.Fatal(err)
	}
	files := []File{{Path: filepath.Join(base, "z.PDF")}, {Path: filepath.Join(base, "folder-unique-data"), IsDir: true}, {Path: filepath.Join(base, "A.bmp")}}
	if _, err := c.Add(files, id); err != nil {
		t.Fatal(err)
	}
	for i := range c.Items {
		c.Items[i].CreatedAt = time.Unix(int64(i+1), 0)
	}
	return c, id
}

func TestPathAndDedup(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "报告.PDF")
	raw := root + string(filepath.Separator) + "sub/../报告.PDF"
	for _, tc := range []struct{ name, in, want string }{
		{"空", "", ""}, {"相对", "a/b", ""}, {"非法字符", p + "\x00", ""}, {"编码无效", p + "\xff", ""}, {"清理", raw, p}, {"绝对", p, p},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Absolute(tc.in)
			if got != tc.want || (err == nil) != (tc.want != "") {
				t.Fatalf("got %q %v", got, err)
			}
		})
	}
	if pathKey(p, true) != pathKey(strings.ToLower(p), true) || pathKey(p, false) == pathKey(strings.ToLower(p), false) {
		t.Fatal("case folding")
	}
	c := Empty()
	result, err := c.Add([]File{{Path: p}, {Path: raw}}, All)
	if err != nil || result.New != 1 || result.Duplicates != 1 || c.Items[0].GroupID != "" || result.Focus != c.Items[0].ID {
		t.Fatalf("%+v %v %+v", result, err, c)
	}
	before := c.Clone()
	if _, err := c.Add([]File{{Path: root}, {Path: "relative"}}, Ungrouped); err == nil || !reflect.DeepEqual(before, c) {
		t.Fatal("invalid batch changed config")
	}
}

func TestGroupsAndEdit(t *testing.T) {
	c, g := sample(t)
	h, err := c.SaveGroup("", "参考")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{" ", "未分组", "全部收藏", "工作"} {
		t.Run("reject "+name, func(t *testing.T) {
			if _, err := c.SaveGroup("", name); err == nil {
				t.Fatal(name)
			}
		})
	}
	if err := c.MoveGroup(h, g); err != nil || c.Groups[0].ID != h {
		t.Fatalf("move: %v", err)
	}
	if _, err := c.SaveGroup(h, "资料"); err != nil || c.GroupName(h) != "资料" {
		t.Fatalf("rename: %v", err)
	}
	it := c.Items[1]
	if err := c.Edit(it.ID, "票据", "核对", h, 1); err != nil {
		t.Fatal(err)
	}
	if err := c.DeleteGroup(g); err != nil {
		t.Fatal(err)
	}
	if got := c.Counts(); got[h] != 1 || got[""] != 2 || got[All] != 3 || got[g] != 0 {
		t.Fatal(got)
	}
	moved, ok := c.Item(it.ID)
	if !ok || moved.Name != "票据" || moved.Note != "核对" || moved.Path != it.Path || !moved.CreatedAt.Equal(it.CreatedAt) {
		t.Fatal(moved)
	}
	if err := c.DeleteGroup(""); err == nil {
		t.Fatal("removed system group")
	}
	if err := c.Edit(it.ID, "别名", "", Ungrouped, 1); err != nil || c.Position(it.ID) != 1 {
		t.Fatal(err)
	}
	if err := c.Edit(it.ID, "别名", "", Ungrouped, 4); err == nil {
		t.Fatal("invalid order")
	}
	if err := c.Relocate(it.ID, File{Path: c.Items[1].Path}); err == nil {
		t.Fatal("duplicate path")
	}
	if err := c.Relocate(it.ID, File{Path: filepath.Join(t.TempDir(), "renamed")}); err != nil || c.Items[0].Name != "别名" {
		t.Fatal(err)
	}
	if err := c.Remove(it.ID); err != nil || len(c.Items) != 2 {
		t.Fatalf("remove: %v", err)
	}
}

func TestFilterAndSort(t *testing.T) {
	c, g := sample(t)
	c.Items[0].Name = "Invoice"
	c.Items[1].GroupID = ""
	c.Items[2].Note = "复核 mArCh"
	before := c.Clone()
	for _, tc := range []struct {
		name, group, query string
		order              Sort
		want               []int
	}{
		{"全局", All, "", Custom, []int{0, 1, 2}}, {"指定组", g, "", Custom, []int{0, 2}}, {"未分组", "", "", Custom, []int{1}},
		{"显示名", g, "invoice", Custom, []int{0}}, {"文件名", g, "z.pdf", Custom, []int{0}}, {"备注", All, "MARCH", Custom, []int{2}},
		{"目录", All, filepath.Dir(c.Items[1].Path), Custom, []int{0, 1, 2}}, {"跨组不匹配", g, "folder-unique-data", Custom, nil},
		{"名称", All, "", Name, []int{2, 1, 0}}, {"添加时间", All, "", Created, []int{2, 1, 0}}, {"类型", All, "", Type, []int{2, 0, 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := c.Filter(tc.group, tc.query, tc.order)
			if len(got) != len(tc.want) {
				t.Fatalf("got %+v", got)
			}
			for j, i := range tc.want {
				if got[j].ID != before.Items[i].ID {
					t.Fatalf("got %+v", got)
				}
			}
		})
	}
	if !reflect.DeepEqual(before, c) {
		t.Fatal("filter changed config")
	}
	filtered := c.Filter(g, "", Custom)
	slices.Reverse(filtered)
	if err := c.Reorder(filtered); err != nil || c.Items[0].ID != before.Items[2].ID || c.Items[1] != before.Items[1] {
		t.Fatalf("reorder: %v %+v", err, c)
	}
	if err := c.Reorder([]Item{c.Items[0], c.Items[0]}); err == nil {
		t.Fatal("accepted stale order")
	}
}

func TestValidation(t *testing.T) {
	c, _ := sample(t)
	for _, tc := range []struct {
		name   string
		mutate func(*Config)
	}{
		{"version", func(d *Config) { d.Version++ }}, {"missing groups", func(d *Config) { d.Groups = nil }},
		{"duplicate ID", func(d *Config) { d.Items[0].ID = d.Items[1].ID }}, {"duplicate path", func(d *Config) { d.Items[0].Path = d.Items[1].Path }},
		{"unknown group", func(d *Config) { d.Items[0].GroupID = "absent" }}, {"empty date", func(d *Config) { d.Items[1].CreatedAt = time.Time{} }},
		{"relative", func(d *Config) { d.Items[1].Path = "folder-unique-data" }}, {"order", func(d *Config) { d.Groups[0].Order = -1 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := c.Clone()
			tc.mutate(&d)
			if d.Normalize() == nil {
				t.Fatal("accepted invalid config")
			}
		})
	}
}

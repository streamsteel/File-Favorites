package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/streamsteel/File-Favorites/internal/model"
	"github.com/streamsteel/File-Favorites/internal/platform"
	"github.com/streamsteel/File-Favorites/internal/store"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *App) addMenu(m *ui.Menu) {
	m.Item("添加文件").OnClick(func() { a.pickAdd(false) })
	m.Item("添加文件夹").OnClick(func() { a.pickAdd(true) })
	m.Item("粘贴路径添加").OnClick(func() { a.pasting.Set(true) })
}

func (a *App) pickAdd(dir bool) {
	title := "添加文件"
	if dir {
		title = "添加文件夹"
	}
	a.pick(platform.Picker{Title: title, Directory: dir, Multiple: true}, func(paths []string) {
		a.add(paths, a.group.Peek())
	})
}

func (a *App) pick(p platform.Picker, done func([]string)) {
	system := a.system
	run(a, func(context.Context) ([]string, error) { return system.Pick(p) }, func(paths []string) {
		if len(paths) > 0 {
			done(paths)
		}
	})
}

func (a *App) pasteDialog() {
	ui.Dialog(a.pasting, func(panel ui.Element) {
		panel.Label("粘贴路径添加").Style(dialogStyle)
		path := ui.NewSignal("")
		submit := func() {
			if a.busy.Peek() {
				return
			}
			value := strings.Trim(path.Peek(), "\r\n")
			if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
				value = value[1 : len(value)-1]
			}
			a.add([]string{value}, a.group.Peek())
		}
		ui.Text("粘贴路径添加").Style(dialogTitle)
		ui.Text("请输入文件或文件夹的绝对路径").Style(body)
		ui.TextInput(path).Placeholder("绝对路径").OnSubmit(submit).Label("绝对路径").Style(fieldStyle).Focus()
		a.actions("添加收藏", func() { a.pasting.Set(false) }, submit)
	})
}

func (a *App) actions(ok string, cancel, submit func()) {
	ui.Row().Style(row, s.Justify(s.End)).Children(func() {
		ui.Button("取消").Style(rounded, flat).Disabled(a.busy).OnClick(cancel)
		ui.PrimaryButton(ok).Style(rounded).Disabled(a.busy).OnClick(submit)
	})
}

var fieldStyle = s.Of(s.Height(44), s.Padding(8, 12), s.FontSize(14), s.Radius(12))

func checkFile(raw string) (model.File, error) {
	path, err := model.Absolute(raw)
	if err != nil {
		return model.File{}, err
	}
	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return model.File{}, fmt.Errorf("文件不存在，请检查路径：%w", err)
	}
	if err != nil {
		return model.File{}, fmt.Errorf("无法访问，请检查权限：%w", err)
	}
	return model.File{Path: path, IsDir: info.IsDir()}, nil
}

type checked struct {
	files    []model.File
	problems []string
}

func (a *App) add(paths []string, target string) {
	if len(paths) == 0 {
		return
	}
	paths = slices.Clone(paths)
	run(a, func(ctx context.Context) (checked, error) {
		var result checked
		for _, p := range paths {
			if ctx.Err() != nil {
				return checked{}, ctx.Err()
			}
			f, err := checkFile(p)
			if err != nil {
				result.problems = append(result.problems, err.Error())
				continue
			}
			result.files = append(result.files, f)
		}
		if len(result.files) == 0 {
			return checked{}, errors.New(strings.Join(result.problems, "\n"))
		}
		return result, nil
	}, func(batch checked) {
		before := a.data.Peek()
		c := before.config.Clone()
		result, err := c.Add(batch.files, target)
		if err != nil {
			a.issue.Set(err.Error())
			return
		}
		invalid := maps.Clone(before.unavailable)
		restored := map[string]bool{}
		for _, f := range batch.files {
			restored[model.PathKey(f.Path)] = f.IsDir
		}
		for i, it := range c.Items {
			if dir, ok := restored[model.PathKey(it.Path)]; ok {
				delete(invalid, it.ID)
				c.Items[i].IsDir = dir
			}
		}
		next := snapshot(c, invalid)
		show := func() {
			a.pasting.Set(false)
			a.chooseGroup(target)
			a.focusItem(result.Focus)
			message := fmt.Sprintf("已添加 %d 项", result.New)
			if result.Duplicates > 0 {
				message += fmt.Sprintf("，%d 项已存在，已定位", result.Duplicates)
			}
			if result.New == 0 {
				message = "该路径已收藏，已定位到已有收藏"
			}
			ui.Current().Toast(message)
			if len(batch.problems) > 0 {
				a.issue.Set("部分路径未添加：\n" + strings.Join(batch.problems, "\n"))
			}
		}
		if result.New == 0 {
			a.data.Set(next)
			show()
			return
		}
		a.save(next, show)
	})
}

// Publish the new snapshot only after rename has succeeded.
func (a *App) save(next *catalog, done func()) {
	path := a.path
	if path == "" {
		a.issue.Set("配置尚未读入，无法保存。请检查配置目录后刷新。")
		return
	}
	if a.busy.Peek() {
		a.issue.Set("上一步操作还未结束，请稍后重试。")
		return
	}
	a.saving = true
	reserved, previous := a.settingsPath, a.data.Peek()
	run(a, func(context.Context) (*catalog, error) {
		known := make(map[string]bool, len(previous.config.Items))
		for _, it := range previous.config.Items {
			known[it.Path] = true
		}
		for _, it := range next.config.Items {
			if strings.EqualFold(path, it.Path) || (!known[it.Path] && samePath(path, it.Path)) {
				return nil, errors.New("不能将当前收藏配置作为收藏源文件，请先移除该条目。")
			}
			if !known[it.Path] && samePath(reserved, it.Path) {
				return nil, errors.New("不能将应用的设置文件作为收藏源文件，请选择其他文件。")
			}
		}
		if err := store.Save(path, next.config); err != nil {
			return nil, err
		}
		return next, nil
	}, func(saved *catalog) {
		a.data.Set(saved)
		if done != nil {
			done()
		}
	})
}

func (a *App) focusItem(id string) {
	it, ok := a.data.Peek().config.Item(id)
	if !ok {
		return
	}
	if a.group.Peek() != model.All && a.group.Peek() != it.GroupID {
		a.group.Set(it.GroupID)
	}
	a.query.Set("")
	a.selected.Set(id)
	ui.Current().Post(func() {
		if a.ctx.Err() != nil || a.selected.Peek() != id {
			return
		}
		for i, v := range a.visible.Peek() {
			if v.ID == id {
				a.grid.ScrollTo(i, s.Center)
				a.grid.Focus()
				break
			}
		}
	})
}

func (a *App) gridArea() {
	over := ui.NewSignal(false)
	ui.Column().Label("收藏区域").Style(s.Grow(1), s.Height(0), s.Radius(20),
		s.When(over, s.Background(secondary), s.BorderColor(primary), s.BorderWidth(2)),
	).OnFileDragOver(over.Set).OnFileDrop(func(paths []string) { a.add(paths, a.group.Peek()) }).
		ContextMenu(a.blankMenu).Children(func() {
		a.collection()
		ui.Show(over, func() {
			ui.Column().Style(s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.Left(0), s.Right(0), s.Radius(16), center, s.Background(secondary.Alpha(0.94))).Children(func() {
				ui.Text(func() string { return "松开以添加到「" + a.targetName(a.group.Get()) + "」" }).Style(dialogTitle)
			})
		})
	})
}

func (a *App) targetName(id string) string {
	if id == model.All {
		id = model.Ungrouped
	}
	return a.data.Get().config.GroupName(id)
}

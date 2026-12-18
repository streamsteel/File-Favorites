// Package platform is the narrow boundary between the view and the OS.
package platform

import (
	"fmt"
	"runtime"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
)

type Picker struct {
	Title                     string
	Directory, Multiple, JSON bool
}

type Desktop interface {
	Pick(Picker) ([]string, error)
	SaveAs() (string, error)
	Open(string) error
	Reveal(string) error
	Copy(string) error
}

type Native struct{}

func RevealLabel() string {
	if runtime.GOOS == "darwin" {
		return "在访达中显示"
	}
	return "在资源管理器中显示"
}

func jsonFilter() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "收藏夹配置", Extensions: []string{"json"}}}
}

func (Native) Pick(p Picker) ([]string, error) {
	opts := mygo.OpenDialogOptions{
		Parent: mygo.FocusedWindow(), Title: p.Title,
		Multiple: p.Multiple, Directory: p.Directory,
	}
	if p.JSON {
		opts.Filters = jsonFilter()
	}
	paths, err := mygo.Dialog.Open(opts)
	if err != nil {
		return nil, fmt.Errorf("无法选择路径，请重试：%w", err)
	}
	return paths, nil
}

func (Native) SaveAs() (string, error) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent: mygo.FocusedWindow(), Title: "导出配置", DefaultPath: "favorites.json", Filters: jsonFilter(),
	})
	if err != nil {
		return "", fmt.Errorf("无法选择导出位置：%w", err)
	}
	return path, nil
}

func (Native) Open(path string) error { return mygo.Shell.OpenPath(path) }

func (Native) Reveal(path string) error { return mygo.Shell.RevealItem(path) }

func (Native) Copy(path string) error { return mygo.Clipboard.Write(transfer.TextData(path)) }

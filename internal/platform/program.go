package platform

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// CheckOpen follows symlinks for the risk check, but leaves the original
// path intact for the desktop. A macOS application bundle is a directory.
func CheckOpen(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, fmt.Errorf("无法检查文件：%w", err)
	}
	if program(runtime.GOOS, path, info.Mode()) {
		return true, nil
	}
	target, err := filepath.EvalSymlinks(path)
	if err != nil {
		return false, fmt.Errorf("无法确认链接目标：%w", err)
	}
	return program(runtime.GOOS, target, info.Mode()), nil
}

func program(system, path string, mode fs.FileMode) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimRight(path, " .")))
	if system == "darwin" && (ext == ".app" || ext == ".workflow" || ext == ".scptd") {
		return true
	}
	if mode.IsDir() {
		return false
	}
	if system == "windows" {
		switch ext {
		case ".exe", ".bat", ".cmd", ".ps1", ".psm1", ".msi", ".msp", ".com", ".scr", ".lnk", ".vbs", ".vbe", ".js", ".jse", ".wsf", ".wsh", ".hta", ".pif", ".cpl", ".msc", ".reg", ".url":
			return true
		}
	} else if mode.IsRegular() && mode.Perm()&0111 != 0 {
		return true
	}
	switch ext {
	case ".command", ".sh", ".bash", ".zsh", ".fish", ".ksh", ".csh", ".ps1", ".scpt", ".applescript", ".pkg", ".mpkg", ".jar", ".py", ".rb", ".pl", ".run", ".tool":
		return true
	}
	return false
}

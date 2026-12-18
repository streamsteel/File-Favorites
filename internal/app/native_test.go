package app

import (
	"os"
	"slices"
	"testing"

	"github.com/streamsteel/File-Favorites/internal/platform"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/apptest"
)

// Keep the real adapter wired into the view with an in-process desktop.
// Even an unexpected platform call in a view test cannot launch a real app.
func TestMain(m *testing.M) {
	os.Exit(apptest.Run(m))
}

func TestNativePickerThroughView(t *testing.T) {
	apptest.Reset()
	p := testConfig(t)
	folder := t.TempDir()
	first := testFile(t, folder, "原始报告.txt")
	second := testFile(t, folder, "预算.ods")
	s := launch(t, New())

	apptest.AnswerOpen([]string{first, second})
	s.click("添加")
	s.click("添加文件")
	apptest.AnswerOpen([]string{folder})
	s.click("添加")
	s.click("添加文件夹")
	s.want("3 项", "原始报告.txt", "预算.ods")
	dialogs := apptest.Dialogs()
	if len(dialogs) != 2 || dialogs[0].Open == nil || dialogs[1].Open == nil || !dialogs[0].Open.Multiple || dialogs[0].Open.Directory || !dialogs[1].Open.Directory {
		t.Fatalf("wrong picker options: %+v", dialogs)
	}
	got := readConfig(t, p)
	if len(got.Items) != 3 || got.Items[0].Path != first || got.Items[1].Path != second || got.Items[2].Path != folder || !got.Items[2].IsDir {
		t.Fatalf("lost picker paths: %+v", got.Items)
	}
	restarted := launch(t, New())
	restarted.right("预算.ods")
	restarted.click(platform.RevealLabel())
	if !slices.Equal(apptest.Revealed(), []string{second}) {
		t.Fatalf("reveal: %v", apptest.Revealed())
	}
	restarted.right("原始报告.txt")
	restarted.click("复制绝对路径")
	if got := mygo.Clipboard.ReadText(); got != first {
		t.Fatalf("copied %q", got)
	}
	if len(apptest.Trashed()) != 0 || len(apptest.Launches()) != 0 {
		t.Fatal("unexpected desktop effect")
	}
}

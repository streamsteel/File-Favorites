// Copyright (C) 2026 streamsteel
// SPDX-License-Identifier: GPL-3.0-only

package main

import (
	"log"

	"github.com/streamsteel/File-Favorites/internal/app"
	_ "github.com/streamsteel/File-Favorites/locales"

	"github.com/egoist/mygo"
)

func main() {
	mygo.App.SetName("File Favorites")
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	a := app.New()
	mygo.App.OnSecondInstance(func([]string, string) { a.ShowMain() })
	mygo.App.WhenReady(a.Start)
	if err := mygo.App.Run(); err != nil {
		log.Fatal("应用启动失败：", err)
	}
}

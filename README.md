# File Favorites

English · [简体中文](https://github.com/streamsteel/File-Favorites/blob/main/README.zh-CN.md) · [Download](https://github.com/streamsteel/File-Favorites/releases/latest)

[![Build](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml/badge.svg?branch=main)](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml)
[![License](https://img.shields.io/badge/license-GPL--3.0--only-blue)](LICENSE)

File Favorites is a native file and app launcher for **Windows x64** and **Apple silicon Macs**. Hover over the star at the edge of your screen, then click a file, folder, or app to open it. Double-click the star to search or organize your favorites.

Built with Go and MyGo, it stores paths locally in JSON. No account, uploads, or background disk scans. Removing a favorite leaves the original file untouched.

[![Hover over the star, toggle the panel with a shortcut, and search for config.json](https://raw.githubusercontent.com/streamsteel/File-Favorites/main/docs/media/File-Favorites.webp)](https://github.com/streamsteel/File-Favorites/raw/refs/heads/main/docs/media/File-Favorites.mp4)

[▶ Watch the 24-second demo with sound](https://github.com/streamsteel/File-Favorites/raw/refs/heads/main/docs/media/File-Favorites.mp4) · MP4 · Simplified Chinese interface and captions

## Download and install

Open the [latest release](https://github.com/streamsteel/File-Favorites/releases/latest) and download the package for your platform under **Assets**.

| Platform | Package | Installation |
| --- | --- | --- |
| Windows x64 | `file-favorites-setup-*-amd64.exe` | Run the installer. |
| Windows x64, portable | `file-favorites-*-windows-amd64.zip` | Extract the entire archive and run `File Favorites.exe`. |
| macOS, Apple silicon | `file-favorites-*-arm64.dmg` | Open the disk image and drag the app to Applications. |

For the latest build from `main`, sign in to GitHub, open a successful [Build run](https://github.com/streamsteel/File-Favorites/actions/workflows/build.yml?query=branch%3Amain), and download `File-Favorites-<commit SHA>` under **Artifacts**. Extract it to find the packages listed above.

Check your download against `SHA256SUMS` from the same build. The macOS app uses an ad hoc signature and has not been notarized. The Windows packages have no publisher signature.

## Getting started

The app's interface is in Simplified Chinese.

1. Drag files or folders into the main window. You can also click **添加** (Add) to select an item or paste an absolute path.
2. Click **新建分组** (New group) in the lower left, then drag cards into the group. Right-click a card to change its display name, add a note, or locate a file that has moved.
3. Drag the star to a screen edge. By default, it docks halfway offscreen. Hover to show the panel and click a favorite to open it. Apps and scripts require confirmation.
4. Open **设置** (Settings) to change the star's appearance, theme, startup behavior, or shortcut. By default, closing the main window keeps the app running. To quit, right-click the star in the Windows notification area or macOS menu bar and choose **退出** (Quit).

| Action | Windows | macOS |
| --- | --- | --- |
| Show or hide the panel | `Ctrl + Alt + F` | `⌘ + ⌥ + F` |
| Show the main window | Double-click the star | Double-click the star |
| Open the selected favorite | `Enter` | `Return` |

The app stores `favorites.json` and `settings.json` in your user configuration directory, even with the portable version. Exported favorites include paths and notes, so review the file before sharing it.

The [user guide](https://github.com/streamsteel/File-Favorites/blob/main/docs/USAGE.md) (in Chinese) covers multiple displays, paging through groups, fixing broken paths, and importing and exporting favorites.

## Run from source

Use Go 1.27.3 or later. The project pins [MyGo v1.0.0-beta.14](https://github.com/egoist/mygo/tree/v1.0.0-beta.14) in `go.mod`. Go downloads dependencies on the first build.

```sh
git clone https://github.com/streamsteel/File-Favorites.git
cd File-Favorites
go run .
```

Use an [isolated configuration](https://github.com/streamsteel/File-Favorites/blob/main/docs/USAGE.md#使用隔离配置开发) for development. To run the full checks and build both platforms on macOS, install the Xcode Command Line Tools and make sure NSIS's `makensis` is on your `PATH`.

```sh
bash scripts/check.sh
bash scripts/package.sh
```

Packages and checksums go to `build/packages/`. On Windows, run `go test ./...` and `go tool mygo build -platform windows/amd64`. The [build and testing notes](https://github.com/streamsteel/File-Favorites/blob/main/docs/EXECPLAN.md) (in Chinese) include the manual test checklist.

## Automated builds and releases

The [Build workflow](https://github.com/streamsteel/File-Favorites/blob/main/.github/workflows/build.yml) runs macOS checks and Windows tests on branch pushes, pull requests to `main`, and manual runs. The macOS job builds both installers, the portable Windows ZIP, a source archive, and SHA-256 checksums. GitHub retains the artifacts for 30 days.

Pushing a `vX.Y.Z` tag that matches the version in `mygo.json` publishes a GitHub Release after both jobs pass. Branch pushes only produce build artifacts.

## License

Copyright © 2026 streamsteel. File Favorites is licensed under the [GNU General Public License, version 3 only](LICENSE) (`GPL-3.0-only`). See [third-party notices](THIRD_PARTY_NOTICES.txt) for component copyrights and licenses.

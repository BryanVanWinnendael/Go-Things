# Go Board

<p align="left"><img src="resources/icon.png" width="88" alt="Go Board icon"></p>

A local-first kanban board. Plan work in lanes of cards, and keep a separate set
of boards for every workspace. No account, no cloud.

## Features

- Boards with lanes and cards; drag cards between lanes and drag lanes to reorder them
- Workspaces, each with its own boards and its own look
- Labels, due dates (overdue ones turn red), descriptions and checklists on cards
- Card limits per lane: the count turns amber at the limit and red past it
- Filter the board by text or by label
- Command palette for jumping to any board, workspace or action
- Backup and restore of everything as one JSON file
- Customise the theme and look: Dark, Light, System and extra palettes, or your own themes with tinted window chrome, a workspace colour and a gradient background; window material is per workspace

## Screenshots

| Screen | Night | Day |
|---|---|---|
| Board | <img src="resources/preview1.png" width="380" alt="Board, dark"> | <img src="resources/preview-light1.png" width="380" alt="Board, light"> |
| Card details | <img src="resources/preview2.png" width="380" alt="Card details, dark"> | <img src="resources/preview-light2.png" width="380" alt="Card details, light"> |
| Another workspace | <img src="resources/preview3.png" width="380" alt="Studio workspace, dark"> | <img src="resources/preview-light3.png" width="380" alt="Studio workspace, light"> |

## Build and run

From this folder, with Go 1.27+ on Windows:

```powershell
go run github.com/egoist/mygo/cmd/mygo build -platform windows/amd64
.\build\windows-amd64\go-board.exe
```

`..\build.ps1` builds every suite app at once. Use `gofmt -w .`,
`go vet ./...` and `go test ./...` for the usual checks.

## Where data lives

Go Board keeps its workspaces and boards in `%APPDATA%\Go Board\goboard.json`.
The app rewrites that file when you make a change; deleting it starts you with
the built-in sample boards.

## Shortcuts

| Keys | Action |
|---|---|
| `Ctrl+Space` | Command palette |
| `Ctrl+N` | New card in the first lane |
| `Ctrl+B` | New board |
| `Ctrl+Shift+N` | New workspace |
| `Ctrl+F` | Filter cards |
| `Ctrl+1` / `Ctrl+2` | Board / Workspaces |
| `Ctrl+S` | Show or hide the sidebar |
| `Ctrl+T` or `Ctrl+,` | Settings |
| `Esc` | Close the card or lane composer |

## Layout

`main` in `mygo.json` points at `cmd/go-board`. UI and app state live in
`internal/app`; the data model, move helpers and store live in `internal/core`.
See [../STRUCTURE.md](../STRUCTURE.md).

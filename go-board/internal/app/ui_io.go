package app

import (
	"encoding/json"
	"errors"
	"os"

	"go-board/internal/core"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// settingsData is the backup home: one JSON file carries every workspace,
// board, theme and setting.
func (a *app) settingsData(c *ui.Context) {
	p := a.palette
	a.settingsSection(c, "Backup", "Save a copy of every workspace, board, theme and setting, or restore one.")
	ui.Row(c).FillWidth().Gap(9).Children(func() {
		if a.accentButton(c, "Export backup…", "download").Clicked() {
			a.exportBackupFile(c)
		}
		if a.plainButton(c, "Restore backup…", "upload").Clicked() {
			a.importBackupFile(c)
		}
	})
	ui.Row(c).FillWidth().Padding(9, 11).Gap(8).Radius(10).
		Background(p.Field).Border(1, p.Border).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icon("file", 14)).Size(14, 14).TextColor(p.Muted)
		ui.Text(c, "Restoring replaces everything in Go Board with the backup. Export first if you want to keep what you have.").
			FontSize(10.5).TextColor(p.Muted).Grow(1).Wrap()
	})
}

// parseBackup reads a Go Board backup and repairs it the way the store
// repairs its own file.
func parseBackup(b []byte) (core.Data, error) {
	var d core.Data
	if err := json.Unmarshal(b, &d); err != nil {
		return d, errors.New("this file is not a Go Board backup")
	}
	if len(d.Workspaces) == 0 {
		return d, errors.New("this backup has no workspaces")
	}
	core.Normalize(&d)
	return d, nil
}

func (a *app) importBackupFile(c *ui.Context) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      a.settingsWin,
		Title:       "Restore a Go Board backup",
		ButtonLabel: "Restore",
		Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil || len(paths) == 0 {
		return
	}
	b, err := os.ReadFile(paths[0])
	if err != nil {
		a.toast(c, "Restore failed", err.Error(), "error")
		return
	}
	a.restoreBackup(c, b)
}

// restoreBackup is also what tests call, without the file dialog.
func (a *app) restoreBackup(c *ui.Context, b []byte) {
	d, err := parseBackup(b)
	if err != nil {
		a.toast(c, "Restore failed", err.Error(), "error")
		return
	}
	a.openConfirm("Replace all data?", "The backup restores every workspace, board, theme and setting. Your current data will be replaced.", func() {
		a.data = d
		a.themeKey = ""
		a.page = "board"
		a.resetBoardState()
		a.applyWindowMaterials()
		a.save()
		a.refreshWindows()
		if c != nil {
			a.toast(c, "Backup restored", "Your Go Board data was restored.", "success")
		}
	})
}

func (a *app) exportBackupFile(c *ui.Context) {
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      a.settingsWin,
		Title:       "Export a Go Board backup",
		DefaultPath: "go-board-backup.json",
		ButtonLabel: "Export",
		Filters:     []mygo.FileFilter{{Name: "JSON", Extensions: []string{"json"}}},
	})
	if err != nil || path == "" {
		return
	}
	if err := os.WriteFile(path, []byte(a.exportJSON()), 0o600); err != nil {
		a.toast(c, "Export failed", err.Error(), "error")
		return
	}
	a.toast(c, "Backup exported", "Your workspaces, boards and settings were saved.", "success")
}

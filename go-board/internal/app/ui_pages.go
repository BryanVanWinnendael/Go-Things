package app

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *app) workspacesPage(c *ui.Context) {
	p := a.palette
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Padding(22, 24, 28, 24).Gap(12).MaxWidth(1000).Children(func() {
			ui.Text(c, "Each workspace keeps its own boards and its own look. Switching workspaces switches both.").
				FontSize(10.8).TextColor(p.Muted).Wrap()
			for i := range a.data.Workspaces {
				ws := &a.data.Workspaces[i]
				active := ws.ID == a.data.ActiveWorkspace
				card := a.card(c).FillWidth().Key("workspace:" + ws.ID).
					Transition(ui.ElementTransition{
						Duration: 160 * time.Millisecond,
						Colors:   true,
						Enter:    &ui.Motion{Collapse: true, Opacity: 0},
						Exit:     &ui.Motion{Collapse: true, Opacity: 0},
					})
				if active {
					card.BorderColor(p.Accent.Alpha(0.28))
				}
				card.Children(func() {
					ui.Row(c).FillWidth().Height(74).Padding(0, 16).Gap(12).AlignItems(ui.Center).Children(func() {
						ui.Box(c).Size(38, 38).Radius(10).Background(p.Accent.Alpha(0.14)).Center().Children(func() {
							ui.Text(c, firstLetter(ws.Name)).FontSize(15).FontWeight(750).TextColor(p.Accent)
						})
						ui.Column(c).Gap(1).Grow(1).MinWidth(0).Children(func() {
							ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
								ui.Text(c, ws.Name).FontSize(13).FontWeight(650).SingleLine()
								if active {
									a.badge(c, "active", p.Good)
								}
							})
							ui.Text(c, plural(len(ws.Boards), "board", "boards")+" · "+plural(countCards(ws), "card", "cards")).
								FontSize(9.8).TextColor(p.Muted).SingleLine()
						})
						if !active {
							if a.plainButton(c, "Open", "").Clicked() {
								a.switchWorkspace(ws.ID)
							}
						}
						if a.iconButton(c, "edit", "Rename workspace", 30).Clicked() {
							a.modal = "rename_workspace"
							a.modalTarget = ws.ID
							a.input1 = ws.Name
							a.modalError = ""
						}
						if len(a.data.Workspaces) > 1 {
							if a.iconButton(c, "trash", "Delete workspace", 30).Clicked() {
								id, name := ws.ID, ws.Name
								a.openConfirm("Delete workspace?", "“"+name+"” and everything inside it will be removed.", func() {
									a.deleteWorkspace(id)
								})
							}
						}
					})
				})
			}
		})
	})
}

func (a *app) settingsSection(c *ui.Context, title, subtitle string) {
	p := a.palette
	ui.Column(c).Gap(3).Margin(10, 0, 0, 0).Children(func() {
		ui.Text(c, title).FontSize(13).FontWeight(680)
		if subtitle != "" {
			ui.Text(c, subtitle).FontSize(10.5).TextColor(p.Muted).Wrap()
		}
	})
}

func (a *app) newThemeCard(c *ui.Context) {
	p := a.palette
	b := ui.ButtonBase(c).Key("theme:new").Column().Height(94).Padding(10).Radius(11).Gap(7).Label("New custom theme").
		Bind(&a.themePickerCardRef)
	b.Background(p.Field)
	b.Border(1, p.Border)
	if b.Hovered() {
		b.Border(1, p.Text.Alpha(0.16))
	}
	b.Children(func() {
		ui.Box(c).FillWidth().Height(44).Radius(7).Center().Background(p.Bg.Alpha(0.35)).
			Border(1, p.Border).Children(func() {
			ui.Icon(c, icon("plus", 18)).Size(18, 18).TextColor(p.Accent)
		})
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "New custom theme").FontSize(10.8).FontWeight(600).Grow(1).SingleLine().Ellipsis("New custom theme")
			ui.Text(c, "gradient").FontSize(8.5).TextColor(p.Muted)
		})
	})
	if b.Clicked() {
		a.openThemePicker(nil, "card")
	}
}

func (a *app) themeCard(c *ui.Context, id, name string, display palette) {
	p := a.palette
	if display.Accent.A == 0 {
		if accent, ok := presetAccents[id]; ok {
			display.Accent = accentColor(accent)
		} else {
			display.Accent = p.Accent
		}
	}
	selected := a.data.Settings.Theme == id || (a.data.Settings.Theme == "" && id == "system")
	b := ui.ButtonBase(c).Key("theme:" + id).Column().Height(94).Padding(10).Radius(11).Gap(7).Label(name)
	b.Background(p.Field)
	b.Border(1, func() ui.Color {
		if selected {
			return p.Accent
		}
		return p.Border
	}())
	if b.Hovered() && !selected {
		b.Border(1, p.Text.Alpha(0.16))
	}
	b.Children(func() {
		ui.Row(c).FillWidth().Gap(5).Children(func() {
			art := ui.Box(c).Grow(1).Height(44).Radius(7).Clip().Border(1, p.Border).Background(display.Bg)
			if display.HasGradient {
				art.Draw(func(pt *ui.Painter, r ui.Rect) {
					paintChromeGradient(pt, r, display, 1)
				})
			}
			art.Children(func() {
				ui.Box(c).Margin(5).WidthPercent(42).HeightPercent(70).Radius(5).Background(display.Panel)
			})
			ui.Column(c).Width(44).Gap(4).Children(func() {
				ui.Box(c).FillWidth().Height(18).Radius(4).Background(display.Field)
				ui.Box(c).FillWidth().Height(18).Radius(4).Background(display.Accent)
			})
		})
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, name).FontSize(10.8).FontWeight(600).Grow(1).SingleLine().Ellipsis(name)
			if selected {
				ui.Icon(c, icon("check", 12)).Size(12, 12).TextColor(p.Accent)
			} else {
				note := map[bool]string{true: "dark", false: "light"}[display.Dark]
				if display.HasGradient {
					note = "gradient"
				} else if strings.HasPrefix(id, "theme_") {
					note = "custom"
				}
				ui.Text(c, note).FontSize(8.5).TextColor(p.Muted)
			}
		})
	})
	if b.RightClicked() && id != "system" {
		custom := customThemeByID(a.data.CustomThemes, id)
		items := []contextMenuItem{}
		if custom != nil {
			ct := custom
			items = append(items, menuAction("Edit", "palette", func() {
				a.openThemePicker(ct, "edit")
			}), menuSeparator())
		}
		items = append(items, menuAction("Duplicate", "copy", func() {
			a.copyTheme(id)
		}))
		if custom != nil {
			name := custom.Name
			items = append(items, menuSeparator(), menuDanger("Delete", "trash", func() {
				a.openConfirm("Delete theme?", "“"+name+"” will be removed. Your workspaces and boards stay untouched.", func() {
					a.deleteCustomTheme(id)
				})
			}))
		}
		a.openContextMenuAtToken(2, b, items)
	}
	if b.Clicked() {
		a.setTheme(id)
	}
}

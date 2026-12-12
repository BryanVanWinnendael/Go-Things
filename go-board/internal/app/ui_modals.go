package app

import (
	"fmt"
	"go-board/internal/core"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

func (a *app) modals(c *ui.Context) {
	// Drive the dialog's open animation from the window root every frame so it
	// plays even though MyGo lays overlays out after its transition pass.
	target := float32(0)
	if a.modal != "" {
		target = 1
	}
	a.dialogAnim = c.Root().Animate("dialog", target, 140*time.Millisecond)
	switch a.modal {
	case "new_workspace":
		a.nameModal(c, "New workspace", "Workspace name", "Create workspace", func(name string) {
			a.newWorkspace(name)
		})
	case "rename_workspace":
		a.renameWorkspaceModal(c)
	case "new_board":
		a.nameModal(c, "New board", "Board name", "Create board", func(name string) {
			a.newBoard(name)
		})
	case "rename_board":
		a.renameBoardModal(c)
	case "rename_lane":
		a.renameLaneModal(c)
	case "lane_limit":
		a.laneLimitModal(c)
	case "card":
		a.cardModal(c)
	case "confirm":
		a.confirmModal(c)
	case "palette":
		a.paletteModal(c)
	}
}

func (a *app) dialog(c *ui.Context, title string, width float32, fn func()) {
	p := a.palette
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(p.Overlay).Opacity(a.dialogAnim)
		panel.Width(width).MaxWidthPercent(94).Background(p.Panel).Radius(16).Border(1, p.Border).
			Padding(20).Gap(14).Shadow(0, 22, 60, 0, p.Shadow).
			Opacity(a.dialogAnim).Translate(0, (1-a.dialogAnim)*-8)
		panel.Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Text(c, title).FontSize(16).FontWeight(700).Grow(1)
				if a.iconButton(c, "x", "Close", 28).Clicked() {
					a.modal = ""
					a.modalError = ""
					a.modalInfo = ""
				}
			})
			if a.modalError != "" {
				ui.Row(c).FillWidth().Padding(10, 12).Gap(8).Radius(9).Background(p.Bad.Alpha(0.10)).
					Border(1, p.Bad.Alpha(0.18)).Children(func() {
					ui.Icon(c, icon("alert", 14)).Size(14, 14).TextColor(p.Bad)
					ui.Text(c, a.modalError).FontSize(10.8).TextColor(p.Text).Grow(1).Wrap()
				})
			}
			fn()
		})
	})
	if !open {
		a.modal = ""
		a.modalError = ""
		a.modalInfo = ""
	}
}

func (a *app) modalInput(c *ui.Context, label, placeholder string, ptr *string, password bool) ui.Element {
	p := a.palette
	var in ui.Element
	ui.Column(c).FillWidth().Gap(5).Children(func() {
		ui.Text(c, label).FontSize(10.5).FontWeight(600).TextColor(p.Muted)
		if password {
			in = a.secretInput(c, ptr)
		} else {
			in = a.textInput(c, ptr)
		}
		in.Placeholder(placeholder).Height(34).FillWidth().FontSize(12).Label(label)
	})
	return in
}

func (a *app) nameModal(c *ui.Context, title, label, action string, done func(string)) {
	a.dialog(c, title, 420, func() {
		in := a.modalInput(c, label, "Give it a name", &a.input1, false).AutoFocus()
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Spacer(c).Grow(1)
			if a.plainButton(c, "Cancel", "").Clicked() {
				a.modal = ""
			}
			if a.accentButton(c, action, "plus").Clicked() || in.Submitted() {
				if strings.TrimSpace(a.input1) == "" {
					a.modalError = "Enter a name first."
					return
				}
				done(a.input1)
			}
		})
	})
}

func firstLetter(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "W"
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0]))
}

func (a *app) renameWorkspaceModal(c *ui.Context) {
	w := a.data.Workspace(a.modalTarget)
	if w == nil {
		a.modal = ""
		return
	}
	a.dialog(c, "Rename workspace", 420, func() {
		in := a.modalInput(c, "Workspace name", "Workspace name", &a.input1, false).AutoFocus()
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Spacer(c).Grow(1)
			if a.plainButton(c, "Cancel", "").Clicked() {
				a.modal = ""
			}
			if a.accentButton(c, "Save", "check").Clicked() || in.Submitted() {
				if strings.TrimSpace(a.input1) == "" {
					a.modalError = "The name cannot be empty."
					return
				}
				w.Name = strings.TrimSpace(a.input1)
				a.modal = ""
				a.save()
			}
		})
	})
}

func (a *app) renameBoardModal(c *ui.Context) {
	b := a.ws().Board(a.modalTarget)
	if b == nil {
		a.modal = ""
		return
	}
	a.renameModal(c, "Rename board", "Board name", func(name string) { b.Name = name })
}

func (a *app) renameLaneModal(c *ui.Context) {
	bd := a.board()
	if bd == nil || bd.Column(a.modalTarget) == nil {
		a.modal = ""
		return
	}
	col := bd.Column(a.modalTarget)
	a.renameModal(c, "Rename lane", "Lane name", func(name string) { col.Name = name })
}

// renameModal edits a.input1 and hands the trimmed name to set.
func (a *app) renameModal(c *ui.Context, title, label string, set func(string)) {
	a.dialog(c, title, 420, func() {
		in := a.modalInput(c, label, label, &a.input1, false).AutoFocus()
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Spacer(c).Grow(1)
			if a.plainButton(c, "Cancel", "").Clicked() {
				a.modal = ""
			}
			if a.accentButton(c, "Save", "check").Clicked() || in.Submitted() {
				if strings.TrimSpace(a.input1) == "" {
					a.modalError = "The name cannot be empty."
					return
				}
				set(strings.TrimSpace(a.input1))
				a.modal = ""
				a.save()
			}
		})
	})
}

func (a *app) laneLimitModal(c *ui.Context) {
	p := a.palette
	bd := a.board()
	if bd == nil || bd.Column(a.modalTarget) == nil {
		a.modal = ""
		return
	}
	col := bd.Column(a.modalTarget)
	a.dialog(c, "Card limit for "+col.Name, 420, func() {
		ui.Text(c, "A limit keeps a lane from filling up. The count turns amber at the limit and red past it. Leave it empty for no limit.").
			FontSize(11).TextColor(p.Muted).Wrap()
		in := a.modalInput(c, "Most cards", "No limit", &a.input1, false).AutoFocus()
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Spacer(c).Grow(1)
			if a.plainButton(c, "Cancel", "").Clicked() {
				a.modal = ""
			}
			if a.accentButton(c, "Save", "check").Clicked() || in.Submitted() {
				s := strings.TrimSpace(a.input1)
				n := 0
				if s != "" {
					v, err := strconv.Atoi(s)
					if err != nil || v < 0 {
						a.modalError = "Enter a whole number, or leave it empty."
						return
					}
					n = v
				}
				col.Limit = n
				a.modal = ""
				a.save()
			}
		})
	})
}

// cardModal edits a card in place: every field is bound to the card itself,
// so there is nothing to lose by closing it. The due date is the one field
// typed as text; it only reaches the card once it reads as a date.
func (a *app) cardModal(c *ui.Context) {
	p := a.palette
	bd := a.board()
	if bd == nil {
		a.modal = ""
		return
	}
	card, col := bd.Find(a.modalTarget)
	if card == nil {
		a.modal = ""
		return
	}
	changed := false
	a.dialog(c, "Card", 560, func() {
		field := func(label string, body func()) {
			ui.Column(c).FillWidth().Gap(5).Children(func() {
				ui.Text(c, label).FontSize(10.5).FontWeight(600).TextColor(p.Muted)
				body()
			})
		}
		field("Title", func() {
			if a.textInput(c, &card.Title).Placeholder("Card title").Height(34).FillWidth().FontSize(12.5).Label("Title").Changed() {
				changed = true
			}
		})
		field("Description", func() {
			if ui.TextArea(c, &card.Description).Lines(3, 10).FillWidth().FontSize(12).Placeholder("Add more detail").Label("Description").Changed() {
				changed = true
			}
		})

		ui.Row(c).FillWidth().Gap(12).Children(func() {
			ui.Column(c).Grow(1).Basis(0).Gap(5).Children(func() {
				ui.Text(c, "Lane").FontSize(10.5).FontWeight(600).TextColor(p.Muted)
				names := make([]string, len(bd.Columns))
				for i := range bd.Columns {
					names[i] = bd.Columns[i].Name
				}
				current := col.Name
				sel := ui.Select(c, &current, names).FillWidth().Height(32).Label("Lane")
				if sel.Changed() {
					for i := range bd.Columns {
						if bd.Columns[i].Name == current && bd.Columns[i].ID != col.ID {
							a.moveCard(card.ID, bd.Columns[i].ID, "")
							break
						}
					}
				}
			})
			ui.Column(c).Grow(1).Basis(0).Gap(5).Children(func() {
				ui.Text(c, "Due date").FontSize(10.5).FontWeight(600).TextColor(p.Muted)
				in := a.textInput(c, &a.input2).Placeholder("YYYY-MM-DD").Height(32).FillWidth().FontSize(12).Label("Due date")
				if in.Changed() {
					s := strings.TrimSpace(a.input2)
					if s == "" {
						card.Due = ""
						changed = true
					} else if _, err := time.Parse("2006-01-02", s); err == nil {
						card.Due = s
						changed = true
					}
				}
			})
		})
		if s := strings.TrimSpace(a.input2); s != "" && s != card.Due {
			ui.Text(c, "Write the due date as YYYY-MM-DD, for example "+a.now().Format("2006-01-02")+".").FontSize(10).TextColor(p.Warn)
		}

		field("Label", func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				for _, key := range append([]string{""}, core.LabelColors...) {
					k := key
					on := card.Label == k
					sw := ui.ButtonBase(c).Key("label:"+k).Size(28, 28).Radius(8).Center().
						Label(labelName(k)).Tooltip(labelName(k)).Border(1, p.Border).
						Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true})
					if on {
						sw.Border(2, p.Text)
					} else if sw.Hovered() {
						sw.Background(p.Hover)
					}
					sw.Children(func() {
						if k == "" {
							ui.Icon(c, icon("x", 12)).Size(12, 12).TextColor(p.Muted)
						} else {
							ui.Box(c).Size(16, 16).Radius(5).Background(labelColor(k))
						}
					})
					if sw.Clicked() {
						card.Label = k
						changed = true
					}
				}
			})
		})

		done, total := card.ChecklistProgress()
		label := "Checklist"
		if total > 0 {
			label = fmt.Sprintf("Checklist · %d/%d", done, total)
		}
		field(label, func() {
			remove := -1
			for i := range card.Checklist {
				ch := &card.Checklist[i]
				ui.Row(c).Key("check:" + ch.ID).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					if ui.Checkbox(c, &ch.Done, ch.Text).Grow(1).Changed() {
						changed = true
					}
					if a.iconButton(c, "x", "Remove item", 24).Clicked() {
						remove = i
					}
				})
			}
			if remove >= 0 {
				card.Checklist = append(card.Checklist[:remove:remove], card.Checklist[remove+1:]...)
				changed = true
			}
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				in := a.textInput(c, &a.checkDraft).Placeholder("Add an item").Height(30).Grow(1).FontSize(11.5).Label("New checklist item")
				add := a.plainButton(c, "Add", "plus").Height(30)
				if (add.Clicked() || in.Submitted()) && strings.TrimSpace(a.checkDraft) != "" {
					card.Checklist = append(card.Checklist, core.Check{ID: core.NewID("chk"), Text: strings.TrimSpace(a.checkDraft)})
					a.checkDraft = ""
					in.Focus()
					changed = true
				}
			})
		})

		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			id, title := card.ID, card.Title
			if a.dangerButton(c, "Delete", "trash").Clicked() {
				a.openConfirm("Delete card?", "“"+title+"” will be removed.", func() { a.deleteCard(id) })
			}
			if card.CreatedAt != "" {
				ui.Text(c, "Created "+shortDate(card.CreatedAt, a.now())).FontSize(10).TextColor(p.Muted)
			}
			ui.Spacer(c).Grow(1)
			if a.accentButton(c, "Done", "check").Clicked() {
				a.modal = ""
			}
		})
	})
	if strings.TrimSpace(card.Title) == "" && a.modal != "card" {
		card.Title = "Untitled card"
		changed = true
	}
	if changed {
		a.save()
	}
}

func (a *app) confirmModal(c *ui.Context) {
	p := a.palette
	title := a.modalTitle
	if title == "" {
		title = "Are you sure?"
	}
	a.dialog(c, title, 430, func() {
		ui.Text(c, a.modalInfo).FontSize(11.2).TextColor(p.Muted).Wrap()
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			ui.Spacer(c).Grow(1)
			if a.plainButton(c, "Cancel", "").Clicked() {
				a.modal = ""
				a.confirm = nil
			}
			b := a.dangerButton(c, "Delete", "trash")
			if b.Clicked() {
				a.runConfirm()
			}
		})
	})
}

type command struct {
	label string
	hint  string
	ic    string
	run   func()
	id    string
}

func (a *app) paletteModal(c *ui.Context) {
	p := a.palette
	title := "Commands"
	if a.searchThemeMode {
		title = "Choose theme"
	}
	a.dialog(c, title, 560, func() {
		in := a.textInput(c, &a.search).Placeholder("Type a command…").Height(36).FillWidth().FontSize(12.5).AutoFocus().Label("Search commands")
		_ = in
		q := strings.ToLower(strings.TrimSpace(a.search))
		shown := 0
		ui.Scroll(c).MaxHeight(400).Grow(1).Children(func() {
			ui.Column(c).FillWidth().Gap(2).Children(func() {
				if a.searchThemeMode {
					// Back to the command list.
					if q == "" || strings.Contains("back", q) {
						shown++
						b := ui.ButtonBase(c).FillWidth().Height(38).Padding(0, 9).Radius(8).Gap(9).Label("Back")
						if b.Hovered() {
							b.Background(p.Field)
						}
						b.Children(func() {
							ui.Icon(c, icon("arrow-left", 15)).Size(15, 15).TextColor(p.Muted)
							ui.Text(c, "Back").FontSize(11.5).FontWeight(560).Grow(1)
							ui.Text(c, "Return to commands").FontSize(9.5).TextColor(p.Muted).MaxWidth(240).SingleLine()
						})
						if b.Clicked() {
							if a.themePreviewLast != "" {
								a.previewTheme(a.themePreviewBase)
								a.themePreviewLast = ""
							}
							a.searchThemeMode = false
							a.search = ""
						}
					}
					themes := []command{{"System", "Follow desktop light/dark", "palette", func() { a.setTheme("system") }, "system"}}
					for _, tp := range themePresets {
						themes = append(themes, command{tp.Name, "Built-in theme", "palette", func(id string) func() { return func() { a.setTheme(id) } }(tp.ID), tp.ID})
					}
					for i := range a.data.CustomThemes {
						ct := &a.data.CustomThemes[i]
						name := ct.Name
						if name == "" {
							name = "Custom theme"
						}
						themes = append(themes, command{name, "Custom theme", "palette", func(id string) func() { return func() { a.setTheme(id) } }(ct.ID), ct.ID})
					}
					for _, cm := range themes {
						if q != "" && !strings.Contains(strings.ToLower(cm.label), q) {
							continue
						}
						shown++
						b := ui.ButtonBase(c).FillWidth().Height(38).Padding(0, 9).Radius(8).Gap(9).Label(cm.label)
						if b.Hovered() || b.Focused() {
							b.Background(p.Field)
							if cm.id != "" && a.themePreviewLast != cm.id {
								a.themePreviewLast = cm.id
								a.previewTheme(cm.id)
							}
						}
						b.Children(func() {
							ui.Icon(c, icon(cm.ic, 15)).Size(15, 15).TextColor(p.Muted)
							ui.Text(c, cm.label).FontSize(11.5).FontWeight(560).Grow(1)
							ui.Text(c, cm.hint).FontSize(9.5).TextColor(p.Muted).MaxWidth(240).SingleLine()
						})
						if b.Clicked() {
							if cm.id != "" {
								a.setTheme(cm.id)
							}
							a.themePreviewLast = ""
							a.themePreviewBase = ""
							a.searchThemeMode = false
							a.modal = ""
							a.search = ""
							if cm.run != nil {
								cm.run()
							}
						}
					}
				} else {
					commands := []command{
						{"New card", "Add a card to the first lane", "plus", func() { a.newCard() }, ""},
						{"New board", "Start a board in this workspace", "kanban", func() { a.openNewBoard() }, ""},
						{"New lane", "Add a lane to this board", "lane", func() {
							a.page = "board"
							a.addingLane = true
							a.laneDraft = ""
						}, ""},
						{"New workspace", "A separate set of boards", "workspace", func() {
							a.modal = "new_workspace"
							a.input1 = ""
						}, ""},
						{"Filter cards", "Search this board", "search", func() {
							a.page = "board"
							a.focusFilter = true
						}, ""},
						{"Workspaces", "Switch or manage workspaces", "workspace", func() { a.setPage("workspaces") }, ""},
						{"Settings", "Appearance and data", "settings", func() { a.openSettings("appearance") }, ""},
						{"Switch theme", "Choose from available themes", "palette", func() {
							a.searchThemeMode = true
							a.search = ""
							a.themePreviewBase = a.data.Settings.Theme
							a.themePreviewLast = ""
						}, ""},
						{"Toggle light / dark", "Switch between dark and light", "palette", func() {
							if a.palette.Dark {
								a.setTheme("daylight")
							} else {
								a.setTheme("nocturne")
							}
						}, ""},
					}
					// Every board and workspace is a jump away.
					if w := a.ws(); w != nil {
						for i := range w.Boards {
							id := w.Boards[i].ID
							commands = append(commands, command{"Open " + w.Boards[i].Name, "Board · " + plural(w.Boards[i].CardCount(), "card", "cards"), "kanban", func() { a.openBoard(id) }, ""})
						}
					}
					for i := range a.data.Workspaces {
						ws := &a.data.Workspaces[i]
						if ws.ID == a.data.ActiveWorkspace {
							continue
						}
						id := ws.ID
						commands = append(commands, command{"Switch to " + ws.Name, "Workspace · " + plural(len(ws.Boards), "board", "boards"), "workspace", func() { a.switchWorkspace(id) }, ""})
					}
					for _, cm := range commands {
						if q != "" && !strings.Contains(strings.ToLower(cm.label+" "+cm.hint), q) {
							continue
						}
						shown++
						b := ui.ButtonBase(c).FillWidth().Height(38).Padding(0, 9).Radius(8).Gap(9).Label(cm.label)
						if b.Hovered() {
							b.Background(p.Field)
						}
						b.Children(func() {
							ui.Icon(c, icon(cm.ic, 15)).Size(15, 15).TextColor(p.Muted)
							ui.Text(c, cm.label).FontSize(11.5).FontWeight(560).Grow(1)
							ui.Text(c, cm.hint).FontSize(9.5).TextColor(p.Muted).MaxWidth(240).SingleLine()
						})
						if b.Clicked() {
							cm.run()
							// A command may open its own dialog; leave that one up.
							if !a.searchThemeMode {
								if a.modal == "palette" {
									a.modal = ""
								}
								a.search = ""
							}
						}
					}
				}
				if shown == 0 {
					ui.Text(c, "No commands match.").FontSize(11).TextColor(p.Muted).Padding(10)
				}
			})
		})
	})
	// Closing the palette without choosing a theme restores the previewed one.
	if a.modal != "palette" {
		if a.themePreviewLast != "" {
			a.previewTheme(a.themePreviewBase)
			a.themePreviewLast = ""
		}
		a.searchThemeMode = false
		a.search = ""
	}
}

// previewTheme applies a theme without saving, so the command palette can show
// each option live while it is hovered.
func (a *app) previewTheme(id string) {
	a.data.Settings.Theme = id
	a.themeKey = ""
	a.refreshWindows()
}

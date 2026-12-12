package app

import (
	"fmt"
	"go-board/internal/core"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	laneWidth = float32(288)
	cardGap   = float32(8)
)

// cardDrag and laneDrag are the values a drag carries. Each drop target takes
// one type: a lane takes cards, the lane strip takes lanes, a sidebar row
// takes boards. MyGo hands a drop to the innermost element taking its type.
type cardDrag struct{ ID string }
type laneDrag struct{ ID string }
type boardDrag struct{ ID string }

var (
	// Lanes ease sideways the same way, so reordering them reads as one
	// motion with the cards.
	laneTransition = ui.ElementTransition{
		Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond}},
		Position:  true,
	}
	// A card added from the composer grows into its lane; a deleted card
	// folds away instead of leaving a hole for a frame.
	cardTransition = ui.ElementTransition{
		Animation: &ui.Animation{Spring: ui.SpringOptions{Duration: 220 * time.Millisecond}},
		Position:  true,
		Enter:     &ui.Motion{Opacity: 0, Scale: 0.97, Collapse: true},
		Exit:      &ui.Motion{Opacity: 0, Collapse: true},
	}
)

// labelColor maps a label key to its color. Labels keep the same hues in every
// theme so a card means the same thing in light and dark.
func labelColor(key string) ui.Color {
	switch key {
	case "red":
		return ui.Hex("#e5534b")
	case "orange":
		return ui.Hex("#ec8a3a")
	case "yellow":
		return ui.Hex("#d9a92b")
	case "green":
		return ui.Hex("#3aa76d")
	case "teal":
		return ui.Hex("#2aa39f")
	case "blue":
		return ui.Hex("#4a8cf0")
	case "purple":
		return ui.Hex("#9670ec")
	case "pink":
		return ui.Hex("#df63a3")
	}
	return ui.Hex("#8b8f98")
}

func labelName(key string) string {
	if key == "" {
		return "None"
	}
	return strings.ToUpper(key[:1]) + key[1:]
}

// shortDate turns a stored YYYY-MM-DD into "12 Dec", adding the year only
// when it is not this year.
func shortDate(due string, now time.Time) string {
	d, err := time.Parse("2006-01-02", due)
	if err != nil {
		return due
	}
	if d.Year() == now.Year() {
		return d.Format("2 Jan")
	}
	return d.Format("2 Jan 2006")
}

// visible reports whether the card passes the board's text and label filter.
func (a *app) visible(card *core.Card) bool {
	if a.labelFilter != "" && card.Label != a.labelFilter {
		return false
	}
	return card.Matches(a.filter)
}

func (a *app) filtering() bool {
	return strings.TrimSpace(a.filter) != "" || a.labelFilter != ""
}

func (a *app) boardPage(c *ui.Context) {
	b := a.board()
	if b == nil {
		if a.emptyState(c, "kanban", "No board yet", "Boards hold lanes of cards. Create one to start planning.", "New board") {
			a.openNewBoard()
		}
		return
	}
	ui.Column(c).Grow(1).MinHeight(0).Children(func() {
		a.boardHeader(c, b)
		a.lanes(c, b)
	})
	// Escape closes whichever composer is open before anything else.
	if a.modal == "" && (a.composer != "" || a.addingLane) && c.Shortcut(0, ui.KeyEscape) {
		a.composer = ""
		a.addingLane = false
	}
}

func (a *app) boardHeader(c *ui.Context, b *core.Board) {
	p := a.palette
	ui.Row(c).FillWidth().Height(58).Shrink(0).Padding(0, 18, 0, 20).Gap(12).
		AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(p.Border).Children(func() {
		tint := labelColor(b.Color)
		ui.Box(c).Size(32, 32).Radius(9).Background(tint.Alpha(0.16)).Center().Children(func() {
			ui.Icon(c, icon("kanban", 16)).Size(16, 16).TextColor(tint)
		})
		ui.Column(c).Gap(1).MinWidth(0).Shrink(1).Children(func() {
			title := ui.Text(c, b.Name).FontSize(14.5).FontWeight(700).SingleLine().Ellipsis(b.Name)
			if title.DoubleClicked() {
				a.openRenameBoard(b.ID)
			}
			meta := a.ws().Name + " · " + plural(len(b.Columns), "lane", "lanes") + " · " + plural(b.CardCount(), "card", "cards")
			ui.Text(c, meta).FontSize(10.5).TextColor(p.Muted).SingleLine()
		})
		ui.Spacer(c).Grow(1)
		a.labelFilterChips(c, b)
		a.filterField(c)
	})
}

// labelFilterChips shows a dot for each label used on the board. Clicking one
// shows only its cards; clicking it again shows everything.
func (a *app) labelFilterChips(c *ui.Context, b *core.Board) {
	p := a.palette
	used := map[string]bool{}
	for _, col := range b.Columns {
		for _, card := range col.Cards {
			if card.Label != "" {
				used[card.Label] = true
			}
		}
	}
	if len(used) == 0 {
		return
	}
	ui.Row(c).Gap(3).AlignItems(ui.Center).Shrink(0).Children(func() {
		for _, key := range core.LabelColors {
			if !used[key] {
				continue
			}
			on := a.labelFilter == key
			col := labelColor(key)
			chip := ui.ButtonBase(c).Key("label-filter:"+key).Size(24, 24).Radius(99).Center().
				Label("Only " + labelName(key)).Tooltip("Only " + labelName(key) + " cards").
				Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true})
			if on {
				chip.Background(col.Alpha(0.18))
				chip.Border(1, col.Alpha(0.55))
			} else if chip.Hovered() {
				chip.Background(p.Hover)
			}
			chip.Children(func() {
				ui.Box(c).Size(10, 10).Radius(99).Background(col)
			})
			if chip.Clicked() {
				if on {
					a.labelFilter = ""
				} else {
					a.labelFilter = key
				}
			}
		}
	})
}

func (a *app) filterField(c *ui.Context) {
	p := a.palette
	ui.Row(c).Width(230).Height(32).Shrink(0).Padding(0, 4, 0, 10).Gap(6).Radius(9).
		Background(p.Field).Border(1, p.Border).AlignItems(ui.Center).Children(func() {
		ui.Icon(c, icon("search", 13)).Size(13, 13).TextColor(p.Muted)
		in := a.textInput(c, &a.filter).Placeholder("Filter cards  "+modLabel()+"+F").
			Grow(1).Height(28).FontSize(11.5).Background(ui.Transparent).Border(0, ui.Transparent).Label("Filter cards")
		if a.focusFilter {
			a.focusFilter = false
			in.Focus()
		}
		if a.filter != "" {
			if a.iconButton(c, "x", "Clear filter", 22).Clicked() {
				a.filter = ""
			}
		}
	})
}

// boardActions are the board's title-bar buttons.
func (a *app) boardActions(c *ui.Context) {
	b := a.board()
	if b == nil {
		return
	}
	if a.plainButton(c, "Add lane", "lane").Height(30).Clicked() {
		a.closePopovers()
		a.addingLane = true
		a.laneDraft = ""
	}
	more := a.iconButton(c, "more", "Board actions", 30)
	if more.Clicked() {
		a.openContextMenuAt(more, a.boardMenu(b))
	}
}

func (a *app) lanes(c *ui.Context, b *core.Board) {
	strip := ui.ScrollHorizontal(c).Key("lanes").Grow(1).MinHeight(0).FillWidth()
	strip.Children(func() {
		row := ui.Row(c).Padding(16, 18, 18, 18).Gap(12).AlignItems(ui.Stretch).FillHeight()
		row.Children(func() {
			// Moves are applied after the loop: changing b.Columns while the
			// lanes are built from it would skip or repeat a lane.
			var after func()
			for ci := range b.Columns {
				if fn := a.lane(c, b, &b.Columns[ci]); fn != nil {
					after = fn
				}
			}
			a.addLaneTile(c)
			if after != nil {
				after()
			}
		})
	})

	// Dropping a lane on the strip puts it before the lane whose middle is
	// right of the pointer.
	before, over := "", false
	if v, ok := ui.DragOver[laneDrag](strip); ok {
		before, over = a.laneInsertBefore(strip, b, v.ID), true
		a.laneDropBefore, a.laneDropOver = before, true
	} else {
		a.laneDropOver = false
	}
	if v, ok := ui.Drop[laneDrag](strip); ok {
		if !over {
			before = a.laneDropBefore
		}
		a.laneDropOver = false
		a.moveLane(v.ID, before)
	}
}

func (a *app) laneInsertBefore(strip ui.Element, b *core.Board, dragged string) string {
	px, _, ok := strip.PointerPosition()
	if !ok {
		return a.laneDropBefore
	}
	x := strip.Bounds().X + px
	for _, col := range b.Columns {
		if col.ID == dragged {
			continue
		}
		r, ok := a.laneRects[col.ID]
		if ok && x < r.X+r.W/2 {
			return col.ID
		}
	}
	return ""
}

func (a *app) cardInsertBefore(lane ui.Element, col *core.Column, dragged string) string {
	_, py, ok := lane.PointerPosition()
	if !ok {
		return a.cardDropBefore
	}
	y := lane.Bounds().Y + py
	for i := range col.Cards {
		card := &col.Cards[i]
		if card.ID == dragged || !a.visible(card) {
			continue
		}
		r, ok := a.cardRects[card.ID]
		if ok && y < r.Y+r.H/2 {
			return card.ID
		}
	}
	return ""
}

// lane draws one column. It returns the move a drop asks for, to run once
// every lane is built.
func (a *app) lane(c *ui.Context, b *core.Board, col *core.Column) func() {
	p := a.palette
	var pending func()
	laneEl := ui.Column(c).Key("lane:"+col.ID).Width(laneWidth).Shrink(0).FillHeight().MinHeight(0).
		Radius(14).Background(p.Field).Border(1, p.Border).Transition(laneTransition)

	dragOver := false
	if v, ok := ui.DragOver[cardDrag](laneEl); ok {
		dragOver = true
		a.cardDropLane = col.ID
		a.cardDropBefore = a.cardInsertBefore(laneEl, col, v.ID)
	} else if a.cardDropLane == col.ID {
		a.cardDropLane = ""
	}
	if v, ok := ui.Drop[cardDrag](laneEl); ok {
		before := a.cardDropBefore
		if a.cardDropLane != col.ID {
			before = a.cardInsertBefore(laneEl, col, v.ID)
		}
		a.cardDropLane = ""
		colID := col.ID
		pending = func() { a.moveCard(v.ID, colID, before) }
	}
	if dragOver {
		laneEl.BorderColor(p.Accent.Alpha(0.45))
	}
	if a.laneDropOver && a.laneDropBefore == col.ID {
		laneEl.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Fill(ui.Rect{X: r.X - 8, Y: r.Y + 6, W: 3, H: r.H - 12}, p.Accent, 2)
		})
	}

	laneEl.Children(func() {
		a.laneHeader(c, b, col)
		visibleCards := 0
		ui.Scroll(c).Key("lane-scroll:" + col.ID).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(2, 8, 6, 8).Gap(cardGap).Children(func() {
				for i := range col.Cards {
					card := &col.Cards[i]
					if !a.visible(card) {
						continue
					}
					visibleCards++
					a.cardTile(c, col, card, dragOver)
				}
				if dragOver && a.cardDropBefore == "" {
					// The end-of-lane slot: a short accent rule where the card
					// will land.
					ui.Box(c).Key("drop-end:" + col.ID).FillWidth().Height(3).Radius(2).Background(p.Accent).
						Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Enter: &ui.Motion{Opacity: 0}, Exit: &ui.Motion{Opacity: 0}})
				}
				if visibleCards == 0 && a.composer != col.ID && !dragOver {
					msg := "No cards"
					if a.filtering() {
						msg = "No matching cards"
					}
					ui.Text(c, msg).FontSize(11).TextColor(p.Muted).Padding(10, 6)
				}
				if a.composer == col.ID {
					a.cardComposer(c, col)
				}
			})
		})
		if a.composer != col.ID {
			ui.Row(c).FillWidth().Padding(4, 8, 8, 8).Shrink(0).Children(func() {
				add := a.ghostButton(c, "Add card", "plus").Key("add-card:" + col.ID).FillWidth()
				if add.Clicked() {
					a.closePopovers()
					a.composer = col.ID
					a.cardDraft = ""
					a.addingLane = false
				}
			})
		}
	})
	a.laneRects[col.ID] = laneEl.Bounds()
	return pending
}

func (a *app) laneHeader(c *ui.Context, b *core.Board, col *core.Column) {
	p := a.palette
	head := ui.Row(c).Key("lane-head:"+col.ID).FillWidth().Height(44).Shrink(0).Padding(0, 6, 0, 14).Gap(7).
		AlignItems(ui.Center).Label(col.Name).Drag(laneDrag{ID: col.ID})
	if head.RightClicked() {
		a.openContextMenuAt(head, a.laneMenu(b, col))
	}
	head.Children(func() {
		name := ui.Text(c, col.Name).FontSize(12.5).FontWeight(680).SingleLine().Ellipsis(col.Name).Shrink(1)
		if name.DoubleClicked() {
			a.openRenameLane(col.ID)
		}
		n := len(col.Cards)
		count := fmt.Sprintf("%d", n)
		tone := p.Muted
		bg := p.Panel
		if col.Limit > 0 {
			count = fmt.Sprintf("%d/%d", n, col.Limit)
			if n > col.Limit {
				tone = p.Bad
				bg = p.Bad.Alpha(0.12)
			} else if n == col.Limit {
				tone = p.Warn
				bg = p.Warn.Alpha(0.12)
			}
		}
		tip := ""
		if col.Limit > 0 {
			tip = fmt.Sprintf("Work in progress limit: %d", col.Limit)
		}
		pill := ui.Text(c, count).FontSize(10).FontWeight(650).TextColor(tone).Padding(2, 7).Radius(99).Background(bg)
		if tip != "" {
			pill.Tooltip(tip)
		}
		ui.Spacer(c).Grow(1)
		if a.iconButton(c, "plus", "Add card to "+col.Name, 26).Key("lane-add:" + col.ID).Clicked() {
			a.closePopovers()
			a.composer = col.ID
			a.cardDraft = ""
			a.addingLane = false
		}
		more := a.iconButton(c, "more", "Lane actions", 26).Key("lane-more:" + col.ID)
		if more.Clicked() {
			a.openContextMenuAt(more, a.laneMenu(b, col))
		}
	})
}

func (a *app) cardTile(c *ui.Context, col *core.Column, card *core.Card, laneDragOver bool) {
	p := a.palette
	now := a.now()
	tile := ui.ButtonBase(c).Key("card:"+card.ID).FillWidth().Padding(10, 12, 11, 12).Radius(10).
		Label(card.Title).Background(p.Panel).Border(1, p.Border).Transition(cardTransition).
		Drag(cardDrag{ID: card.ID})
	if tile.Hovered() {
		tile.BorderColor(p.Muted.Alpha(0.40))
	}
	if tile.Dragging() {
		tile.Opacity(0.35)
	}
	if a.focusCard == card.ID {
		tile.BorderColor(p.Accent.Alpha(0.65))
	}
	if laneDragOver && a.cardDropBefore == card.ID {
		tile.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			pt.Fill(ui.Rect{X: r.X + 2, Y: r.Y - cardGap/2 - 1.5, W: r.W - 4, H: 3}, p.Accent, 2)
		})
	}
	tile.Children(func() {
		ui.Column(c).Grow(1).Gap(7).MinWidth(0).Children(func() {
			if card.Label != "" {
				ui.Box(c).Size(34, 5).Radius(3).Background(labelColor(card.Label))
			}
			ui.Text(c, card.Title).FontSize(12.3).FontWeight(560).Wrap().FillWidth()
			done, total := card.ChecklistProgress()
			if card.Due != "" || total > 0 || card.Description != "" {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if card.Due != "" {
						tone, bg := p.Muted, p.Field
						if card.Overdue(now) {
							tone, bg = p.Bad, p.Bad.Alpha(0.12)
						}
						ui.Row(c).Height(20).PaddingX(6).Gap(4).Radius(6).Background(bg).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, icon("calendar", 11)).Size(11, 11).TextColor(tone)
							ui.Text(c, shortDate(card.Due, now)).FontSize(10).FontWeight(600).TextColor(tone)
						})
					}
					if total > 0 {
						tone, bg := p.Muted, p.Field
						if done == total {
							tone, bg = p.Good, p.Good.Alpha(0.12)
						}
						ui.Row(c).Height(20).PaddingX(6).Gap(4).Radius(6).Background(bg).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, icon("checklist", 11)).Size(11, 11).TextColor(tone)
							ui.Text(c, fmt.Sprintf("%d/%d", done, total)).FontSize(10).FontWeight(600).TextColor(tone)
						})
					}
					if card.Description != "" {
						ui.Icon(c, icon("text", 12)).Size(12, 12).TextColor(p.Muted).Tooltip("Has a description")
					}
				})
			}
		})
	})
	if tile.Clicked() {
		a.focusCard = ""
		a.openCard(card.ID)
	}
	if tile.RightClicked() {
		a.openContextMenuAt(tile, a.cardMenu(col, card))
	}
	a.cardRects[card.ID] = tile.Bounds()
}

func (a *app) cardComposer(c *ui.Context, col *core.Column) {
	p := a.palette
	ui.Column(c).Key("composer:"+col.ID).FillWidth().Gap(8).Padding(8).Radius(10).
		Background(p.Panel).Border(1, p.Accent.Alpha(0.45)).
		Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Enter: &ui.Motion{Opacity: 0, Y: -4}}).
		Children(func() {
			in := a.textInput(c, &a.cardDraft).Placeholder("Card title").AutoFocus().FillWidth().Height(32).FontSize(12).Label("Card title")
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				add := a.accentButton(c, "Add card", "").Height(28)
				ui.Spacer(c).Grow(1)
				if a.iconButton(c, "x", "Cancel", 26).Clicked() {
					a.composer = ""
					a.cardDraft = ""
				}
				if add.Clicked() || in.Submitted() {
					if id := a.addCard(col.ID, a.cardDraft); id != "" {
						a.cardDraft = ""
						// Keep typing: the field stays open for the next card.
						in.Focus()
					}
				}
			})
		})
}

func (a *app) addLaneTile(c *ui.Context) {
	p := a.palette
	if a.addingLane {
		ui.Column(c).Key("add-lane-form").Width(laneWidth).Shrink(0).Gap(8).Padding(10).Radius(14).
			Background(p.Field).Border(1, p.Accent.Alpha(0.45)).AlignSelf(ui.Start).
			Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Enter: &ui.Motion{Opacity: 0, X: -6}}).
			Children(func() {
				in := a.textInput(c, &a.laneDraft).Placeholder("Lane name").AutoFocus().FillWidth().Height(32).FontSize(12).Label("Lane name")
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					add := a.accentButton(c, "Add lane", "").Height(28)
					ui.Spacer(c).Grow(1)
					if a.iconButton(c, "x", "Cancel", 26).Clicked() {
						a.addingLane = false
					}
					if (add.Clicked() || in.Submitted()) && strings.TrimSpace(a.laneDraft) != "" {
						a.addLane(a.laneDraft)
						a.laneDraft = ""
						in.Focus()
					}
				})
			})
		return
	}
	b := ui.ButtonBase(c).Key("add-lane").Width(laneWidth).Height(46).Shrink(0).Radius(14).Gap(8).
		Padding(0, 14).AlignSelf(ui.Start).Label("Add lane").Border(1, p.Border).
		Transition(ui.ElementTransition{Duration: 120 * time.Millisecond, Colors: true})
	if b.Hovered() {
		b.Background(p.Hover)
	}
	b.Children(func() {
		ui.Icon(c, icon("plus", 14)).Size(14, 14).TextColor(p.Muted)
		ui.Text(c, "Add lane").FontSize(12).FontWeight(560).TextColor(p.Muted)
	})
	if b.Clicked() {
		a.closePopovers()
		a.addingLane = true
		a.laneDraft = ""
		a.composer = ""
	}
}

// boardList is the sidebar's list of the workspace's boards. Rows reorder by
// dragging, with the same drop rule and spring as the lanes.
func (a *app) boardList(c *ui.Context, w *core.Workspace) {
	p := a.palette
	var pending func()
	for i := range w.Boards {
		bd := &w.Boards[i]
		active := bd.ID == w.ActiveBoard && a.page == "board"
		row := ui.ButtonBase(c).Key("board:"+bd.ID).FillWidth().Height(32).Padding(0, 8).Radius(7).Gap(9).
			Label(bd.Name).Transition(treeRowTransition).Drag(boardDrag{ID: bd.ID})
		insert := ""
		if v, ok := ui.DragOver[boardDrag](row); ok && v.ID != bd.ID {
			_, py, over := row.PointerPosition()
			insert = "before"
			if over && py >= row.Bounds().H/2 {
				insert = "after"
			}
		}
		if insert != "" {
			after := insert == "after"
			row.DrawOver(func(pt *ui.Painter, r ui.Rect) {
				y := r.Y
				if after {
					y = r.Y + r.H - 2
				}
				pt.Fill(ui.Rect{X: r.X + 4, Y: y, W: r.W - 8, H: 2}, p.Accent, 1)
			})
		}
		if v, ok := ui.Drop[boardDrag](row); ok {
			target := bd.ID
			if _, py, over := row.PointerPosition(); over && py >= row.Bounds().H/2 {
				target = ""
				if i+1 < len(w.Boards) {
					target = w.Boards[i+1].ID
				}
			}
			pending = func() { a.moveBoard(v.ID, target) }
		}
		if active {
			row.Background(p.Field)
			row.Border(1, p.Border)
		} else if row.Hovered() {
			row.Background(p.Hover)
		}
		row.Children(func() {
			ui.Box(c).Size(8, 8).Radius(3).Background(labelColor(bd.Color))
			weight := 480
			tone := p.Muted
			if active {
				weight, tone = 620, p.Text
			}
			ui.Text(c, bd.Name).FontSize(11.5).FontWeight(weight).TextColor(tone).Grow(1).SingleLine()
			ui.Text(c, fmt.Sprintf("%d", bd.CardCount())).FontSize(9.5).TextColor(p.Muted)
		})
		if row.Clicked() {
			a.openBoard(bd.ID)
		}
		if row.RightClicked() {
			a.openContextMenuAt(row, a.boardMenu(bd))
		}
	}
	if pending != nil {
		pending()
	}
}

func (a *app) moveBoard(id, beforeID string) {
	w := a.ws()
	if w == nil || id == beforeID {
		return
	}
	from := -1
	for i := range w.Boards {
		if w.Boards[i].ID == id {
			from = i
		}
	}
	if from < 0 {
		return
	}
	moving := w.Boards[from]
	w.Boards = append(w.Boards[:from:from], w.Boards[from+1:]...)
	at := len(w.Boards)
	for i := range w.Boards {
		if w.Boards[i].ID == beforeID {
			at = i
		}
	}
	w.Boards = append(w.Boards[:at:at], append([]core.Board{moving}, w.Boards[at:]...)...)
	a.save()
}

func (a *app) colorMenu(current string, set func(string)) []contextMenuItem {
	items := []contextMenuItem{}
	for _, key := range append([]string{""}, core.LabelColors...) {
		k := key
		label := labelName(k)
		ic := "circle"
		if k == current {
			ic = "check"
		}
		items = append(items, menuAction(label, ic, func() { set(k) }))
	}
	return items
}

func (a *app) boardMenu(b *core.Board) []contextMenuItem {
	id, name := b.ID, b.Name
	items := []contextMenuItem{
		menuAction("Open board", "kanban", func() { a.openBoard(id) }),
		menuAction("Rename board", "edit", func() { a.openRenameBoard(id) }),
		{Label: "Color", Icon: "palette", Submenu: a.colorMenu(b.Color, func(k string) {
			if bd := a.ws().Board(id); bd != nil {
				bd.Color = k
				a.save()
			}
		})},
		menuAction("Duplicate board", "copy", func() { a.duplicateBoard(id) }),
		menuSeparator(),
		menuDanger("Delete board", "trash", func() {
			a.openConfirm("Delete board?", "“"+name+"” and all of its cards will be removed.", func() {
				a.deleteBoard(id)
			})
		}),
	}
	return items
}

func (a *app) laneMenu(b *core.Board, col *core.Column) []contextMenuItem {
	id, name := col.ID, col.Name
	idx := b.ColumnIndex(id)
	items := []contextMenuItem{
		menuAction("Add card", "plus", func() {
			a.composer = id
			a.cardDraft = ""
		}),
		menuAction("Rename lane", "edit", func() { a.openRenameLane(id) }),
		menuAction("Card limit…", "filter", func() {
			a.modal = "lane_limit"
			a.modalTarget = id
			a.input1 = ""
			if col.Limit > 0 {
				a.input1 = fmt.Sprintf("%d", col.Limit)
			}
			a.modalError = ""
		}),
	}
	if idx > 0 {
		before := b.Columns[idx-1].ID
		items = append(items, menuAction("Move left", "arrow-left", func() { a.moveLane(id, before) }))
	}
	if idx >= 0 && idx < len(b.Columns)-1 {
		before := ""
		if idx+2 < len(b.Columns) {
			before = b.Columns[idx+2].ID
		}
		items = append(items, menuAction("Move right", "arrow-right", func() { a.moveLane(id, before) }))
	}
	items = append(items, menuSeparator(), menuDanger("Delete lane", "trash", func() {
		msg := "“" + name + "” will be removed."
		if n := len(col.Cards); n > 0 {
			msg = "“" + name + "” and its " + plural(n, "card", "cards") + " will be removed."
		}
		a.openConfirm("Delete lane?", msg, func() { a.deleteLane(id) })
	}))
	return items
}

func (a *app) cardMenu(col *core.Column, card *core.Card) []contextMenuItem {
	id, title := card.ID, card.Title
	b := a.board()
	var moves []contextMenuItem
	for i := range b.Columns {
		target := b.Columns[i].ID
		if target == col.ID {
			continue
		}
		moves = append(moves, menuAction(b.Columns[i].Name, "lane", func() { a.moveCard(id, target, "") }))
	}
	if len(moves) == 0 {
		moves = append(moves, contextMenuItem{Label: "No other lanes", Icon: "lane", Disabled: true})
	}
	return []contextMenuItem{
		menuAction("Open card", "arrow-up-right", func() { a.openCard(id) }),
		{Label: "Move to", Icon: "arrow-right", Submenu: moves},
		{Label: "Label", Icon: "tag", Submenu: a.colorMenu(card.Label, func(k string) {
			if cd, _ := a.board().Find(id); cd != nil {
				cd.Label = k
				a.save()
			}
		})},
		menuAction("Duplicate", "copy", func() { a.duplicateCard(id) }),
		menuSeparator(),
		menuDanger("Delete card", "trash", func() {
			a.openConfirm("Delete card?", "“"+title+"” will be removed.", func() { a.deleteCard(id) })
		}),
	}
}

func (a *app) openNewBoard() {
	a.closePopovers()
	a.modal = "new_board"
	a.input1 = ""
	a.modalError = ""
}

func (a *app) openRenameBoard(id string) {
	b := a.ws().Board(id)
	if b == nil {
		return
	}
	a.closePopovers()
	a.modal = "rename_board"
	a.modalTarget = id
	a.input1 = b.Name
	a.modalError = ""
}

func (a *app) openRenameLane(id string) {
	b := a.board()
	if b == nil || b.Column(id) == nil {
		return
	}
	a.closePopovers()
	a.modal = "rename_lane"
	a.modalTarget = id
	a.input1 = b.Column(id).Name
	a.modalError = ""
}

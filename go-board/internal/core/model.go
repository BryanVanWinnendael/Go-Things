package core

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

// Data is everything Go Board keeps between launches. It lives in JSON in the
// app's user data directory.
type Data struct {
	Version         int           `json:"version"`
	Workspaces      []Workspace   `json:"workspaces"`
	ActiveWorkspace string        `json:"activeWorkspace"`
	CustomThemes    []CustomTheme `json:"customThemes,omitempty"`
	Settings        Settings      `json:"settings"`
}

// CustomTheme starts from one of the built-in palettes, then tints the window
// chrome and optionally paints a soft gradient. The board keeps solid lanes,
// so the gradient never sits behind card text. Surface is that lane color; an
// empty value keeps the base palette's panel.
type CustomTheme struct {
	ID              string                `json:"id"`
	Name            string                `json:"name"`
	Base            string                `json:"base"`
	Background      string                `json:"background"`
	Surface         string                `json:"surface,omitempty"`
	Accent          string                `json:"accent,omitempty"`
	Gradient        bool                  `json:"gradient"`
	GradientPoints  []CustomGradientPoint `json:"gradientPoints,omitempty"`
	GradientOpacity float32               `json:"gradientOpacity,omitempty"`
	GradientGrain   float32               `json:"gradientGrain,omitempty"`
	GradientMode    string                `json:"gradientMode,omitempty"` // "light", "dark", "auto"
	TextColor       string                `json:"textColor,omitempty"`    // "auto", "black", "white"
	// From, To and Angle are the pre-mesh format, shared with Go Post so a
	// theme exported from one app reads the same in the other.
	From  string  `json:"gradientFrom,omitempty"`
	To    string  `json:"gradientTo,omitempty"`
	Angle float32 `json:"gradientAngle,omitempty"`
}

// CustomGradientPoint is a color and its place in the chrome, from 0 to 1
// across and down the window. The editor drags these points directly.
type CustomGradientPoint struct {
	Color string  `json:"color"`
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
}

// Workspace is a separate set of boards with its own look. Theme and Material
// of the active workspace are mirrored into Settings, which every theme read
// uses.
type Workspace struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Boards      []Board `json:"boards"`
	ActiveBoard string  `json:"activeBoard"`
	Theme       string  `json:"theme,omitempty"`
	Material    string  `json:"material,omitempty"`
}

// Board is one kanban board: lanes left to right, cards top to bottom.
type Board struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Color   string   `json:"color,omitempty"` // a LabelColors key
	Columns []Column `json:"columns"`
}

// Column is a lane. Limit is an optional work-in-progress cap; zero means none.
type Column struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Limit int    `json:"limit,omitempty"`
	Cards []Card `json:"cards"`
}

// Card is a single task.
type Card struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description,omitempty"`
	Label       string  `json:"label,omitempty"` // a LabelColors key
	Due         string  `json:"due,omitempty"`   // YYYY-MM-DD
	Checklist   []Check `json:"checklist,omitempty"`
	CreatedAt   string  `json:"createdAt,omitempty"`
}

// Check is one checklist item on a card.
type Check struct {
	ID   string `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

type Settings struct {
	Theme    string  `json:"theme"`
	Accent   string  `json:"accent"`
	Compact  bool    `json:"compact"`
	FontSize float32 `json:"fontSize"`
	Acrylic  bool    `json:"acrylic"`
	Material string  `json:"material,omitempty"` // "none", "acrylic", "mica"
}

// LabelColors are the card and board label keys, in picker order. The UI maps
// each to a color; the store only checks that a key is known.
var LabelColors = []string{"red", "orange", "yellow", "green", "teal", "blue", "purple", "pink"}

// ValidLabel reports whether key is empty (no label) or a known label color.
func ValidLabel(key string) bool {
	if key == "" {
		return true
	}
	for _, k := range LabelColors {
		if k == key {
			return true
		}
	}
	return false
}

func NewID(prefix string) string {
	var b [6]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
	}
	return prefix + "_" + hex.EncodeToString(b[:])
}

// NewCard returns a card with a fresh ID and today's date.
func NewCard(title string) Card {
	return Card{ID: NewID("card"), Title: strings.TrimSpace(title), CreatedAt: time.Now().Format("2006-01-02")}
}

// NewBoard returns a board with the three lanes most boards start from.
func NewBoard(name string) Board {
	return Board{
		ID:   NewID("board"),
		Name: strings.TrimSpace(name),
		Columns: []Column{
			{ID: NewID("col"), Name: "To do", Cards: []Card{}},
			{ID: NewID("col"), Name: "In progress", Cards: []Card{}},
			{ID: NewID("col"), Name: "Done", Cards: []Card{}},
		},
	}
}

// NewWorkspace returns a workspace with one empty board.
func NewWorkspace(name, theme, material string) Workspace {
	b := NewBoard("Board")
	return Workspace{ID: NewID("ws"), Name: strings.TrimSpace(name), Boards: []Board{b}, ActiveBoard: b.ID, Theme: theme, Material: material}
}

func card(id, title, label, due, desc string, checks ...Check) Card {
	return Card{ID: id, Title: title, Label: label, Due: due, Description: desc, Checklist: checks, CreatedAt: "2026-11-02"}
}

func DefaultData() Data {
	personal := Workspace{
		ID:   "ws_personal",
		Name: "Personal",
		Boards: []Board{
			{
				ID: "board_home", Name: "Home projects", Color: "green",
				Columns: []Column{
					{ID: "col_home_todo", Name: "To do", Cards: []Card{
						card("card_paint", "Paint the hallway", "yellow", "2026-12-20", "Pick a warm white. Two coats on the doors.",
							Check{ID: "chk1", Text: "Buy paint"}, Check{ID: "chk2", Text: "Tape the skirting"}),
						card("card_shelf", "Hang the kitchen shelf", "", "", ""),
						card("card_bike", "Service the bike", "blue", "", "Chain, brakes and tyre pressure."),
					}},
					{ID: "col_home_doing", Name: "In progress", Limit: 3, Cards: []Card{
						card("card_garden", "Plan the spring garden", "green", "2027-02-01", "Raised beds along the fence.",
							Check{ID: "chk3", Text: "Measure the beds", Done: true}, Check{ID: "chk4", Text: "Order seeds"}),
					}},
					{ID: "col_home_done", Name: "Done", Cards: []Card{
						card("card_gutter", "Clear the gutters", "", "", ""),
					}},
				},
			},
			{
				ID: "board_reading", Name: "Reading list", Color: "purple",
				Columns: []Column{
					{ID: "col_read_next", Name: "Up next", Cards: []Card{
						card("card_book1", "The Pragmatic Programmer", "purple", "", ""),
						card("card_book2", "A Philosophy of Software Design", "", "", ""),
					}},
					{ID: "col_read_now", Name: "Reading", Cards: []Card{
						card("card_book3", "Designing Data-Intensive Applications", "teal", "", "Chapter 7: transactions."),
					}},
					{ID: "col_read_done", Name: "Finished", Cards: []Card{}},
				},
			},
		},
		ActiveBoard: "board_home",
		Theme:       "nocturne",
		Material:    "none",
	}
	studio := Workspace{
		ID:   "ws_studio",
		Name: "Studio",
		Boards: []Board{
			{
				ID: "board_launch", Name: "Product launch", Color: "orange",
				Columns: []Column{
					{ID: "col_launch_backlog", Name: "Backlog", Cards: []Card{
						card("card_pricing", "Draft the pricing page", "orange", "2027-01-15", ""),
						card("card_press", "Write the press kit", "", "", ""),
					}},
					{ID: "col_launch_doing", Name: "In progress", Limit: 2, Cards: []Card{
						card("card_onboard", "Onboarding emails", "blue", "2026-12-18", "Three emails over the first week.",
							Check{ID: "chk5", Text: "Welcome", Done: true}, Check{ID: "chk6", Text: "Tips", Done: true}, Check{ID: "chk7", Text: "Feedback"}),
					}},
					{ID: "col_launch_review", Name: "Review", Cards: []Card{
						card("card_site", "Landing page copy", "pink", "", ""),
					}},
					{ID: "col_launch_done", Name: "Done", Cards: []Card{
						card("card_domain", "Register the domain", "green", "", ""),
					}},
				},
			},
		},
		ActiveBoard: "board_launch",
		Theme:       "nocturne",
		Material:    "none",
	}
	return Data{
		Version:         1,
		Workspaces:      []Workspace{personal, studio},
		ActiveWorkspace: personal.ID,
		Settings: Settings{
			Theme:    "nocturne",
			Accent:   "coral",
			FontSize: 14,
			Material: "none",
		},
	}
}

func (d *Data) Workspace(id string) *Workspace {
	for i := range d.Workspaces {
		if d.Workspaces[i].ID == id {
			return &d.Workspaces[i]
		}
	}
	if len(d.Workspaces) > 0 {
		return &d.Workspaces[0]
	}
	return nil
}

// Board finds a board by ID.
func (w *Workspace) Board(id string) *Board {
	for i := range w.Boards {
		if w.Boards[i].ID == id {
			return &w.Boards[i]
		}
	}
	return nil
}

// Current returns the active board, falling back to the first one.
func (w *Workspace) Current() *Board {
	if b := w.Board(w.ActiveBoard); b != nil {
		return b
	}
	if len(w.Boards) > 0 {
		w.ActiveBoard = w.Boards[0].ID
		return &w.Boards[0]
	}
	return nil
}

// Column finds a lane by ID.
func (b *Board) Column(id string) *Column {
	for i := range b.Columns {
		if b.Columns[i].ID == id {
			return &b.Columns[i]
		}
	}
	return nil
}

// ColumnIndex returns the lane's position, or -1.
func (b *Board) ColumnIndex(id string) int {
	for i := range b.Columns {
		if b.Columns[i].ID == id {
			return i
		}
	}
	return -1
}

// Find returns a card and the lane holding it.
func (b *Board) Find(cardID string) (*Card, *Column) {
	for ci := range b.Columns {
		for i := range b.Columns[ci].Cards {
			if b.Columns[ci].Cards[i].ID == cardID {
				return &b.Columns[ci].Cards[i], &b.Columns[ci]
			}
		}
	}
	return nil, nil
}

// CardCount is the number of cards on the board.
func (b *Board) CardCount() int {
	n := 0
	for _, c := range b.Columns {
		n += len(c.Cards)
	}
	return n
}

// MoveCard moves a card to toCol so it ends up before the card beforeID, or
// last when beforeID is empty or not in that lane. It reports whether the
// board changed. Dropping a card on itself is a no-op.
func (b *Board) MoveCard(cardID, toCol, beforeID string) bool {
	if cardID == beforeID {
		return false
	}
	dst := b.Column(toCol)
	if dst == nil {
		return false
	}
	var moving Card
	found := false
	for ci := range b.Columns {
		cards := b.Columns[ci].Cards
		for i := range cards {
			if cards[i].ID == cardID {
				moving = cards[i]
				b.Columns[ci].Cards = append(cards[:i:i], cards[i+1:]...)
				found = true
				break
			}
		}
		if found {
			break
		}
	}
	if !found {
		return false
	}
	at := len(dst.Cards)
	for i := range dst.Cards {
		if dst.Cards[i].ID == beforeID {
			at = i
			break
		}
	}
	dst.Cards = append(dst.Cards[:at:at], append([]Card{moving}, dst.Cards[at:]...)...)
	return true
}

// MoveColumn moves a lane so it sits before the lane beforeID, or last when
// beforeID is empty.
func (b *Board) MoveColumn(colID, beforeID string) bool {
	if colID == beforeID {
		return false
	}
	from := b.ColumnIndex(colID)
	if from < 0 {
		return false
	}
	moving := b.Columns[from]
	b.Columns = append(b.Columns[:from:from], b.Columns[from+1:]...)
	at := len(b.Columns)
	for i := range b.Columns {
		if b.Columns[i].ID == beforeID {
			at = i
			break
		}
	}
	b.Columns = append(b.Columns[:at:at], append([]Column{moving}, b.Columns[at:]...)...)
	return true
}

// DeleteCard removes a card and reports whether it existed.
func (b *Board) DeleteCard(cardID string) bool {
	for ci := range b.Columns {
		cards := b.Columns[ci].Cards
		for i := range cards {
			if cards[i].ID == cardID {
				b.Columns[ci].Cards = append(cards[:i:i], cards[i+1:]...)
				return true
			}
		}
	}
	return false
}

// DeleteColumn removes a lane and its cards.
func (b *Board) DeleteColumn(colID string) bool {
	i := b.ColumnIndex(colID)
	if i < 0 {
		return false
	}
	b.Columns = append(b.Columns[:i:i], b.Columns[i+1:]...)
	return true
}

// ChecklistProgress returns done and total checklist items.
func (c *Card) ChecklistProgress() (done, total int) {
	for _, ch := range c.Checklist {
		if ch.Done {
			done++
		}
	}
	return done, len(c.Checklist)
}

// Overdue reports whether the card's due date is before today.
func (c *Card) Overdue(now time.Time) bool {
	if c.Due == "" {
		return false
	}
	d, err := time.ParseInLocation("2006-01-02", c.Due, now.Location())
	if err != nil {
		return false
	}
	y, m, day := now.Date()
	return d.Before(time.Date(y, m, day, 0, 0, 0, 0, now.Location()))
}

// Matches reports whether the card's title, description or checklist contain
// q, case-insensitively.
func (c *Card) Matches(q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(c.Title), q) || strings.Contains(strings.ToLower(c.Description), q) {
		return true
	}
	for _, ch := range c.Checklist {
		if strings.Contains(strings.ToLower(ch.Text), q) {
			return true
		}
	}
	return false
}

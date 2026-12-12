package app

import (
	"encoding/json"
	"fmt"
	"go-board/internal/core"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type app struct {
	store          *core.Store
	data           core.Data
	win            *mygo.Window
	settingsWin    *mygo.Window
	themePickerWin *mygo.Window
	settingsTab    string

	page                 string
	systemDark           bool
	sidebarW             float32
	sidebarAnimW         float32
	sidebarExpandedW     float32
	sidebarAnimating     bool
	sidebarTogglePending bool
	sidebarCollapsed     bool
	settingsW            float32
	envOpen              bool
	wsOpen               bool
	materialOpen         bool
	dialogAnim           float32
	ctxMenuAnim          float32
	ctxMenu              contextMenuState
	viewToken            int

	inputHandles map[uint64]*ui.Handle

	// Board state. composer is the lane whose "Add card" field is open; it is
	// cleared when the card is added or the field loses its purpose.
	filter      string
	labelFilter string
	composer    string
	cardDraft   string
	addingLane  bool
	laneDraft   string
	checkDraft  string
	focusCard   string
	focusFilter bool

	// Drag state. Rects are the previous frame's bounds, used to find where a
	// dragged card or lane would land.
	cardRects      map[string]ui.Rect
	laneRects      map[string]ui.Rect
	cardDropLane   string
	cardDropBefore string
	laneDropBefore string
	laneDropOver   bool

	// Modal state. A modal's fields are plain strings bound by the view.
	modal       string
	modalTitle  string
	modalError  string
	modalInfo   string
	modalTarget string
	input1      string
	input2      string
	input3      string
	confirm     func()

	themePickerOpen      bool
	themePickerAnchor    string
	themePickerTitleRef  ui.Handle
	themePickerCardRef   ui.Handle
	themePickerDraft     core.CustomTheme
	themePickerOriginal  core.CustomTheme
	themePickerIndex     int
	themePickerPoint     int
	themePickerHex       string
	themePickerSurface   string
	themePickerTarget    string
	themePickerAccentHex string

	search           string
	searchThemeMode  bool
	themePreviewBase string
	themePreviewLast string
	last             time.Time
	lastJS           string

	palette  palette
	themeKey string

	// now is the clock used for due dates; tests pin it.
	now func() time.Time
}

func newApp(store *core.Store, d core.Data) *app {
	return &app{
		store:            store,
		data:             d,
		page:             "board",
		settingsTab:      "appearance",
		sidebarW:         sidebarDefaultWidth,
		sidebarAnimW:     sidebarDefaultWidth,
		sidebarExpandedW: sidebarDefaultWidth,
		settingsW:        settingsRailDefaultWidth,
		systemDark:       true,
		inputHandles:     map[uint64]*ui.Handle{},
		cardRects:        map[string]ui.Rect{},
		laneRects:        map[string]ui.Rect{},
		now:              time.Now,
	}
}

func (a *app) ws() *core.Workspace { return a.data.Workspace(a.data.ActiveWorkspace) }

// refreshWindows makes every open window rebuild with the current settings,
// which matters when a theme or accent changes while both are visible.
func (a *app) refreshWindows() {
	if a.win != nil && !a.win.IsDestroyed() {
		a.win.Invalidate()
	}
	if a.settingsWin != nil && !a.settingsWin.IsDestroyed() {
		a.settingsWin.Invalidate()
	}
	if a.themePickerWin != nil && !a.themePickerWin.IsDestroyed() {
		a.themePickerWin.Invalidate()
	}
}

func (a *app) setTheme(id string) {
	a.data.Settings.Theme = id
	if w := a.ws(); w != nil {
		w.Theme = id
	}
	a.themeKey = ""
	a.save()
	a.refreshWindows()
}

func (a *app) setAccent(id string) {
	a.data.Settings.Accent = id
	a.themeKey = ""
	a.save()
	a.refreshWindows()
}

func isPresetTheme(id string) bool {
	return core.IsPresetTheme(id)
}

// validTheme reports whether id names the System choice, a built-in theme, or a
// custom theme that still exists.
func validTheme(id string, customs []core.CustomTheme) bool {
	return core.ValidTheme(id, customs)
}

func (a *app) deleteCustomTheme(id string) {
	for i := range a.data.CustomThemes {
		if a.data.CustomThemes[i].ID == id {
			a.data.CustomThemes = append(a.data.CustomThemes[:i], a.data.CustomThemes[i+1:]...)
			break
		}
	}
	// The theme lived in the shared library, so every workspace using it must
	// fall back, not just the active one.
	for i := range a.data.Workspaces {
		if a.data.Workspaces[i].Theme == id {
			a.data.Workspaces[i].Theme = "system"
		}
	}
	if a.data.Settings.Theme == id {
		a.data.Settings.Theme = "system"
	}
	a.themeKey = ""
	a.save()
	a.refreshWindows()
}

// copyTheme duplicates a custom theme, or turns a built-in preset into a
// custom theme seeded from it.
func (a *app) copyTheme(id string) {
	if ct := customThemeByID(a.data.CustomThemes, id); ct != nil {
		cp := *ct
		cp.ID = core.NewID("theme")
		cp.Name = a.copyThemeName(ct.Name)
		cp.GradientPoints = append([]core.CustomGradientPoint(nil), ct.GradientPoints...)
		a.data.CustomThemes = append(a.data.CustomThemes, cp)
		a.setTheme(cp.ID)
		return
	}
	if !isPresetTheme(id) {
		return
	}
	base := themeByID(id)
	cp := core.CustomTheme{
		ID:              core.NewID("theme"),
		Name:            a.copyThemeName(base.Name),
		Base:            base.ID,
		Background:      hexColor(base.Bg),
		Gradient:        base.HasGradient,
		GradientOpacity: base.GradientAlpha,
		GradientGrain:   base.GradientGrain,
		GradientMode:    base.GradientMode,
		TextColor:       "auto",
	}
	// Copy the mesh itself, not just the base palette: the editor reads these
	// points, so leaving them out would show a different gradient as soon as
	// the copy was opened for editing.
	for _, point := range base.Gradient {
		cp.GradientPoints = append(cp.GradientPoints, core.CustomGradientPoint{
			Color: hexColor(point.Color),
			X:     point.X,
			Y:     point.Y,
		})
	}
	if actual := resolvePalette(core.Settings{Theme: id}, a.systemDark, a.data.CustomThemes); actual.Accent.A != 0 {
		cp.Accent = hexColor(actual.Accent)
	}
	a.data.CustomThemes = append(a.data.CustomThemes, cp)
	a.setTheme(cp.ID)
}

func (a *app) copyThemeName(base string) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "Theme"
	}
	// Copied copies read better as "Name copy 2" than "Name copy copy".
	if idx := strings.LastIndex(strings.ToLower(base), " copy"); idx > 0 {
		tail := strings.TrimSpace(base[idx+len(" copy"):])
		if tail == "" || digitsOnly(tail) {
			base = strings.TrimSpace(base[:idx])
		}
	}
	used := make(map[string]bool, len(a.data.CustomThemes))
	for _, ct := range a.data.CustomThemes {
		used[normalizedThemeName(ct.Name)] = true
	}
	name := base + " copy"
	if !used[normalizedThemeName(name)] {
		return name
	}
	for i := 2; ; i++ {
		name = fmt.Sprintf("%s copy %d", base, i)
		if !used[normalizedThemeName(name)] {
			return name
		}
	}
}

func digitsOnly(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func (a *app) setMaterial(material string) {
	a.data.Settings.Material = material
	a.data.Settings.Acrylic = material == "acrylic"
	if w := a.ws(); w != nil {
		w.Material = material
	}
	a.save()
	a.applyWindowMaterials()
	a.refreshWindows()
}

// applyWindowMaterials puts the workspace's material behind every window when
// the setting is on. Each window is created with a material so it can switch
// off and on without being recreated. The settings and theme editor windows
// float over the main one, but they follow the same material: their rail sits
// on the chrome, while the rounded stage stays solid.
func (a *app) applyWindowMaterials() {
	material := mygo.VibrancyNone
	switch a.data.Settings.Material {
	case "acrylic":
		material = mygo.VibrancyAcrylic
	case "mica":
		material = mygo.VibrancyMica
	}
	for _, w := range []*mygo.Window{a.win, a.settingsWin, a.themePickerWin} {
		if w != nil && !w.IsDestroyed() {
			w.SetVibrancy(material)
		}
	}
}

func (a *app) useTheme(c *ui.Context, p palette) *ui.Theme {
	applyTheme(c, p, a.data.Settings)
	t := c.Theme()
	if t.Dark != p.Dark || t.Background != p.Bg || t.Accent != p.Accent || t.Surface != p.Field || t.SurfaceHover != p.Hover || t.Text != p.Text {
		// A window can take a frame to pick up a new theme; make sure the
		// next one does instead of leaving a control with the old colors.
		c.Invalidate()
	}
	return t
}

func (a *app) save() {
	_ = a.store.Save(a.data)
	b, _ := json.Marshal(a.data)
	a.lastJS = string(b)
	a.last = time.Now()
}

// autosave runs at the end of each frame. Text inputs write into the model as
// the view builds, so comparing the encoded model catches every edit without
// saving on each key press.
func (a *app) autosave(c *ui.Context) {
	b, err := json.Marshal(a.data)
	if err != nil || string(b) == a.lastJS {
		return
	}
	now := time.Now()
	if now.Sub(a.last) < 350*time.Millisecond {
		c.After(400 * time.Millisecond)
		return
	}
	a.lastJS = string(b)
	a.last = now
	_ = a.store.Save(a.data)
}

func (a *app) switchWorkspace(id string) {
	w := a.data.Workspace(id)
	if w == nil {
		return
	}
	a.data.ActiveWorkspace = w.ID
	a.applyWorkspaceAppearance()
	a.closePopovers()
	a.page = "board"
	a.modal = ""
	a.resetBoardState()
	a.save()
}

// applyWorkspaceAppearance makes the active workspace's theme and window
// material the effective ones. Settings is the single place the rest of the
// app reads, so it is synced here instead of at every call site.
func (a *app) applyWorkspaceAppearance() {
	w := a.ws()
	if w == nil {
		return
	}
	a.data.Settings.Theme = w.Theme
	a.data.Settings.Material = w.Material
	a.data.Settings.Acrylic = w.Material == "acrylic"
	a.themeKey = ""
	a.applyWindowMaterials()
	a.refreshWindows()
}

// board is the active workspace's open board.
func (a *app) board() *core.Board {
	w := a.ws()
	if w == nil {
		return nil
	}
	return w.Current()
}

func (a *app) openBoard(id string) {
	w := a.ws()
	if w == nil || w.Board(id) == nil {
		return
	}
	a.closePopovers()
	w.ActiveBoard = id
	a.page = "board"
	a.resetBoardState()
	a.save()
}

// resetBoardState drops the transient editing state tied to one board, so a
// composer never stays open for a lane that is no longer on screen.
func (a *app) resetBoardState() {
	a.composer = ""
	a.cardDraft = ""
	a.addingLane = false
	a.laneDraft = ""
	a.filter = ""
	a.labelFilter = ""
}

func (a *app) newBoard(name string) {
	w := a.ws()
	if w == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Untitled board"
	}
	b := core.NewBoard(name)
	b.Color = core.LabelColors[len(w.Boards)%len(core.LabelColors)]
	w.Boards = append(w.Boards, b)
	w.ActiveBoard = b.ID
	a.page = "board"
	a.modal = ""
	a.resetBoardState()
	a.save()
}

func (a *app) deleteBoard(id string) {
	w := a.ws()
	if w == nil {
		return
	}
	for i := range w.Boards {
		if w.Boards[i].ID == id {
			w.Boards = append(w.Boards[:i], w.Boards[i+1:]...)
			break
		}
	}
	if len(w.Boards) == 0 {
		w.Boards = []core.Board{core.NewBoard("Board")}
	}
	if w.Board(w.ActiveBoard) == nil {
		w.ActiveBoard = w.Boards[0].ID
	}
	a.resetBoardState()
	a.save()
}

func (a *app) duplicateBoard(id string) {
	w := a.ws()
	if w == nil {
		return
	}
	src := w.Board(id)
	if src == nil {
		return
	}
	cp := *src
	cp.ID = core.NewID("board")
	cp.Name = src.Name + " copy"
	cp.Columns = make([]core.Column, len(src.Columns))
	for i, col := range src.Columns {
		col.ID = core.NewID("col")
		cards := make([]core.Card, len(col.Cards))
		for k, card := range col.Cards {
			card.ID = core.NewID("card")
			card.Checklist = append([]core.Check(nil), card.Checklist...)
			cards[k] = card
		}
		col.Cards = cards
		cp.Columns[i] = col
	}
	w.Boards = append(w.Boards, cp)
	w.ActiveBoard = cp.ID
	a.page = "board"
	a.resetBoardState()
	a.save()
}

// newCard opens the composer in the first lane, which is where Ctrl+N and the
// sidebar button put new work.
func (a *app) newCard() {
	b := a.board()
	if b == nil {
		return
	}
	a.closePopovers()
	a.page = "board"
	if len(b.Columns) == 0 {
		a.addingLane = true
		return
	}
	a.composer = b.Columns[0].ID
	a.cardDraft = ""
}

// addCard appends a card to a lane and reports its ID, or "" when the title is
// blank.
func (a *app) addCard(colID, title string) string {
	b := a.board()
	if b == nil || strings.TrimSpace(title) == "" {
		return ""
	}
	col := b.Column(colID)
	if col == nil {
		return ""
	}
	card := core.NewCard(title)
	card.CreatedAt = a.now().Format("2006-01-02")
	col.Cards = append(col.Cards, card)
	a.save()
	return card.ID
}

func (a *app) addLane(name string) {
	b := a.board()
	if b == nil {
		return
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	b.Columns = append(b.Columns, core.Column{ID: core.NewID("col"), Name: name, Cards: []core.Card{}})
	a.save()
}

func (a *app) moveCard(cardID, colID, beforeID string) {
	if b := a.board(); b != nil && b.MoveCard(cardID, colID, beforeID) {
		a.save()
	}
}

func (a *app) moveLane(colID, beforeID string) {
	if b := a.board(); b != nil && b.MoveColumn(colID, beforeID) {
		a.save()
	}
}

// moveCardBy moves a card one lane left (-1) or right (+1), to the top of the
// lane it lands in. It is the keyboard path for what dragging does.
func (a *app) moveCardBy(cardID string, dir int) {
	b := a.board()
	if b == nil {
		return
	}
	_, col := b.Find(cardID)
	if col == nil {
		return
	}
	i := b.ColumnIndex(col.ID) + dir
	if i < 0 || i >= len(b.Columns) {
		return
	}
	before := ""
	if len(b.Columns[i].Cards) > 0 {
		before = b.Columns[i].Cards[0].ID
	}
	a.moveCard(cardID, b.Columns[i].ID, before)
}

func (a *app) deleteCard(id string) {
	if b := a.board(); b != nil && b.DeleteCard(id) {
		if a.modalTarget == id && a.modal == "card" {
			a.modal = ""
		}
		a.save()
	}
}

func (a *app) duplicateCard(id string) {
	b := a.board()
	if b == nil {
		return
	}
	card, col := b.Find(id)
	if card == nil {
		return
	}
	cp := *card
	cp.ID = core.NewID("card")
	cp.Title = card.Title + " copy"
	cp.Checklist = append([]core.Check(nil), card.Checklist...)
	for i := range cp.Checklist {
		cp.Checklist[i].ID = core.NewID("chk")
	}
	at := len(col.Cards)
	for i := range col.Cards {
		if col.Cards[i].ID == id {
			at = i + 1
		}
	}
	col.Cards = append(col.Cards[:at:at], append([]core.Card{cp}, col.Cards[at:]...)...)
	a.save()
}

func (a *app) deleteLane(id string) {
	if b := a.board(); b != nil && b.DeleteColumn(id) {
		if a.composer == id {
			a.composer = ""
		}
		a.save()
	}
}

func (a *app) openCard(id string) {
	a.closePopovers()
	a.modal = "card"
	a.modalTarget = id
	a.modalError = ""
	a.checkDraft = ""
	a.input2 = ""
	if b := a.board(); b != nil {
		if card, _ := b.Find(id); card != nil {
			a.input2 = card.Due
		}
	}
}

func (a *app) newWorkspace(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Untitled workspace"
	}
	// A new workspace starts with the look you are already in, not a reset.
	w := core.NewWorkspace(name, a.data.Settings.Theme, a.data.Settings.Material)
	a.data.Workspaces = append(a.data.Workspaces, w)
	a.data.ActiveWorkspace = w.ID
	a.closePopovers()
	a.page = "board"
	a.modal = ""
	a.resetBoardState()
	a.save()
}

func (a *app) deleteWorkspace(id string) {
	if len(a.data.Workspaces) <= 1 {
		return
	}
	for i := range a.data.Workspaces {
		if a.data.Workspaces[i].ID == id {
			a.data.Workspaces = append(a.data.Workspaces[:i], a.data.Workspaces[i+1:]...)
			if a.data.ActiveWorkspace == id {
				a.data.ActiveWorkspace = a.data.Workspaces[0].ID
				// The deleted workspace may have been the one whose look was
				// on screen; adopt the workspace that takes its place.
				a.applyWorkspaceAppearance()
			}
			a.save()
			return
		}
	}
}

func (a *app) toast(c *ui.Context, title, description, kind string) {
	c.AddToast(ui.Toast{Title: title, Description: description, Type: kind})
}

func (a *app) closePopovers() {
	a.envOpen = false
	a.wsOpen = false
	a.materialOpen = false
	a.themePickerOpen = false
	a.closeContextMenu()
}

func (a *app) setPage(page string) {
	a.closePopovers()
	a.page = page
	a.save()
}

func (a *app) openConfirm(title, message string, fn func()) {
	a.modal = "confirm"
	a.modalTitle = title
	a.modalInfo = message
	a.confirm = fn
	a.modalError = ""
}

func (a *app) runConfirm() {
	if a.confirm != nil {
		fn := a.confirm
		a.confirm = nil
		a.modal = ""
		fn()
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func countCards(w *core.Workspace) int {
	n := 0
	for i := range w.Boards {
		n += w.Boards[i].CardCount()
	}
	return n
}

// exportJSON is the whole data file, indented, for the Data settings tab.
func (a *app) exportJSON() string {
	b, _ := json.MarshalIndent(a.data, "", "  ")
	return string(b)
}

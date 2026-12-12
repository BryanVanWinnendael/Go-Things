package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go-board/internal/core"

	"github.com/egoist/mygo/ui"
)

func testApp(t *testing.T) *app {
	t.Helper()
	dir := t.TempDir()
	st := core.NewStore(dir, filepath.Join(dir, "goboard.json"))
	a := newApp(st, core.DefaultData())
	a.now = func() time.Time { return time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC) }
	return a
}

func start(t *testing.T, a *app) *ui.Tester {
	t.Helper()
	tt := ui.NewTester(a.view, 1280, 820)
	tt.Frame()
	tt.Frame()
	return tt
}

func laneIDs(col *core.Column) string {
	var out []string
	for _, c := range col.Cards {
		out = append(out, c.ID)
	}
	return strings.Join(out, ",")
}

func TestBoardShowsLanesAndCards(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	for _, s := range []string{"Home projects", "To do", "In progress", "Done", "Paint the hallway", "Plan the spring garden"} {
		if !tt.HasText(s) {
			t.Fatalf("board is missing %q", s)
		}
	}
	// The WIP limit shows as count/limit.
	if !tt.HasText("1/3") {
		t.Fatal("lane limit is not shown")
	}
}

func TestComposerAddsCard(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	tt.Key(ui.Cmd, ui.KeyN)
	tt.Frame()
	tt.Frame()
	if a.composer != "col_home_todo" {
		t.Fatalf("Ctrl+N opened composer %q, want the first lane", a.composer)
	}
	tt.Type("Fix the doorbell")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	col := a.board().Column("col_home_todo")
	if n := len(col.Cards); n != 4 || col.Cards[3].Title != "Fix the doorbell" {
		t.Fatalf("lane has %d cards, last %q", n, col.Cards[n-1].Title)
	}
	if a.composer != "col_home_todo" || a.cardDraft != "" {
		t.Fatal("composer should stay open and empty for the next card")
	}
	if !tt.HasText("Fix the doorbell") {
		t.Fatal("new card is not on the board")
	}
}

func TestDragCardToAnotherLane(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	tt.Frame()
	from, ok := tt.Find("Service the bike")
	if !ok {
		t.Fatal("card not found")
	}
	to, ok := tt.Find("Clear the gutters")
	if !ok {
		t.Fatal("target card not found")
	}
	fx, fy := from.X+from.W/2, from.Y+from.H/2
	// Drop on the top half of the target card: the card lands before it.
	tx, ty := to.X+to.W/2, to.Y+2
	tt.Press(fx, fy)
	for k := 1; k <= 6; k++ {
		f := float32(k) / 6
		tt.Move(fx+(tx-fx)*f, fy+(ty-fy)*f)
		tt.Frame()
	}
	tt.Release(tx, ty)
	tt.Frame()
	tt.Frame()
	b := a.board()
	if got := laneIDs(b.Column("col_home_done")); got != "card_bike,card_gutter" {
		t.Fatalf("done lane = %s", got)
	}
	if got := laneIDs(b.Column("col_home_todo")); got != "card_paint,card_shelf" {
		t.Fatalf("todo lane = %s", got)
	}
}

func TestCardModalEditsCard(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	if err := tt.Click("Paint the hallway"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if a.modal != "card" || a.modalTarget != "card_paint" {
		t.Fatalf("modal = %q / %q", a.modal, a.modalTarget)
	}
	if !tt.HasText("Buy paint") || !tt.HasText("Checklist · 0/2") {
		t.Fatal("checklist not shown")
	}
	if err := tt.Click("Buy paint"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	card, _ := a.board().Find("card_paint")
	if !card.Checklist[0].Done {
		t.Fatal("checking an item did not reach the card")
	}
	if err := tt.Click("Green"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if card.Label != "green" {
		t.Fatalf("label = %q", card.Label)
	}
	// A bad due date stays out of the card; a good one goes in.
	a.input2 = "next week"
	tt.Frame()
	if !tt.HasText("Write the due date as YYYY-MM-DD, for example 2026-12-12.") {
		t.Fatal("no hint for a bad date")
	}
	if card.Due != "2026-12-20" {
		t.Fatalf("bad date changed due to %q", card.Due)
	}
	if err := tt.Click("Done"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modal != "" {
		t.Fatal("Done did not close the card")
	}
}

func TestPaletteSwitchesWorkspace(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	tt.Key(ui.Cmd, ui.KeySpace)
	tt.Frame()
	tt.Frame()
	if a.modal != "palette" {
		t.Fatalf("modal = %q", a.modal)
	}
	tt.Type("studio")
	tt.Frame()
	if err := tt.Click("Switch to Studio"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.data.ActiveWorkspace != "ws_studio" || a.modal != "" {
		t.Fatalf("workspace = %q, modal = %q", a.data.ActiveWorkspace, a.modal)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Product launch") || !tt.HasText("Onboarding emails") {
		t.Fatal("studio board is not shown")
	}
	if tt.HasText("Home projects") {
		t.Fatal("the other workspace's boards are still in the sidebar")
	}
}

func TestPaletteNewWorkspaceKeepsItsDialog(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	tt.Key(ui.Cmd, ui.KeySpace)
	tt.Frame()
	tt.Type("new workspace")
	tt.Frame()
	if err := tt.Click("New workspace"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.modal != "new_workspace" {
		t.Fatalf("modal = %q, want the new workspace dialog", a.modal)
	}
}

func TestSidebarSwitchesBoard(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	if err := tt.Click("Reading list"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	if a.ws().ActiveBoard != "board_reading" {
		t.Fatalf("active board = %q", a.ws().ActiveBoard)
	}
	if !tt.HasText("Designing Data-Intensive Applications") {
		t.Fatal("reading list cards not shown")
	}
}

func TestFilterHidesCards(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	a.filter = "garden"
	tt.Frame()
	tt.Frame()
	if tt.HasText("Paint the hallway") || !tt.HasText("Plan the spring garden") {
		t.Fatal("filter did not narrow the cards")
	}
	if !tt.HasText("No matching cards") {
		t.Fatal("emptied lanes should say nothing matches")
	}
}

func TestNewBoardAndLane(t *testing.T) {
	a := testApp(t)
	tt := start(t, a)
	tt.Key(ui.Cmd, ui.KeyB)
	tt.Frame()
	tt.Frame()
	if a.modal != "new_board" {
		t.Fatalf("Ctrl+B opened %q", a.modal)
	}
	tt.Type("Garage")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	tt.Frame()
	b := a.board()
	if b.Name != "Garage" || len(b.Columns) != 3 || len(a.ws().Boards) != 3 {
		t.Fatalf("new board = %+v", b)
	}
	a.addLane("Blocked")
	if len(b.Columns) != 4 || b.Columns[3].Name != "Blocked" {
		t.Fatal("lane not added")
	}
}

func TestBackupRestore(t *testing.T) {
	a := testApp(t)
	backup := a.exportJSON()
	a.data.Workspaces[0].Name = "Changed"
	a.restoreBackup(nil, []byte(backup))
	if a.modal != "confirm" {
		t.Fatal("restore should ask first")
	}
	a.runConfirm()
	if a.data.Workspaces[0].Name != "Personal" {
		t.Fatalf("workspace = %q", a.data.Workspaces[0].Name)
	}
	if _, err := parseBackup([]byte(`{"workspaces":[]}`)); err == nil {
		t.Fatal("an empty backup should be rejected")
	}
}

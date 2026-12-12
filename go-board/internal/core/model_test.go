package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func ids(c *Column) string {
	var out []string
	for _, card := range c.Cards {
		out = append(out, card.ID)
	}
	return strings.Join(out, ",")
}

func testBoard() Board {
	return Board{ID: "b", Columns: []Column{
		{ID: "todo", Cards: []Card{{ID: "a"}, {ID: "b"}, {ID: "c"}}},
		{ID: "done", Cards: []Card{{ID: "x"}}},
	}}
}

func TestMoveCardWithinLane(t *testing.T) {
	b := testBoard()
	if !b.MoveCard("c", "todo", "a") {
		t.Fatal("move reported no change")
	}
	if got := ids(b.Column("todo")); got != "c,a,b" {
		t.Fatalf("todo = %s", got)
	}
	b.MoveCard("c", "todo", "")
	if got := ids(b.Column("todo")); got != "a,b,c" {
		t.Fatalf("todo after move to end = %s", got)
	}
}

func TestMoveCardAcrossLanes(t *testing.T) {
	b := testBoard()
	b.MoveCard("b", "done", "x")
	if got := ids(b.Column("todo")); got != "a,c" {
		t.Fatalf("todo = %s", got)
	}
	if got := ids(b.Column("done")); got != "b,x" {
		t.Fatalf("done = %s", got)
	}
}

func TestMoveCardRejectsUnknown(t *testing.T) {
	b := testBoard()
	if b.MoveCard("nope", "done", "") || b.MoveCard("a", "nope", "") || b.MoveCard("a", "todo", "a") {
		t.Fatal("expected no-op moves")
	}
	if got := ids(b.Column("todo")); got != "a,b,c" {
		t.Fatalf("todo changed: %s", got)
	}
}

func TestMoveColumn(t *testing.T) {
	b := testBoard()
	b.Columns = append(b.Columns, Column{ID: "review"})
	b.MoveColumn("review", "done")
	var got []string
	for _, c := range b.Columns {
		got = append(got, c.ID)
	}
	if strings.Join(got, ",") != "todo,review,done" {
		t.Fatalf("columns = %v", got)
	}
}

func TestDeleteCardAndColumn(t *testing.T) {
	b := testBoard()
	if !b.DeleteCard("b") || b.DeleteCard("b") {
		t.Fatal("delete card")
	}
	if !b.DeleteColumn("done") || len(b.Columns) != 1 {
		t.Fatal("delete column")
	}
}

func TestOverdue(t *testing.T) {
	now := time.Date(2026, 12, 12, 15, 0, 0, 0, time.UTC)
	cases := map[string]bool{"": false, "2026-12-11": true, "2026-12-12": false, "2027-01-01": false, "bad": false}
	for due, want := range cases {
		c := Card{Due: due}
		if c.Overdue(now) != want {
			t.Errorf("Overdue(%q) = %v", due, !want)
		}
	}
}

func TestCardMatches(t *testing.T) {
	c := Card{Title: "Paint hallway", Checklist: []Check{{Text: "Buy primer"}}}
	if !c.Matches("PAINT") || !c.Matches("primer") || c.Matches("garden") || !c.Matches(" ") {
		t.Fatal("matches")
	}
}

func TestStoreRoundTripAndRepair(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir, filepath.Join(dir, "goboard.json"))
	d, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Workspaces) == 0 || d.Workspaces[0].Current() == nil {
		t.Fatal("default data has no board")
	}
	d.Workspaces[0].Boards[0].Columns[0].Cards[0].Label = "chartreuse"
	d.Workspaces[1].Boards = nil
	d.Workspaces[1].Theme = "gone"
	d.ActiveWorkspace = d.Workspaces[1].ID
	if err := s.Save(d); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Workspaces[0].Boards[0].Columns[0].Cards[0].Label != "" {
		t.Fatal("unknown label survived")
	}
	if len(got.Workspaces[1].Boards) != 1 || got.Workspaces[1].ActiveBoard == "" {
		t.Fatal("empty workspace did not get a board")
	}
	if got.Workspaces[1].Theme != "system" || got.Settings.Theme != "system" {
		t.Fatalf("theme = %q / %q", got.Workspaces[1].Theme, got.Settings.Theme)
	}
}

func TestStoreKeepsBrokenFile(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "goboard.json")
	if err := os.WriteFile(file, []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	d, err := NewStore(dir, file).Load()
	if err == nil || len(d.Workspaces) == 0 {
		t.Fatal("expected defaults and an error")
	}
	if _, err := os.Stat(file + ".broken"); err != nil {
		t.Fatal("broken copy not kept")
	}
}

package core

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
)

// Store owns the JSON file. Views only touch the app's own copy; Save is
// called on the UI thread after a change.
type Store struct {
	mu   sync.Mutex
	dir  string
	file string
}

func OpenStore() (*Store, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		if d, e := os.UserConfigDir(); e == nil {
			dir = filepath.Join(d, "go-board")
		} else {
			return nil, err
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Store{dir: dir, file: filepath.Join(dir, "goboard.json")}, nil
}

// NewStore builds a store over an explicit directory and file. OpenStore is
// the production entry point; this one keeps tests isolated from user data.
func NewStore(dir, file string) *Store {
	return &Store{dir: dir, file: file}
}

func (s *Store) Dir() string  { return s.dir }
func (s *Store) File() string { return s.file }

func (s *Store) Load() (Data, error) {
	b, err := os.ReadFile(s.file)
	if errors.Is(err, os.ErrNotExist) {
		return DefaultData(), nil
	}
	if err != nil {
		return Data{}, err
	}
	var d Data
	if err := json.Unmarshal(b, &d); err != nil {
		_ = os.WriteFile(s.file+".broken", b, 0o600)
		return DefaultData(), err
	}
	Normalize(&d)
	return d, nil
}

// Normalize repairs data read from disk or an import: it fills defaults,
// drops unknown labels and themes, and makes sure every workspace has a board
// and every list is non-nil so the JSON stays tidy.
func Normalize(d *Data) {
	if len(d.Workspaces) == 0 {
		*d = DefaultData()
		return
	}
	if d.Settings.Theme == "" {
		d.Settings = DefaultData().Settings
	}
	if d.Settings.FontSize <= 0 {
		d.Settings.FontSize = 14
	}
	if d.Settings.Material == "" {
		d.Settings.Material = "none"
		if d.Settings.Acrylic {
			d.Settings.Material = "acrylic"
		}
	}
	d.Version = 1
	for i := range d.Workspaces {
		ws := &d.Workspaces[i]
		if ws.ID == "" {
			ws.ID = NewID("ws")
		}
		if ws.Theme == "" {
			ws.Theme = d.Settings.Theme
		}
		if ws.Material == "" {
			ws.Material = d.Settings.Material
		}
		if !ValidTheme(ws.Theme, d.CustomThemes) {
			ws.Theme = "system"
		}
		if len(ws.Boards) == 0 {
			ws.Boards = []Board{NewBoard("Board")}
		}
		for bi := range ws.Boards {
			b := &ws.Boards[bi]
			if !ValidLabel(b.Color) {
				b.Color = ""
			}
			if b.Columns == nil {
				b.Columns = []Column{}
			}
			for ci := range b.Columns {
				col := &b.Columns[ci]
				if col.Cards == nil {
					col.Cards = []Card{}
				}
				if col.Limit < 0 {
					col.Limit = 0
				}
				for k := range col.Cards {
					if !ValidLabel(col.Cards[k].Label) {
						col.Cards[k].Label = ""
					}
				}
			}
		}
		ws.Current()
	}
	if d.Workspace(d.ActiveWorkspace).ID != d.ActiveWorkspace {
		d.ActiveWorkspace = d.Workspaces[0].ID
	}
	// Settings mirrors the active workspace, so everything that reads it sees
	// that workspace's theme rather than a stale global one.
	if active := d.Workspace(d.ActiveWorkspace); active != nil {
		d.Settings.Theme = active.Theme
		d.Settings.Material = active.Material
		d.Settings.Acrylic = active.Material == "acrylic"
	}
}

func (s *Store) Save(d Data) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.file + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.file)
}

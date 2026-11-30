package session

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSavedSessionLoadsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "session.json")
	want := &Session{Active: 1, Tabs: []Tab{
		{History: []Entry{{URL: "https://a/"}, {URL: "https://b/", Top: 3, Line: 5, Col: 2, Full: true}}, Index: 1},
		{History: []Entry{{URL: "file:///tmp/x"}}},
	}}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestMissingFileIsAnEmptySession(t *testing.T) {
	s, err := Load(filepath.Join(t.TempDir(), "none.json"))
	if err != nil || len(s.Tabs) != 0 {
		t.Errorf("got %+v, %v", s, err)
	}
}

func TestBrokenTabsAreDroppedAndIndexesClamped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	data := `{"tabs":[{"history":[]},{"history":[{"url":"u"}],"index":9}],"active":1}`
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Tabs) != 1 || s.Tabs[0].Index != 0 || s.Active != 0 {
		t.Errorf("got %+v", s)
	}
}

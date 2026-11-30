// Package session saves and restores open tabs.
package session

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Entry is one history position. The page itself is fetched again on
// restore, not stored: it may have changed, and the file stays small.
type Entry struct {
	URL  string `json:"url"`
	Top  int    `json:"top"`
	Line int    `json:"line"`
	Col  int    `json:"col"`
	// Full is set when the entry shows the full page, not the article.
	// The position above was taken in that mode.
	Full bool `json:"full,omitempty"`
}

// Tab is one tab's history and where it stands in it.
type Tab struct {
	History []Entry `json:"history"`
	Index   int     `json:"index"`
}

// Session is everything restored at start-up.
type Session struct {
	Tabs   []Tab `json:"tabs"`
	Active int   `json:"active"`
}

// DefaultPath follows the XDG base directory spec: a session is state,
// not configuration.
func DefaultPath() string {
	dir := os.Getenv("XDG_STATE_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(dir, "w3y", "session.json")
}

// Load reads path. A missing file is an empty session.
func Load(path string) (*Session, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Session{}, nil
	}
	if err != nil {
		return nil, err
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return s.valid(), nil
}

// valid drops tabs a hand-edited or truncated file left unusable.
func (s *Session) valid() *Session {
	out := &Session{}
	for i, t := range s.Tabs {
		if len(t.History) == 0 {
			continue
		}
		t.Index = min(max(t.Index, 0), len(t.History)-1)
		if i == s.Active {
			out.Active = len(out.Tabs)
		}
		out.Tabs = append(out.Tabs, t)
	}
	return out
}

// Save writes s through a temporary file and a rename, so a crash never
// leaves a half-written session.
func Save(path string, s *Session) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".session-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

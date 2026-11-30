package fetch

import "testing"

func TestFullURLsAreAccepted(t *testing.T) {
	for _, s := range []string{"https://example.com/a?b#c", "http://127.0.0.1:8765/", " file:///tmp/x.html ", "file://localhost/tmp/"} {
		if _, err := ParseInput(s); err != nil {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestInputWithoutSchemeIsRejected(t *testing.T) {
	for _, s := range []string{"", "example.com", "127.0.0.1:8765/x", "./notes.html", "/tmp/x.html", "~/doc", "file://notes.html", "mailto:a@b", "https:///path"} {
		if u, err := ParseInput(s); err == nil {
			t.Errorf("%q accepted as %v", s, u)
		}
	}
}

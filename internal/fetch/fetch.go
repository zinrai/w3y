// Package fetch retrieves a page over HTTP(S) or from the local file
// system and decodes it to UTF-8.
package fetch

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	nethtml "golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

const maxBody = 32 << 20

// Page is a fetched document: HTML when Node is set, plain text otherwise.
type Page struct {
	URL  *url.URL
	Node *nethtml.Node
	Text string
}

// Fetcher holds the HTTP client shared by all tabs.
type Fetcher struct {
	client *http.Client
}

// New returns a Fetcher whose cookies live in memory only: some sites
// loop on redirects without them, and nothing is kept across runs.
func New() *Fetcher {
	jar, _ := cookiejar.New(nil)
	return &Fetcher{client: &http.Client{Jar: jar, Timeout: 30 * time.Second}}
}

// Fetch loads u. The returned page's URL is the final one after redirects.
func (f *Fetcher) Fetch(ctx context.Context, u *url.URL) (*Page, error) {
	if err := Check(u); err != nil {
		return nil, err
	}
	if u.Scheme == "file" {
		return fetchFile(u)
	}
	return f.fetchHTTP(ctx, u)
}

func (f *Fetcher) fetchHTTP(ctx context.Context, u *url.URL) (*Page, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "github.com/zinrai/w3y/0.1")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.1")
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, err
	}
	ct := resp.Header.Get("Content-Type")
	if ct == "" {
		ct = sniff(body)
	}
	// Error statuses still carry a readable page, so they are shown, not
	// turned into errors.
	return decode(resp.Request.URL, body, ct)
}

func fetchFile(u *url.URL) (*Page, error) {
	path := u.Path
	st, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if st.IsDir() {
		return nil, fmt.Errorf("%s is a directory", path)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	ct := mime.TypeByExtension(filepath.Ext(path))
	if ct == "" {
		ct = sniff(body)
	}
	return decode(u, body, ct)
}

// sniff drops the charset that http.DetectContentType always reports as
// utf-8, so a <meta charset> in the page still gets its say.
func sniff(body []byte) string {
	mt, _, _ := mime.ParseMediaType(http.DetectContentType(body))
	return mt
}

func decode(u *url.URL, body []byte, contentType string) (*Page, error) {
	mt, _, _ := mime.ParseMediaType(contentType)
	isHTML := mt == "text/html" || mt == "application/xhtml+xml"
	if !isHTML && !isText(mt) {
		return nil, fmt.Errorf("cannot display content type %q", mt)
	}
	r, err := charset.NewReader(bytes.NewReader(body), contentType)
	if err != nil {
		return nil, err
	}
	if !isHTML {
		text, err := io.ReadAll(r)
		if err != nil {
			return nil, err
		}
		return &Page{URL: u, Text: string(text)}, nil
	}
	// Scripting off, not on: <noscript> content is then parsed as markup
	// and shown, which is what a browser without JavaScript should do.
	node, err := nethtml.ParseWithOptions(r, nethtml.ParseOptionEnableScripting(false))
	if err != nil {
		return nil, err
	}
	return &Page{URL: u, Node: node}, nil
}

func isText(mt string) bool {
	switch mt {
	case "application/json", "application/xml", "application/javascript":
		return true
	}
	return strings.HasPrefix(mt, "text/")
}

// ParseInput parses a URL the user typed. It does not guess a missing
// scheme or treat words as paths: a wrong guess opens the wrong page, and
// an error naming what is missing is quicker to act on.
func ParseInput(s string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil {
		return nil, err
	}
	return u, Check(u)
}

// Check reports why u cannot be fetched, or nil when it can.
func Check(u *url.URL) error {
	switch u.Scheme {
	case "http", "https":
		if u.Host == "" {
			return fmt.Errorf("%q has no host", u)
		}
	case "file":
		if u.Host != "" && u.Host != "localhost" || !strings.HasPrefix(u.Path, "/") {
			return fmt.Errorf("%q is not an absolute file URL; write file:///path", u)
		}
	default:
		return fmt.Errorf("cannot open %q: start the URL with https://, http:// or file://", u)
	}
	return nil
}

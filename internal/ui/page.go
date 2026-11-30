package ui

import (
	"net/url"

	"golang.org/x/net/html"

	"github.com/zinrai/w3y/internal/fetch"
	"github.com/zinrai/w3y/internal/layout"
	"github.com/zinrai/w3y/internal/session"
)

// page is one fetched document laid out for the screen, with the cursor
// and the view on it.
type page struct {
	src *fetch.Page
	// article is the reader-mode extract of src; nil when none was found.
	article *html.Node
	full    bool
	url     *url.URL
	err     error
	doc     *layout.Document
	width   int

	top, line, col, left int
}

// newPage builds the page for a fetch result. A redirect drops the
// fragment, so the requested one is carried over.
func newPage(requested *url.URL, src *fetch.Page, article *html.Node, err error, width int) *page {
	p := &page{url: requested, src: src, article: article, err: err}
	if err == nil {
		u := *src.URL
		if u.Fragment == "" {
			u.Fragment = requested.Fragment
		}
		p.url = &u
	}
	p.layout(width)
	return p
}

func (p *page) layout(width int) {
	p.width = width
	switch {
	case p.err != nil:
		p.doc = layout.Text("Cannot load this page.\n\n"+p.err.Error()+"\n\nPress R to retry.", width)
	case p.src.Node == nil:
		p.doc = layout.Text(p.src.Text, width)
	case p.reading():
		p.doc = layout.Render(p.article, p.src.URL, width)
	default:
		p.doc = layout.Render(p.src.Node, p.src.URL, width)
	}
}

// reading reports whether the article is shown, not the full page.
func (p *page) reading() bool {
	return !p.full && p.article != nil
}

// restore puts the view where e says, or at e's fragment when e has never
// been scrolled.
func (p *page) restore(e session.Entry, h int) {
	if p.full != e.Full {
		p.full = e.Full
		p.layout(p.width)
	}
	p.top, p.line, p.col, p.left = e.Top, e.Line, e.Col, 0
	if e.Top == 0 && e.Line == 0 && e.Col == 0 {
		if l, ok := p.fragmentLine(e.URL); ok {
			p.top, p.line = l, l
		}
	}
	p.clamp(h)
}

func (p *page) fragmentLine(rawURL string) (int, bool) {
	u, err := url.Parse(rawURL)
	if err != nil || u.Fragment == "" {
		return 0, false
	}
	return p.doc.AnchorLine(u.Fragment)
}

func (p *page) clamp(h int) {
	n := len(p.doc.Lines)
	p.line = min(max(p.line, 0), max(n-1, 0))
	p.top = min(max(p.top, 0), max(n-1, 0))
	if p.line < p.top {
		p.top = p.line
	}
	if p.line >= p.top+h {
		p.top = p.line - h + 1
	}
	cells := p.cells()
	p.col = min(max(p.col, 0), max(len(cells)-1, 0))
	for p.col > 0 && cells[p.col].R == 0 {
		p.col--
	}
}

func (p *page) cells() []layout.Cell {
	if p.line < len(p.doc.Lines) {
		return p.doc.Lines[p.line].Cells
	}
	return nil
}

// currentLink is the link index under the cursor; 0 is none.
func (p *page) currentLink() int {
	if cells := p.cells(); p.col < len(cells) {
		return cells[p.col].Link
	}
	return 0
}

func (p *page) linkAt() string {
	if l := p.currentLink(); l != 0 {
		return p.doc.Links[l-1]
	}
	return ""
}

func (p *page) cursorLine(d, h int) {
	p.line += d
	p.clamp(h)
}

// cursorTo moves to line n; a negative n counts from the end.
func (p *page) cursorTo(n, h int) {
	if n < 0 {
		n += len(p.doc.Lines)
	}
	p.line, p.col = n, 0
	p.clamp(h)
}

// scroll moves the view by d lines and keeps the cursor on the same
// screen row, as w3m does when paging.
func (p *page) scroll(d, h int) {
	top := min(max(p.top+d, 0), max(len(p.doc.Lines)-h, 0))
	if top == p.top {
		p.line += d
	} else {
		p.line += top - p.top
		p.top = top
	}
	p.clamp(h)
}

// nextLink moves the cursor to the start of the next (d=1) or previous
// (d=-1) link and reports whether there was one.
func (p *page) nextLink(d, h int) bool {
	lines := p.doc.Lines
	cur := p.currentLink()
	for y, x := p.line, p.col+d; y >= 0 && y < len(lines); y += d {
		cells := lines[y].Cells
		if x < 0 {
			x = len(cells) - 1
		}
		if lx := linkFrom(cells, x, d, cur); lx >= 0 {
			p.line, p.col = y, lx
			p.clamp(h)
			return true
		}
		x = 0
		if d < 0 {
			x = -1
		}
		cur = 0
	}
	return false
}

// linkFrom returns the column of the first link start from x in direction
// d that is not part of link skip, or -1.
func linkFrom(cells []layout.Cell, x, d, skip int) int {
	for ; x >= 0 && x < len(cells); x += d {
		if linkStart(cells, x) && cells[x].Link != skip {
			return x
		}
	}
	return -1
}

func linkStart(cells []layout.Cell, x int) bool {
	return cells[x].Link != 0 && (x == 0 || cells[x-1].Link != cells[x].Link)
}

// followCursor scrolls sideways so the cursor stays on screen: a link can
// sit past the right edge of a wide preformatted line.
func (p *page) followCursor(sw int) {
	if p.col < p.left {
		p.left = p.col
	}
	if p.col >= p.left+sw {
		p.left = p.col - sw + 1
	}
}

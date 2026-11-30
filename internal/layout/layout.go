// Package layout turns an HTML tree into lines of terminal cells.
package layout

import (
	"net/url"
	"slices"
	"strings"

	"github.com/rivo/uniseg"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Style is a set of text attributes. Only bold is kept: it marks
// headings, and links stand out by color, not underline.
type Style uint8

const Bold Style = 1

// Cell is one terminal column. A wide rune occupies its cell and a
// following continuation cell whose R is 0.
type Cell struct {
	R     rune
	Style Style
	// Link is an index into Document.Links plus one; 0 is no link.
	Link int
}

// Line is one rendered row.
type Line struct {
	Cells []Cell
	// Anchors are the fragment names (id or a name) that start on this line.
	Anchors []string
}

// Document is a rendered page.
type Document struct {
	Title string
	Lines []Line
	Links []string
}

// AnchorLine returns the line where the named fragment starts.
func (d *Document) AnchorLine(name string) (int, bool) {
	for i, l := range d.Lines {
		if slices.Contains(l.Anchors, name) {
			return i, true
		}
	}
	return 0, false
}

// String returns the line's text without continuation cells.
func (l Line) String() string {
	var sb strings.Builder
	for _, c := range l.Cells {
		if c.R != 0 {
			sb.WriteRune(c.R)
		}
	}
	return sb.String()
}

type renderer struct {
	base  *url.URL
	links []string
	// sizes caches each table cell's narrowest and widest width.
	sizes map[*html.Node][2]int
}

// Render lays out root for a screen of the given width. base resolves
// relative links.
func Render(root *html.Node, base *url.URL, width int) *Document {
	r := &renderer{base: documentBase(root, base), sizes: map[*html.Node][2]int{}}
	b := r.newBuilder(width, false)
	b.walk(root)
	return &Document{Title: findTitle(root), Lines: b.finish(), Links: r.links}
}

// Text lays out plain text as preformatted lines.
func Text(s string, width int) *Document {
	r := &renderer{sizes: map[*html.Node][2]int{}}
	b := r.newBuilder(width, false)
	b.pre = 1
	b.text(s)
	return &Document{Lines: b.finish()}
}

func (r *renderer) link(href string) int {
	u, err := url.Parse(strings.TrimSpace(href))
	if err != nil {
		return 0
	}
	if r.base != nil {
		u = r.base.ResolveReference(u)
	}
	r.links = append(r.links, u.String())
	return len(r.links)
}

func documentBase(root *html.Node, base *url.URL) *url.URL {
	n := find(root, atom.Base)
	if n == nil || base == nil {
		return base
	}
	u, err := url.Parse(attr(n, "href"))
	if err != nil {
		return base
	}
	return base.ResolveReference(u)
}

func findTitle(root *html.Node) string {
	n := find(root, atom.Title)
	if n == nil {
		return ""
	}
	return strings.Join(strings.Fields(textContent(n)), " ")
}

func find(n *html.Node, a atom.Atom) *html.Node {
	if n.Type == html.ElementNode && n.DataAtom == a {
		return n
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if f := find(c, a); f != nil {
			return f
		}
	}
	return nil
}

func textContent(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(textContent(c))
	}
	return sb.String()
}

func attr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func hasAttr(n *html.Node, key string) bool {
	for _, a := range n.Attr {
		if a.Key == key {
			return true
		}
	}
	return false
}

// runeWidth uses uniseg, not go-runewidth: tcell measures with uniseg, and
// a disagreement on ambiguous-width runes would shift every column after.
func runeWidth(r rune) int {
	if r < 0x20 || r == 0x7f {
		return 0
	}
	return uniseg.StringWidth(string(r))
}

func cellsOf(s string, style Style, link int) []Cell {
	var cs []Cell
	for _, r := range s {
		switch runeWidth(r) {
		case 1:
			cs = append(cs, Cell{R: r, Style: style, Link: link})
		case 2:
			cs = append(cs, Cell{R: r, Style: style, Link: link}, Cell{Style: style, Link: link})
		}
	}
	return cs
}

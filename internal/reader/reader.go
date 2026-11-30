// Package reader extracts the main text of a page, as a browser's reader
// view does.
package reader

import (
	"net/url"
	"strings"

	readability "codeberg.org/readeck/go-readability/v2"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// Extract returns a document holding the article's title as a heading
// followed by its content, or nil when no content was found. doc is left
// as it was, so the full page can still be shown.
//
// readability.CheckDocument is not consulted: it rejected pages that
// extract well (arXiv abstracts, GitHub issues) and passed pages that do
// not, so the extract itself is the only test.
func Extract(doc *html.Node, u *url.URL) *html.Node {
	art, err := readability.FromDocument(doc, u)
	if err != nil || art.Node == nil || strings.TrimSpace(text(art.Node)) == "" {
		return nil
	}
	if art.Node.Parent != nil {
		art.Node.Parent.RemoveChild(art.Node)
	}
	title := strings.TrimSpace(art.Title())
	body := element(atom.Body)
	if title != "" {
		h := element(atom.H1)
		h.AppendChild(&html.Node{Type: html.TextNode, Data: title})
		body.AppendChild(h)
	}
	body.AppendChild(art.Node)
	head := element(atom.Head)
	t := element(atom.Title)
	t.AppendChild(&html.Node{Type: html.TextNode, Data: title})
	head.AppendChild(t)
	root := element(atom.Html)
	root.AppendChild(head)
	root.AppendChild(body)
	out := &html.Node{Type: html.DocumentNode}
	out.AppendChild(root)
	return out
}

func element(a atom.Atom) *html.Node {
	return &html.Node{Type: html.ElementNode, DataAtom: a, Data: a.String()}
}

func text(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(text(c))
	}
	return sb.String()
}

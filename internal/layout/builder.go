package layout

import (
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

// builder fills lines the way w3m's readbuffer and flushline do: words
// are appended to the current line until it would pass the width.
type builder struct {
	r *renderer
	// measure is set while sizing table cells: no links or anchors are
	// registered, since the output is thrown away.
	measure bool
	width   int

	lines   []Line
	cur     []Cell
	anchors []string
	indent  int
	marker  []Cell
	space   bool
	// blank counts the empty lines at the end; -1 means nothing has been
	// written yet, so no top margin is added.
	blank int

	style Style
	link  int
	pre   int
	lists []list
	// maxWord is the widest unbreakable run including its indent: the
	// narrowest width this content can take.
	maxWord int
}

type list struct {
	ordered bool
	next    int
}

func (r *renderer) newBuilder(width int, measure bool) *builder {
	return &builder{r: r, width: width, measure: measure, blank: -1}
}

func (b *builder) finish() []Line {
	b.flush()
	for len(b.lines) > 0 && len(b.lines[len(b.lines)-1].Cells) == 0 {
		b.lines = b.lines[:len(b.lines)-1]
	}
	return b.lines
}

func (b *builder) emit(l Line) {
	b.lines = append(b.lines, l)
	if len(l.Cells) == 0 {
		if b.blank >= 0 {
			b.blank++
		}
		return
	}
	b.blank = 0
}

func (b *builder) flush() {
	if len(b.cur) == 0 {
		return
	}
	b.emit(Line{Cells: trimRight(b.cur), Anchors: b.anchors})
	b.cur, b.anchors, b.space = nil, nil, false
}

// block ends the current line and makes sure margin empty lines precede
// what follows.
func (b *builder) block(margin int) {
	b.flush()
	b.space = false
	for b.blank >= 0 && b.blank < margin {
		b.emit(Line{})
	}
}

func (b *builder) lineBreak() {
	if len(b.cur) == 0 {
		b.emit(Line{})
		return
	}
	b.flush()
}

func (b *builder) startLine() {
	b.cur = make([]Cell, b.indent)
	for i := range b.cur {
		b.cur[i] = Cell{R: ' '}
	}
	if b.marker != nil {
		at := max(b.indent-len(b.marker), 0)
		b.cur = append(b.cur[:at], b.marker...)
		for len(b.cur) < b.indent {
			b.cur = append(b.cur, Cell{R: ' '})
		}
		b.marker = nil
	}
}

func (b *builder) addWord(w []Cell) {
	b.maxWord = max(b.maxWord, b.indent+len(w))
	gap := 0
	if len(b.cur) == 0 {
		b.startLine()
	} else if b.space {
		gap = 1
	}
	if len(b.cur)+gap+len(w) > b.width && len(b.cur) > b.indent {
		b.flush()
		b.startLine()
		gap = 0
	}
	if gap == 1 {
		sp := Cell{R: ' ', Style: b.style}
		if b.link != 0 && b.cur[len(b.cur)-1].Link == b.link {
			sp.Link = b.link
		}
		b.cur = append(b.cur, sp)
	}
	b.space = false
	for len(b.cur)+len(w) > b.width && len(b.cur) == b.indent && b.width-b.indent > 1 {
		n := splitAt(w, b.width-b.indent)
		b.cur = append(b.cur, w[:n]...)
		w = w[n:]
		b.flush()
		b.startLine()
	}
	b.cur = append(b.cur, w...)
}

// splitAt never cuts a wide rune from its continuation cell.
func splitAt(w []Cell, n int) int {
	if n < len(w) && w[n].R == 0 {
		n--
	}
	return max(n, 1)
}

func (b *builder) text(s string) {
	if b.pre > 0 {
		b.preText(s)
		return
	}
	var word []rune
	put := func() {
		if len(word) > 0 {
			b.addWord(cellsOf(string(word), b.style, b.link))
			word = word[:0]
		}
	}
	for _, r := range s {
		switch {
		case r == 0xa0:
			word = append(word, ' ')
		case unicode.IsSpace(r):
			put()
			b.space = b.space || len(b.cur) > 0
		case runeWidth(r) == 2:
			// Wide runes break anywhere, as Japanese text has no spaces.
			put()
			b.addWord(cellsOf(string(r), b.style, b.link))
		default:
			word = append(word, r)
		}
	}
	put()
}

func (b *builder) preText(s string) {
	for _, r := range s {
		switch r {
		case '\n':
			b.lineBreak()
			continue
		case '\r':
			continue
		}
		if len(b.cur) == 0 {
			b.startLine()
		}
		if r == '\t' {
			b.tab()
		} else {
			b.cur = append(b.cur, cellsOf(string(r), b.style, b.link)...)
		}
		b.maxWord = max(b.maxWord, len(b.cur))
	}
}

// tab pads to the next multiple of 8 columns from the indent.
func (b *builder) tab() {
	b.cur = append(b.cur, Cell{R: ' ', Style: b.style, Link: b.link})
	for (len(b.cur)-b.indent)%8 != 0 {
		b.cur = append(b.cur, Cell{R: ' ', Style: b.style, Link: b.link})
	}
}

func (b *builder) anchor(name string) {
	if name != "" && !b.measure {
		b.anchors = append(b.anchors, name)
	}
}

func (b *builder) walk(n *html.Node) {
	switch n.Type {
	case html.TextNode:
		b.text(n.Data)
	case html.ElementNode:
		b.element(n)
	case html.DocumentNode:
		b.children(n)
	}
}

func (b *builder) children(n *html.Node) {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.walk(c)
	}
}

func (b *builder) element(n *html.Node) {
	if hasAttr(n, "hidden") {
		return
	}
	b.anchor(attr(n, "id"))
	switch n.DataAtom {
	// Form controls are skipped, not drawn as inert boxes: nothing can be
	// submitted, and their labels and placeholders crowd the text.
	case atom.Head, atom.Script, atom.Style, atom.Template, atom.Svg,
		atom.Iframe, atom.Object, atom.Canvas, atom.Audio, atom.Video,
		atom.Input, atom.Button, atom.Select, atom.Textarea:
	case atom.P:
		b.blockOf(n, 1)
	case atom.H1, atom.H2, atom.H3, atom.H4, atom.H5, atom.H6:
		b.block(1)
		b.styled(n, Bold)
		b.block(1)
	case atom.Blockquote:
		b.indented(n, 1, 4)
	case atom.Pre, atom.Listing, atom.Xmp, atom.Plaintext:
		b.block(1)
		b.pre++
		b.children(n)
		b.pre--
		b.block(1)
	case atom.Ul, atom.Ol, atom.Menu, atom.Dir:
		b.list(n)
	case atom.Li:
		b.item(n)
	case atom.Dl:
		b.blockOf(n, 1)
	case atom.Dt:
		b.block(0)
		b.styled(n, Bold)
		b.block(0)
	case atom.Dd:
		b.indented(n, 0, 4)
	case atom.Br:
		b.lineBreak()
	case atom.Hr:
		b.rule()
	case atom.A:
		b.anchorElement(n)
	case atom.B, atom.Strong:
		b.styled(n, Bold)
	case atom.Img:
		b.image(n)
	case atom.Table:
		b.block(0)
		b.table(n)
		b.block(0)
	case atom.Div, atom.Address, atom.Article, atom.Aside, atom.Footer,
		atom.Header, atom.Main, atom.Nav, atom.Section, atom.Figure,
		atom.Figcaption, atom.Form, atom.Fieldset, atom.Details,
		atom.Summary, atom.Center, atom.Legend, atom.Caption, atom.Tr,
		atom.Noscript:
		b.blockOf(n, 0)
	case atom.Td, atom.Th:
		// Cells outside a table: keep them apart as words.
		b.space = true
		b.children(n)
		b.space = true
	default:
		b.children(n)
	}
}

func (b *builder) rule() {
	b.block(0)
	n := max(b.width-b.indent, 1)
	if b.measure {
		// A rule fills whatever width it gets; it asks for none.
		n = 1
	}
	b.startLine()
	b.cur = append(b.cur, cellsOf(strings.Repeat("-", n), 0, 0)...)
	b.flush()
	b.block(0)
}

func (b *builder) blockOf(n *html.Node, margin int) {
	b.block(margin)
	b.children(n)
	b.block(margin)
}

func (b *builder) indented(n *html.Node, margin, by int) {
	b.block(margin)
	b.indent += by
	b.children(n)
	b.block(margin)
	b.indent -= by
}

func (b *builder) styled(n *html.Node, s Style) {
	saved := b.style
	b.style |= s
	b.children(n)
	b.style = saved
}

func (b *builder) anchorElement(n *html.Node) {
	b.anchor(attr(n, "name"))
	href, ok := "", false
	for _, a := range n.Attr {
		if a.Key == "href" {
			href, ok = a.Val, true
		}
	}
	if !ok || b.measure {
		b.children(n)
		return
	}
	saved := b.link
	b.link = b.r.link(href)
	b.children(n)
	b.link = saved
}

func (b *builder) list(n *html.Node) {
	margin := 0
	if len(b.lists) == 0 {
		margin = 1
	}
	start := 1
	if v, err := strconv.Atoi(attr(n, "start")); err == nil {
		start = v
	}
	b.block(margin)
	b.lists = append(b.lists, list{ordered: n.DataAtom == atom.Ol, next: start})
	b.indent += 4
	b.children(n)
	b.indent -= 4
	b.lists = b.lists[:len(b.lists)-1]
	b.block(margin)
}

var bullets = []string{"*", "o", "+", "#"}

func (b *builder) item(n *html.Node) {
	b.block(0)
	if len(b.lists) == 0 {
		b.indent += 4
		defer func() { b.indent -= 4 }()
		b.lists = append(b.lists, list{})
		defer func() { b.lists = b.lists[:len(b.lists)-1] }()
	}
	l := &b.lists[len(b.lists)-1]
	mark := bullets[(len(b.lists)-1)%len(bullets)]
	if l.ordered {
		if v, err := strconv.Atoi(attr(n, "value")); err == nil {
			l.next = v
		}
		mark = strconv.Itoa(l.next) + "."
		l.next++
	}
	b.marker = cellsOf(mark+" ", 0, 0)
	b.children(n)
	if b.marker != nil {
		// An empty item still shows its marker.
		b.startLine()
		b.flush()
	}
	b.block(0)
}

func (b *builder) image(n *html.Node) {
	alt := strings.TrimSpace(attr(n, "alt"))
	if alt == "" && b.link != 0 {
		alt = "[image]"
	}
	if alt != "" {
		b.text(alt)
	}
}

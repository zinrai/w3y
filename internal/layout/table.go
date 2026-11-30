package layout

import (
	"strconv"

	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
)

type tableCell struct {
	n    *html.Node
	col  int
	span int
	th   bool
}

// table follows w3m's table.c in spirit: size every cell twice (narrowest
// and widest), share the width, then render the cells side by side.
// Rowspan is not honored: each cell sits in its own row, which keeps the
// text readable at the cost of some alignment.
func (b *builder) table(n *html.Node) {
	if caption := child(n, atom.Caption); caption != nil {
		b.blockOf(caption, 0)
	}
	rows := tableRows(n)
	ncols := columnCount(rows)
	if ncols == 0 {
		return
	}
	// No rules for border tables: they only decorate, and a space between
	// columns reads as well.
	const sep = 1
	mins, maxs := b.columnWidths(rows, ncols, sep)
	visible := 0
	for _, m := range maxs {
		if m > 0 {
			visible++
		}
	}
	if visible == 0 {
		return
	}
	widths := share(mins, maxs, b.width-b.indent-sep*(visible-1))
	pos := columnPositions(widths, sep)
	total := pos[ncols] - sep
	if b.measure {
		b.maxWord = max(b.maxWord, b.indent+sum(mins)+sep*(visible-1))
	}
	for _, row := range rows {
		for _, l := range b.tableRow(row, pos, sep, total) {
			b.emit(l)
		}
	}
}

func child(n *html.Node, a atom.Atom) *html.Node {
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.DataAtom == a {
			return c
		}
	}
	return nil
}

// tableRows looks into thead, tbody and tfoot, not into the cells: a
// table inside a cell has rows of its own.
func tableRows(n *html.Node) [][]tableCell {
	var rows [][]tableCell
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		switch c.DataAtom {
		case atom.Thead, atom.Tbody, atom.Tfoot:
			rows = append(rows, tableRows(c)...)
		case atom.Tr:
			rows = append(rows, rowCells(c))
		}
	}
	return rows
}

func columnCount(rows [][]tableCell) int {
	n := 0
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		last := row[len(row)-1]
		n = max(n, last.col+last.span)
	}
	return n
}

func rowCells(tr *html.Node) []tableCell {
	var row []tableCell
	col := 0
	for c := tr.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode || (c.DataAtom != atom.Td && c.DataAtom != atom.Th) {
			continue
		}
		span, err := strconv.Atoi(attr(c, "colspan"))
		if err != nil || span < 1 {
			span = 1
		}
		span = min(span, 64)
		row = append(row, tableCell{n: c, col: col, span: span, th: c.DataAtom == atom.Th})
		col += span
	}
	return row
}

func (b *builder) columnWidths(rows [][]tableCell, ncols, sep int) ([]int, []int) {
	mins := make([]int, ncols)
	maxs := make([]int, ncols)
	var spanning []tableCell
	for _, c := range allCells(rows) {
		if c.span > 1 {
			spanning = append(spanning, c)
			continue
		}
		lo, hi := b.r.measureCell(c)
		mins[c.col] = max(mins[c.col], lo)
		maxs[c.col] = max(maxs[c.col], hi)
	}
	for _, c := range spanning {
		lo, hi := b.r.measureCell(c)
		last := c.col + c.span - 1
		gaps := sep * (c.span - 1)
		mins[last] += max(lo-sum(mins[c.col:last+1])-gaps, 0)
		maxs[last] += max(hi-sum(maxs[c.col:last+1])-gaps, 0)
	}
	for i := range maxs {
		maxs[i] = max(maxs[i], mins[i])
	}
	return mins, maxs
}

func allCells(rows [][]tableCell) []tableCell {
	var cells []tableCell
	for _, row := range rows {
		cells = append(cells, row...)
	}
	return cells
}

const unlimited = 1 << 20

func (r *renderer) measureCell(c tableCell) (int, int) {
	if m, ok := r.sizes[c.n]; ok {
		return m[0], m[1]
	}
	sb := r.newBuilder(unlimited, true)
	if c.th {
		sb.style = Bold
	}
	sb.children(c.n)
	widest := 0
	for _, l := range sb.finish() {
		widest = max(widest, len(l.Cells))
	}
	r.sizes[c.n] = [2]int{sb.maxWord, widest}
	return sb.maxWord, widest
}

func share(mins, maxs []int, avail int) []int {
	lo, hi := sum(mins), sum(maxs)
	if hi <= avail {
		return maxs
	}
	if lo >= avail {
		return mins
	}
	w := make([]int, len(mins))
	for i := range w {
		w[i] = mins[i] + (maxs[i]-mins[i])*(avail-lo)/(hi-lo)
	}
	return w
}

// columnPositions gives each column's start offset; a hidden (empty)
// column takes no separator. pos[len(widths)] is the total width plus sep.
func columnPositions(widths []int, sep int) []int {
	pos := make([]int, len(widths)+1)
	x := 0
	for i, w := range widths {
		pos[i] = x
		if w > 0 {
			x += w + sep
		}
	}
	pos[len(widths)] = x
	return pos
}

func (b *builder) tableRow(row []tableCell, pos []int, sep, total int) []Line {
	var blocks [][]Line
	height := 0
	for _, c := range row {
		w := pos[c.col+c.span] - pos[c.col] - sep
		if w <= 0 {
			blocks = append(blocks, nil)
			continue
		}
		lines := b.cellLines(c, w)
		blocks = append(blocks, lines)
		height = max(height, len(lines))
	}
	out := make([]Line, height)
	for y := range out {
		out[y].Cells = spaces(b.indent + total)
	}
	for i, c := range row {
		for y, l := range blocks[i] {
			copy(out[y].Cells[b.indent+pos[c.col]:], l.Cells)
			out[y].Anchors = append(out[y].Anchors, l.Anchors...)
		}
	}
	for y := range out {
		out[y].Cells = trimRight(out[y].Cells)
	}
	return out
}

func (b *builder) cellLines(c tableCell, w int) []Line {
	sb := b.r.newBuilder(w, b.measure)
	sb.style, sb.link = b.style, b.link
	if c.th {
		sb.style |= Bold
	}
	sb.anchor(attr(c.n, "id"))
	sb.children(c.n)
	lines := sb.finish()
	if len(lines) == 0 && len(sb.anchors) > 0 {
		lines = []Line{{Anchors: sb.anchors}}
	}
	return lines
}

func spaces(n int) []Cell {
	cs := make([]Cell, n)
	for i := range cs {
		cs[i] = Cell{R: ' '}
	}
	return cs
}

func trimRight(cs []Cell) []Cell {
	for len(cs) > 0 && cs[len(cs)-1].R == ' ' && cs[len(cs)-1].Link == 0 {
		cs = cs[:len(cs)-1]
	}
	return cs
}

func sum(xs []int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

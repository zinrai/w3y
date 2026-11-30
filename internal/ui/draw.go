package ui

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"

	"github.com/zinrai/w3y/internal/layout"
)

var (
	statusStyle = tcell.StyleDefault.Reverse(true)
	linkColor   = tcell.ColorBlue
)

func (a *App) draw() {
	s := a.screen
	s.Clear()
	sw, sh := s.Size()
	y0 := 0
	if len(a.tabs) > 1 {
		a.drawTabs(sw)
		y0 = 1
	}
	w, h := a.contentSize()
	t := a.tab()
	p := t.page()
	if p != nil {
		// Laid out here, not on resize: a tab in the background learns the
		// width only when it is shown.
		if p.width != w {
			p.layout(w)
			p.clamp(h)
		}
		p.followCursor(sw)
		a.drawPage(p, y0, sw, h)
	}
	if t.empty() {
		put(s, 0, y0, sw, "Press U to open a URL, q to quit.", tcell.StyleDefault)
	}
	a.drawStatus(p, sh-1, sw)
	switch {
	case a.prompt != nil:
	case p != nil:
		s.ShowCursor(p.col-p.left, y0+p.line-p.top)
	default:
		s.HideCursor()
	}
	s.Show()
}

func (a *App) drawTabs(sw int) {
	x := 0
	for i, t := range a.tabs {
		st := tcell.StyleDefault.Reverse(true)
		if i == a.active {
			st = tcell.StyleDefault.Bold(true)
		}
		label := "[" + truncate(t.title(), 20) + "]"
		x = put(a.screen, x, 0, sw, label, st)
		if x >= sw {
			return
		}
		x = put(a.screen, x, 0, sw, " ", tcell.StyleDefault)
	}
}

func (a *App) drawPage(p *page, y0, sw, h int) {
	cur := p.currentLink()
	for y := 0; y < h && p.top+y < len(p.doc.Lines); y++ {
		a.drawLine(p.doc.Lines[p.top+y].Cells, y0+y, p.left, sw, cur)
	}
}

func (a *App) drawLine(cells []layout.Cell, row, left, sw, cur int) {
	for x := left; x < len(cells) && x-left < sw; x++ {
		// No cell for a continuation: the wide rune before it covers it.
		if cells[x].R == 0 {
			continue
		}
		a.screen.SetContent(x-left, row, cells[x].R, nil, cellStyle(cells[x], cur))
	}
}

func cellStyle(c layout.Cell, current int) tcell.Style {
	st := tcell.StyleDefault.Bold(c.Style&layout.Bold != 0)
	if c.Link != 0 {
		st = st.Foreground(linkColor)
		if c.Link == current {
			st = st.Reverse(true)
		}
	}
	return st
}

func (a *App) drawStatus(p *page, y, sw int) {
	for x := range sw {
		a.screen.SetContent(x, y, ' ', nil, statusStyle)
	}
	if a.prompt != nil {
		a.drawPrompt(y, sw)
		return
	}
	text := a.msg
	t := a.tab()
	if text == "" && t.loading != 0 {
		text = "Loading " + t.url() + " ..."
	}
	if text == "" && p != nil {
		text = p.linkAt()
	}
	if text == "" {
		text = t.title()
	}
	right := ""
	if p != nil {
		mode := "page"
		if p.reading() {
			mode = "reader"
		}
		right = fmt.Sprintf(" [%s] %d/%d", mode, p.line+1, len(p.doc.Lines))
	}
	put(a.screen, 0, y, sw-uniseg.StringWidth(right), text, statusStyle)
	put(a.screen, sw-uniseg.StringWidth(right), y, sw, right, statusStyle)
}

// put writes s from x, stopping before limit, and returns the next column.
func put(s tcell.Screen, x, y, limit int, str string, st tcell.Style) int {
	for _, r := range str {
		w := uniseg.StringWidth(string(r))
		if w == 0 {
			continue
		}
		if x+w > limit {
			return limit
		}
		s.SetContent(x, y, r, nil, st)
		x += w
	}
	return x
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

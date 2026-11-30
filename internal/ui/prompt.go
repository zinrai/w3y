package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/uniseg"
)

// prompt is a one-line input on the status line. It edits only at the
// end: U starts from the current URL, so Backspace and Ctrl-U cover the
// edits a URL needs.
type prompt struct {
	label string
	buf   []rune
	done  func(string)
}

func (a *App) ask(label, initial string, done func(string)) {
	a.prompt = &prompt{label: label, buf: []rune(initial), done: done}
}

func (a *App) promptKey(ev *tcell.EventKey) {
	p := a.prompt
	switch ev.Key() {
	case tcell.KeyEnter:
		a.prompt = nil
		p.done(string(p.buf))
	case tcell.KeyEsc:
		a.prompt = nil
	case tcell.KeyBackspace:
		if len(p.buf) > 0 {
			p.buf = p.buf[:len(p.buf)-1]
		}
	case tcell.KeyCtrlU:
		p.buf = p.buf[:0]
	case tcell.KeyRune:
		p.buf = append(p.buf, ev.Rune())
	}
}

// drawPrompt shows the tail of a long input so the cursor stays visible.
func (a *App) drawPrompt(y, sw int) {
	p := a.prompt
	x := put(a.screen, 0, y, sw, p.label, statusStyle)
	start := 0
	for uniseg.StringWidth(string(p.buf[start:])) > sw-x-1 {
		start++
	}
	cx := put(a.screen, x, y, sw, string(p.buf[start:]), statusStyle)
	a.screen.ShowCursor(cx, y)
}

package ui

import (
	"net/url"

	"github.com/gdamore/tcell/v2"

	"github.com/zinrai/w3y/internal/fetch"
)

// key dispatches one key press. Bindings follow w3m where w3m has one.
func (a *App) key(ev *tcell.EventKey) {
	if a.prompt != nil {
		a.promptKey(ev)
		return
	}
	a.msg = ""
	name := keyName(ev)
	if !a.pageKey(name) {
		a.browserKey(name)
	}
}

// keyName names a key as tcell does ("Down", "Ctrl-T"), or by its
// character. Matching on names, not on Key and Rune separately, keeps
// Ctrl-Q from also reading as the rune q.
func keyName(ev *tcell.EventKey) string {
	if ev.Key() == tcell.KeyRune {
		return string(ev.Rune())
	}
	return tcell.KeyNames[ev.Key()]
}

// pageKey handles the keys that move within the page shown.
func (a *App) pageKey(name string) bool {
	p := a.tab().page()
	if p == nil {
		return false
	}
	_, h := a.contentSize()
	switch name {
	case "j", "Down":
		p.cursorLine(1, h)
	case "k", "Up":
		p.cursorLine(-1, h)
	case " ", "PgDn":
		p.scroll(h, h)
	case "b", "PgUp":
		p.scroll(-h, h)
	case "g":
		p.cursorTo(0, h)
	case "G":
		p.cursorTo(-1, h)
	case "Tab":
		a.nextLink(p, 1, h)
	case "Backtab":
		a.nextLink(p, -1, h)
	case "Enter":
		a.follow(p.linkAt(), false)
	case "Ctrl-T":
		a.follow(p.linkAt(), true)
	default:
		return false
	}
	return true
}

func (a *App) browserKey(name string) {
	switch name {
	case "B":
		a.back()
	case "v":
		a.toggleMode()
	case "R":
		a.reload()
	case "U":
		a.askURL(false)
	case "T":
		a.askURL(true)
	case "{":
		a.switchTab(-1)
	case "}":
		a.switchTab(1)
	case "Ctrl-Q":
		a.closeTab()
	case "Ctrl-L":
		a.screen.Sync()
	case "c":
		a.msg = a.tab().url()
	case "q", "Q":
		a.quit = true
	}
}

func (a *App) nextLink(p *page, d, h int) {
	if !p.nextLink(d, h) {
		a.msg = "No more links"
	}
}

func (a *App) follow(link string, newTab bool) {
	if link == "" {
		a.msg = "No link here"
		return
	}
	u, err := url.Parse(link)
	if err != nil {
		a.msg = err.Error()
		return
	}
	a.open(u, newTab)
}

func (a *App) askURL(newTab bool) {
	label, initial := "Goto URL: ", a.tab().url()
	if newTab {
		label, initial = "Open in new tab: ", ""
	}
	a.ask(label, initial, func(s string) {
		u, err := fetch.ParseInput(s)
		if err != nil {
			a.msg = err.Error()
			return
		}
		a.open(u, newTab)
	})
}

// open is where every URL passes, so fetch.Check is the one place that
// knows which schemes work.
func (a *App) open(u *url.URL, newTab bool) {
	if err := fetch.Check(u); err != nil {
		a.msg = err.Error()
		return
	}
	if newTab {
		a.openTab(u)
		return
	}
	a.navigate(u)
}

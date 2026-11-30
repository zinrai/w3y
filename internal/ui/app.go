// Package ui runs the terminal browser: tabs, history, keys and drawing.
package ui

import (
	"context"
	"net/url"

	"github.com/gdamore/tcell/v2"
	"golang.org/x/net/html"

	"github.com/zinrai/w3y/internal/fetch"
	"github.com/zinrai/w3y/internal/reader"
	"github.com/zinrai/w3y/internal/session"
)

// App is the running browser: its tabs, the event loop and fetching.
type App struct {
	screen      tcell.Screen
	fetcher     *fetch.Fetcher
	ctx         context.Context
	sessionPath string

	tabs   []*tab
	active int
	gen    uint64

	msg     string
	prompt  *prompt
	quit    bool
	results chan *result
}

type result struct {
	tab       *tab
	gen       uint64
	requested *url.URL
	page      *fetch.Page
	article   *html.Node
	err       error
}

// Run restores the tabs saved in sessionPath, or asks for a URL when
// there are none, and runs until the user quits.
func Run(sessionPath string) error {
	s, err := session.Load(sessionPath)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	a := &App{fetcher: fetch.New(), ctx: ctx, sessionPath: sessionPath, results: make(chan *result)}
	for _, st := range s.Tabs {
		a.tabs = append(a.tabs, restoredTab(st))
	}
	a.active = s.Active
	if len(a.tabs) == 0 {
		a.tabs = []*tab{{}}
		a.askURL(false)
	}
	if a.screen, err = tcell.NewScreen(); err != nil {
		return err
	}
	if err := a.screen.Init(); err != nil {
		return err
	}
	defer a.screen.Fini()
	a.ensureLoaded(a.tab())
	a.loop()
	return a.saveSession()
}

// loop takes fetch results on a channel of its own, not through tcell's
// event queue: posting there can fail when the queue is full.
func (a *App) loop() {
	events := make(chan tcell.Event)
	go a.poll(events)
	for !a.quit {
		a.draw()
		select {
		case ev := <-events:
			a.event(ev)
		case r := <-a.results:
			a.loaded(r)
		}
	}
}

// poll stops when the screen is finished, without closing out: Run
// finishes the screen only after loop has returned, so no one is left
// to tell.
func (a *App) poll(out chan<- tcell.Event) {
	for ev := a.screen.PollEvent(); ev != nil; ev = a.screen.PollEvent() {
		out <- ev
	}
}

func (a *App) event(ev tcell.Event) {
	switch ev := ev.(type) {
	case *tcell.EventResize:
		a.screen.Sync()
	case *tcell.EventKey:
		a.key(ev)
	}
}

func (a *App) tab() *tab { return a.tabs[a.active] }

func (a *App) saveSession() error {
	s := &session.Session{}
	for i, t := range a.tabs {
		// An empty tab has nothing to restore; the next start asks again.
		if t.empty() {
			continue
		}
		if i == a.active {
			s.Active = len(s.Tabs)
		}
		t.sync()
		s.Tabs = append(s.Tabs, session.Tab{History: t.history, Index: t.index})
	}
	return session.Save(a.sessionPath, s)
}

// save keeps the session file current after every change, so a killed
// terminal loses nothing.
func (a *App) save() {
	if err := a.saveSession(); err != nil {
		a.msg = "Cannot save session: " + err.Error()
	}
}

func (a *App) contentSize() (int, int) {
	w, h := a.screen.Size()
	h--
	if len(a.tabs) > 1 {
		h--
	}
	// One column short of the screen, as w3m does: the cursor can then sit
	// after the last character without the terminal wrapping.
	return max(w-1, 10), max(h, 1)
}

func (a *App) load(t *tab) {
	a.gen++
	t.startLoad(a.gen)
	u, err := url.Parse(t.url())
	if err != nil {
		a.loaded(&result{tab: t, gen: a.gen, requested: &url.URL{}, err: err})
		return
	}
	go a.fetch(&result{tab: t, gen: a.gen, requested: u})
}

func (a *App) fetch(r *result) {
	r.page, r.err = a.fetcher.Fetch(a.ctx, r.requested)
	// Extracted here, off the event loop: a large page takes tens of
	// milliseconds.
	if r.err == nil && r.page.Node != nil {
		r.article = reader.Extract(r.page.Node, r.page.URL)
	}
	select {
	case a.results <- r:
	case <-a.ctx.Done():
	}
}

func (a *App) loaded(r *result) {
	if !r.tab.finishLoad(r.gen) {
		return
	}
	w, h := a.contentSize()
	r.tab.loaded(newPage(r.requested, r.page, r.article, r.err, w), h)
	a.save()
}

func (a *App) ensureLoaded(t *tab) {
	if !t.empty() && t.page() == nil && t.loading == 0 {
		a.load(t)
	}
}

// navigate opens u in the current tab. A jump within the page shown
// reuses it instead of fetching again.
func (a *App) navigate(u *url.URL) {
	t := a.tab()
	cur := t.page()
	t.push(u.String())
	if cur != nil && cur.err == nil && sameDocument(cur.url, u) {
		// A jump within the page keeps the mode it is read in.
		t.entry().Full = cur.full
		_, h := a.contentSize()
		t.show(cur, h)
		a.save()
		return
	}
	a.load(t)
}

func sameDocument(a, b *url.URL) bool {
	x, y := *a, *b
	x.Fragment, y.Fragment = "", ""
	return x.String() == y.String() && b.Fragment != ""
}

func (a *App) back() {
	t := a.tab()
	if !t.back() {
		a.msg = "No more history"
		return
	}
	if p := t.page(); p != nil {
		_, h := a.contentSize()
		t.show(p, h)
	} else {
		a.load(t)
	}
	a.save()
}

// toggleMode switches the current entry between the article and the full
// page, starting at the top: a position in one says nothing about the other.
func (a *App) toggleMode() {
	t := a.tab()
	p := t.page()
	if p == nil || p.err != nil {
		return
	}
	if p.article == nil {
		a.msg = "No article found on this page; showing the full page"
		return
	}
	e := t.entry()
	*e = session.Entry{URL: e.URL, Full: !e.Full}
	_, h := a.contentSize()
	t.show(p, h)
	a.save()
}

func (a *App) reload() {
	t := a.tab()
	if t.empty() {
		return
	}
	t.sync()
	a.load(t)
}

func (a *App) openTab(u *url.URL) {
	a.tab().sync()
	t := newTab(u.String())
	a.tabs = append(a.tabs[:a.active+1], append([]*tab{t}, a.tabs[a.active+1:]...)...)
	a.active++
	a.load(t)
	a.save()
}

func (a *App) switchTab(d int) {
	if len(a.tabs) < 2 {
		return
	}
	a.tab().sync()
	a.active = (a.active + d + len(a.tabs)) % len(a.tabs)
	a.ensureLoaded(a.tab())
	a.save()
}

func (a *App) closeTab() {
	if len(a.tabs) < 2 {
		a.msg = "Cannot close the last tab"
		return
	}
	a.tabs = append(a.tabs[:a.active], a.tabs[a.active+1:]...)
	a.active = min(a.active, len(a.tabs)-1)
	a.ensureLoaded(a.tab())
	a.save()
}

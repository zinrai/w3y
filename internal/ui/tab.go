package ui

import "github.com/zinrai/w3y/internal/session"

// tab is one tab's history. A tab with no history is the empty tab shown
// before any URL is entered.
type tab struct {
	history []session.Entry
	// pages parallels history; nil means not fetched yet.
	pages []*page
	index int
	// loading is the generation of the fetch running for the current
	// entry; 0 is none.
	loading uint64
}

func newTab(u string) *tab {
	return &tab{history: []session.Entry{{URL: u}}, pages: []*page{nil}}
}

func restoredTab(st session.Tab) *tab {
	return &tab{history: st.History, index: st.Index, pages: make([]*page, len(st.History))}
}

func (t *tab) empty() bool           { return len(t.history) == 0 }
func (t *tab) entry() *session.Entry { return &t.history[t.index] }

func (t *tab) page() *page {
	if t.empty() {
		return nil
	}
	return t.pages[t.index]
}

func (t *tab) url() string {
	if t.empty() {
		return ""
	}
	return t.entry().URL
}

func (t *tab) title() string {
	p := t.page()
	switch {
	case t.empty():
		return "New tab"
	case t.loading != 0 && p == nil:
		return "Loading..."
	case p != nil && p.doc.Title != "":
		return p.doc.Title
	}
	return t.entry().URL
}

// push makes u the current entry and drops the entries after the one
// being left.
func (t *tab) push(u string) {
	t.leave()
	keep := 0
	if !t.empty() {
		keep = t.index + 1
	}
	t.history = append(t.history[:keep], session.Entry{URL: u})
	t.pages = append(t.pages[:keep], nil)
	t.index = keep
}

// back keeps the forward entries in the session file but offers no way
// to walk them: reading rarely needs forward, and the next link followed
// drops them anyway.
func (t *tab) back() bool {
	if t.empty() || t.index == 0 {
		return false
	}
	t.leave()
	t.index--
	return true
}

// leave saves the position of the entry being left and forgets a fetch
// still running for it.
func (t *tab) leave() {
	t.sync()
	t.loading = 0
}

// sync copies the page position back into its history entry.
func (t *tab) sync() {
	if p := t.page(); p != nil {
		e := t.entry()
		e.Top, e.Line, e.Col = p.top, p.line, p.col
	}
}

func (t *tab) startLoad(gen uint64) { t.loading = gen }

// finishLoad reports whether a fetch of generation gen is still wanted.
func (t *tab) finishLoad(gen uint64) bool {
	if t.loading != gen {
		return false
	}
	t.loading = 0
	return true
}

// show makes p the current entry's page, placed as the entry says.
func (t *tab) show(p *page, h int) {
	t.pages[t.index] = p
	p.restore(*t.entry(), h)
}

// loaded shows a freshly fetched page and records where redirects led.
func (t *tab) loaded(p *page, h int) {
	if p.err == nil {
		t.entry().URL = p.url.String()
	}
	t.show(p, h)
}

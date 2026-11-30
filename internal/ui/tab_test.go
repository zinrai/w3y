package ui

import "testing"

func TestFirstURLInEmptyTabBecomesItsOnlyEntry(t *testing.T) {
	tb := &tab{}
	tb.push("https://a/")
	if len(tb.history) != 1 || tb.index != 0 || tb.url() != "https://a/" {
		t.Errorf("history %+v index %d", tb.history, tb.index)
	}
}

func TestNavigatingAfterBackDropsForwardHistory(t *testing.T) {
	tb := newTab("https://a/")
	tb.push("https://b/")
	tb.index = 0
	tb.push("https://c/")
	if len(tb.history) != 2 || tb.index != 1 || tb.url() != "https://c/" {
		t.Errorf("history %+v index %d", tb.history, tb.index)
	}
}

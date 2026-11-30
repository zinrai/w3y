package layout

import (
	"net/url"
	"slices"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

func render(t *testing.T, src string, width int) *Document {
	t.Helper()
	n, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	base, _ := url.Parse("https://example.com/dir/page.html")
	return Render(n, base, width)
}

func texts(d *Document) []string {
	var out []string
	for _, l := range d.Lines {
		out = append(out, l.String())
	}
	return out
}

func assertLines(t *testing.T, d *Document, want ...string) {
	t.Helper()
	if got := texts(d); !slices.Equal(got, want) {
		t.Errorf("lines:\n got %q\nwant %q", got, want)
	}
}

func TestWordsWrapAtWidth(t *testing.T) {
	d := render(t, "<p>one two three four five</p>", 10)
	assertLines(t, d, "one two", "three four", "five")
}

func TestNoLineExceedsWidth(t *testing.T) {
	d := render(t, "<p>"+strings.Repeat("abc ", 30)+strings.Repeat("x", 25)+"</p>", 12)
	for _, l := range d.Lines {
		if len(l.Cells) > 12 {
			t.Errorf("line %q is %d columns wide", l.String(), len(l.Cells))
		}
	}
}

func TestJapaneseWrapsBetweenCharacters(t *testing.T) {
	d := render(t, "<p>日本語の文章を折り返す</p>", 8)
	assertLines(t, d, "日本語の", "文章を折", "り返す")
}

func TestParagraphsAreSeparatedByOneBlankLine(t *testing.T) {
	d := render(t, "<p>a</p><p>b</p><h1>c</h1>", 20)
	assertLines(t, d, "a", "", "b", "", "c")
}

func TestPreKeepsSpacesAndNewlines(t *testing.T) {
	d := render(t, "<pre>a  b\n\tc</pre>", 20)
	assertLines(t, d, "a  b", "        c")
}

func TestListItemsGetMarkers(t *testing.T) {
	d := render(t, "<ul><li>x<ul><li>y</li></ul></li></ul><ol start=3><li>z</ol>", 20)
	assertLines(t, d, "  * x", "      o y", "", " 3. z")
}

func TestLinksResolveAgainstBase(t *testing.T) {
	d := render(t, `<a href="../other.html#s">go</a> <a href="https://x.org/">x</a>`, 20)
	want := []string{"https://example.com/other.html#s", "https://x.org/"}
	if !slices.Equal(d.Links, want) {
		t.Errorf("links %q, want %q", d.Links, want)
	}
	if c := d.Lines[0].Cells[0]; c.Link != 1 {
		t.Errorf("first cell %+v is not link 1", c)
	}
}

func TestBaseElementChangesResolution(t *testing.T) {
	d := render(t, `<head><base href="https://b.example/x/"></head><a href="y">y</a>`, 20)
	if !slices.Equal(d.Links, []string{"https://b.example/x/y"}) {
		t.Errorf("links %q", d.Links)
	}
}

func TestAnchorsMarkTheirLine(t *testing.T) {
	d := render(t, `<p>a</p><h2 id="sec">b</h2><p><a name="old">c</a></p>`, 20)
	if l, ok := d.AnchorLine("sec"); !ok || d.Lines[l].String() != "b" {
		t.Errorf("sec at %d %v", l, ok)
	}
	if l, ok := d.AnchorLine("old"); !ok || d.Lines[l].String() != "c" {
		t.Errorf("old at %d %v", l, ok)
	}
}

func TestScriptsAndHiddenContentAreSkipped(t *testing.T) {
	d := render(t, `<title>T</title><script>x()</script><style>p{}</style><p hidden>h</p><p>v</p>`, 20)
	assertLines(t, d, "v")
	if d.Title != "T" {
		t.Errorf("title %q", d.Title)
	}
}

func TestTableCellsSitSideBySide(t *testing.T) {
	d := render(t, `<table><tr><th>Name<td>Value</tr><tr><td>a<td>1</tr></table>`, 40)
	assertLines(t, d, "Name Value", "a    1")
}

func TestTableFitsWidthByWrappingCells(t *testing.T) {
	d := render(t, `<table><tr><td>aaa bbb ccc ddd<td>eee fff ggg hhh</tr></table>`, 17)
	for _, l := range d.Lines {
		if len(l.Cells) > 17 {
			t.Errorf("line %q is %d wide", l.String(), len(l.Cells))
		}
	}
	if len(d.Lines) < 2 {
		t.Errorf("cells did not wrap: %q", texts(d))
	}
}

func TestLayoutTableWithEmptyColumnsCollapses(t *testing.T) {
	d := render(t, `<table><tr><td></td><td>text</td><td></td></tr></table>`, 40)
	assertLines(t, d, "text")
}

func TestLinksInsideTablesKeepTheirTargets(t *testing.T) {
	d := render(t, `<table><tr><td><a href="/a">A</a><td><a href="/b">B</a></tr></table>`, 40)
	if !slices.Equal(d.Links, []string{"https://example.com/a", "https://example.com/b"}) {
		t.Errorf("links %q", d.Links)
	}
	cells := d.Lines[0].Cells
	if cells[0].Link != 1 || cells[2].Link != 2 {
		t.Errorf("cells %+v", cells)
	}
}

func TestFormControlsAreNotShown(t *testing.T) {
	d := render(t, `<form><label>Query <input name=q value=go></label> <select><option>A</select> <button>Send</button> <textarea>t</textarea></form>`, 40)
	assertLines(t, d, "Query")
}

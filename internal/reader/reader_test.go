package reader

import (
	"net/url"
	"strings"
	"testing"

	"golang.org/x/net/html"
)

const article = `<html><head><title>Kettle Notes - Example Site</title></head><body>
<nav><a href="/">Home</a> <a href="/about">About</a> <a href="/shop">Shop now</a></nav>
<aside class="sidebar"><h3>Popular</h3><ul><li><a href="/x">Other post</a></li></ul></aside>
<article><h1>Kettle Notes</h1>
<p>Water boils at a lower temperature on a mountain, because the air pressure is lower there. This
paragraph is long enough, with enough commas, to look like the body of an article to the scorer.</p>
<p>A second paragraph keeps going, adding detail about altitude, pressure, and the time it takes to
make tea, so that the extraction has real content to choose over the navigation.</p>
<p>Read the <a href="/more">follow-up</a>, which covers pressure cookers, sea level, and steam.</p>
</article>
<footer>Copyright Example Site. <a href="/privacy">Privacy</a></footer>
</body></html>`

func parse(t *testing.T, src string) *html.Node {
	t.Helper()
	n, err := html.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	return n
}

func render(n *html.Node) string {
	var sb strings.Builder
	html.Render(&sb, n)
	return sb.String()
}

func TestExtractKeepsTheArticleAndDropsTheChrome(t *testing.T) {
	u, _ := url.Parse("https://example.com/kettle")
	out := Extract(parse(t, article), u)
	if out == nil {
		t.Fatal("no article extracted")
	}
	got := render(out)
	for _, want := range []string{"Water boils", "second paragraph", "https://example.com/more"} {
		if !strings.Contains(got, want) {
			t.Errorf("extract lacks %q:\n%s", want, got)
		}
	}
	for _, unwanted := range []string{"Shop now", "Other post", "Privacy"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("extract keeps %q:\n%s", unwanted, got)
		}
	}
}

func TestExtractLeavesTheFullPageIntact(t *testing.T) {
	u, _ := url.Parse("https://example.com/kettle")
	doc := parse(t, article)
	before := render(doc)
	Extract(doc, u)
	if render(doc) != before {
		t.Error("the full page changed")
	}
}

func TestPageWithoutTextHasNoArticle(t *testing.T) {
	u, _ := url.Parse("https://example.com/")
	if out := Extract(parse(t, `<html><body><nav><img src=a.png></nav></body></html>`), u); out != nil {
		t.Errorf("got %s", render(out))
	}
}

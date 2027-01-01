package main
import("testing";"strings")
func TestDiscoverPages(t *testing.T){
 r:=strings.NewReader(`<a href="/pricing">price</a><a href="/submit#form">submit</a><a href="/submit">again</a><a href="https://other.example/pricing">external</a><a href="/faq">faq</a><a href="/blog">blog</a>`)
 p:=discoverPages("https://example.com/",r,2);if len(p)!=2||p[0].URL!="https://example.com/pricing"||p[1].URL!="https://example.com/submit"{t.Fatalf("%+v",p)}
}

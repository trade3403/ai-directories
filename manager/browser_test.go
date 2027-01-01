package main
import("context";"testing";"os";"net/url";"github.com/chromedp/chromedp")
func TestBrowserDOM(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit browser test required")}
 ctx,cancel:=chromedp.NewContext(context.Background());defer cancel()
 fixture:=`<html><title>Fixture</title><body><form><label for="email">Email</label><input id="email" name="email" type="email"><input type="hidden" value="secret"></form><script>document.body.append("Free listing. Badge is optional.")</script></body></html>`
 if e:=chromedp.Run(ctx,chromedp.Navigate("data:text/html,"+url.PathEscape(fixture)));e!=nil{t.Fatal(e)}
 p,e:=inspectLoadedDOM(ctx);if e!=nil||p.Forms!=1||len(p.Fields)!=1||p.Fields[0].Name!="email"{t.Fatalf("%+v %v",p,e)}
 if classifyPolicy(p.Text).State!="free_candidate_review"{t.Fatal(p.Text)}
}

package main
import("context";"os";"strings";"testing";"github.com/chromedp/chromedp")
func TestSubmissionBrowserIsolation(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit Chromium test")}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 p,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer p.Close()
 plan:=SubmissionPlan{ID:1,Session:strings.Repeat("a",32),State:"planned"}
 var first,second string
 fixture:="<html><body><input id='name'></body></html>"
 if e=p.withSubmissionFixture(ctx,plan,fixture,chromedp.Evaluate("document.querySelector('#name').value='first'; document.querySelector('#name').value",&first));e!=nil{t.Fatal(e)}
 plan.ID=2;plan.Session=strings.Repeat("b",32)
 if e=p.withSubmissionFixture(ctx,plan,fixture,chromedp.Evaluate("document.querySelector('#name').value",&second));e!=nil{t.Fatal(e)}
 if first!="first"||second!=""{t.Fatalf("fixture state leaked: %q %q",first,second)}
 plan.State="cancelled";if e=p.withSubmissionFixture(ctx,plan,fixture);e==nil{t.Fatal("cancelled plan accepted")}
}

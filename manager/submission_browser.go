package main
import("context";"fmt";"net/url";"time";"github.com/chromedp/chromedp")
// Only trusted local fixtures are accepted by internal callers. No live navigation or submission.
func(p *BrowserPool) withSubmissionFixture(ctx context.Context,plan SubmissionPlan,fixture string,actions ...chromedp.Action)error{
 if plan.ID<1||plan.State!="planned"||len(plan.Session)!=32{return fmt.Errorf("invalid planned session")}
 if len(fixture)>2<<20{return fmt.Errorf("fixture too large")}
 select{case p.slots<-struct{}{}:case <-ctx.Done():return ctx.Err();case <-p.ctx.Done():return p.ctx.Err()}
 defer func(){<-p.slots}()
 tab,closeTab:=chromedp.NewContext(p.ctx,chromedp.WithNewBrowserContext());defer closeTab()
 tab,timeout:=context.WithTimeout(tab,20*time.Second);defer timeout()
 stop:=context.AfterFunc(ctx,timeout);defer stop()
 if e:=chromedp.Run(tab,chromedp.Navigate("data:text/html,"+url.PathEscape(fixture)));e!=nil{return e}
 return chromedp.Run(tab,actions...)
}

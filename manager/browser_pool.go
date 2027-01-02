package main
import("context";"fmt";"net/url";"time";"github.com/chromedp/chromedp")
type BrowserPool struct{ctx context.Context;cancel context.CancelFunc;slots chan struct{}}
func newBrowserPool(parent context.Context,maxTabs int)(*BrowserPool,error){
 if maxTabs<1||maxTabs>3{return nil,fmt.Errorf("max tabs must be 1..3")}
 var last error
 for attempt:=0;attempt<2;attempt++{if e:=parent.Err();e!=nil{return nil,e};p,e:=startBrowserPool(parent,maxTabs);if e==nil{return p,nil};last=e;if attempt==0{select{case <-parent.Done():return nil,parent.Err();case <-time.After(time.Second):}}};return nil,fmt.Errorf("browser startup failed after two attempts: %w",last)
}
func startBrowserPool(parent context.Context,maxTabs int)(*BrowserPool,error){
 if maxTabs<1||maxTabs>3{return nil,fmt.Errorf("max tabs must be 1..3")}
 opts:=append([]chromedp.ExecAllocatorOption{},chromedp.DefaultExecAllocatorOptions[:]...)
 opts=append(opts,chromedp.WSURLReadTimeout(60*time.Second))
 alloc,closeAlloc:=chromedp.NewExecAllocator(parent,opts...)
 ctx,cancel:=chromedp.NewContext(alloc)
 closeAll:=func(){cancel();closeAlloc()}
 if e:=chromedp.Run(ctx);e!=nil{closeAll();return nil,e}
 return &BrowserPool{ctx:ctx,cancel:closeAll,slots:make(chan struct{},maxTabs)},nil
}
func(p *BrowserPool) Close(){p.cancel()}
// InspectFixture accepts trusted offline fixtures only; external navigation is not exposed.
func(p *BrowserPool) InspectFixture(ctx context.Context,fixture string)(BrowserInspection,error){
 select{case p.slots<-struct{}{}:case <-ctx.Done():return BrowserInspection{},ctx.Err();case <-p.ctx.Done():return BrowserInspection{},p.ctx.Err()}
 defer func(){<-p.slots}()
 tab,closeTab:=chromedp.NewContext(p.ctx);defer closeTab()
 tab,timeout:=context.WithTimeout(tab,20*time.Second);defer timeout()
 stop:=context.AfterFunc(ctx,timeout);defer stop()
 if e:=chromedp.Run(tab,chromedp.Navigate("data:text/html,"+url.PathEscape(fixture)));e!=nil{return BrowserInspection{},e}
 return inspectLoadedDOM(tab)
}

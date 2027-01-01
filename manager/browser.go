package main
import("context";"time";"github.com/chromedp/chromedp")
type BrowserField struct{Tag string `json:"tag"`;Type string `json:"type"`;Name string `json:"name"`;Label string `json:"label"`}
type BrowserInspection struct{Title string `json:"title"`;Text string `json:"text"`;Fields []BrowserField `json:"fields"`;Forms int `json:"forms"`}
const inspectDOM = `(() => ({title:document.title,text:(document.body?.innerText||"").slice(0,100000),forms:document.forms.length,fields:Array.from(document.querySelectorAll("input,textarea,select")).filter(e=>e.type!=="hidden"&&e.getClientRects().length).slice(0,100).map(e=>({tag:e.tagName.toLowerCase(),type:e.type||"",name:e.name||"",label:e.labels?.[0]?.innerText||e.getAttribute("aria-label")||e.placeholder||""}))}))()`
// inspectLoadedDOM only inspects a page already loaded by the caller.
// Public network navigation is not enabled until browser egress controls are implemented.
func inspectLoadedDOM(ctx context.Context)(BrowserInspection,error){
 var out BrowserInspection
 ctx,cancel:=context.WithTimeout(ctx,15*time.Second);defer cancel()
 e:=chromedp.Run(ctx,chromedp.Evaluate(inspectDOM,&out));return out,e
}

package main
import("context";"encoding/json";"fmt";"github.com/chromedp/chromedp")
type FillResult struct{Mapped,Filled int;Mappings []FieldMapping; Screenshot []byte `json:"-"`}
func(p *BrowserPool) fillSubmissionFixture(ctx context.Context,plan SubmissionPlan,fixture string,fields PromotionFields)(FillResult,error){
 var result FillResult
 e:=p.withSubmissionFixture(ctx,plan,fixture,chromedp.ActionFunc(func(tab context.Context)error{
 inspection,e:=inspectLoadedDOM(tab);if e!=nil{return e}
 result.Mappings=mapPromotionFields(inspection.Fields,fields)
 for _,m:=range result.Mappings{if m.Reason=="exact_field_rule"{result.Mapped++}}
 raw,e:=json.Marshal(result.Mappings);if e!=nil{return e}
 // Same visible field ordering as inspectDOM; no clicks, events or form submission.
 script:=`(() => {const fields=Array.from(document.querySelectorAll("input,textarea,select")).filter(e=>e.type!=="hidden"&&e.getClientRects().length).slice(0,100);let count=0;for(const m of `+string(raw)+`){if(m.Reason!=="exact_field_rule")continue;const e=fields[m.Index];if(!e||e.name!==m.Name||e.disabled||e.readOnly||!["INPUT","TEXTAREA"].includes(e.tagName)||(e.tagName==="INPUT"&&!["text","url"].includes(e.type))||(e.maxLength>=0&&m.Value.length>e.maxLength))continue;e.value=m.Value;if(e.value===m.Value)count++;}return count;})()`
 if e=chromedp.Run(tab,chromedp.Evaluate(script,&result.Filled));e!=nil{return e}
 if result.Filled!=result.Mapped{return fmt.Errorf("mapped fields failed readback or constraints")};return chromedp.Run(tab,chromedp.CaptureScreenshot(&result.Screenshot))
 }))
 return result,e
}

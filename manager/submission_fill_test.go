package main
import("context";"os";"strings";"testing")
func TestSubmissionFixtureFill(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit Chromium test")}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 p,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer p.Close()
 plan:=SubmissionPlan{ID:1,Session:strings.Repeat("a",32),State:"planned"}
 fields:=PromotionFields{Title:"Photo editor",Website:"https://example.com/",ShortDescription:"Edit photos",LongDescription:"Edit photos online."}
 fixture:=`<form><input name="product_name"><input type="url" name="website_url"><textarea name="short_description"></textarea><textarea name="description"></textarea><input type="password" name="password"><button type="submit">Submit</button></form>`
 r,e:=p.fillSubmissionFixture(ctx,plan,fixture,fields);if e!=nil||r.Mapped!=4||r.Filled!=4{t.Fatalf("%+v %v",r,e)}
 r,e=p.fillSubmissionFixture(ctx,plan,`<input name="product_name" maxlength="2">`,fields);if e==nil||r.Filled!=0{t.Fatalf("%+v %v",r,e)}
}

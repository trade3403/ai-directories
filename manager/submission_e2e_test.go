package main
import("os";"context";"encoding/json";"path/filepath";"testing";"time")
func TestSubmissionBrowserEndToEnd(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit Chromium integration test")}
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"auth.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"})
 if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 id,e:=createReviewedDraft(ctx,db,"fixture",s.ID,1,PromotionLimits{120,100,1000},"en",0,nil);if e!=nil{t.Fatal(e)}
 if e=decidePromotionReview(ctx,db,id,true);e!=nil{t.Fatal(e)}
 p,e:=createSubmissionPlan(ctx,db,id,true);if e!=nil{t.Fatal(e)}
 now:=time.Now()
 if e=authorizeSubmissionPlan(ctx,db,p.ID,"fixture-admin",now,time.Hour);e!=nil{t.Fatal(e)}
 if e=recordSubmissionEligibility(ctx,db,p.ID,SubmissionEligibility{Free:true,NoReciprocal:true,NoBadge:true,Evidence:"fixture",Actor:"fixture-admin"},now);e!=nil{t.Fatal(e)}
 pool,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer pool.Close()
 fixture:=`<form><input name="product_name"><input type="url" name="website_url"><textarea name="short_description"></textarea><textarea name="description"></textarea><input type="password" name="password"></form>`
 r,e:=runSubmissionDryRun(ctx,db,p.ID,true,fixture,pool.fillSubmissionFixture);if e!=nil||r.Mapped!=4||r.Filled!=4{t.Fatalf("%+v %v",r,e)}
 if _,e=runSubmissionDryRun(ctx,db,p.ID,true,fixture,pool.fillSubmissionFixture);e==nil{t.Fatal("duplicate browser execution accepted")}
 var size int;var digest string;if e=db.QueryRow("SELECT length(png),sha256 FROM submission_screenshots WHERE plan_id=?",p.ID).Scan(&size,&digest);e!=nil||size<1||len(digest)!=64{t.Fatalf("screenshot %d %s %v",size,digest,e)}
 if path:=os.Getenv("SUBMISSION_SCREENSHOT_PATH");path!=""{if e=os.WriteFile(path,r.Screenshot,0600);e!=nil{t.Fatal(e)}}
 var state string;if e=db.QueryRow("SELECT state FROM submission_results WHERE plan_id=?",p.ID).Scan(&state);e!=nil||state!="dry_run_passed"{t.Fatalf("%s %v",state,e)}
}

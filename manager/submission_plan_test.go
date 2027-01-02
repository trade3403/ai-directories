package main
import("context";"encoding/json";"path/filepath";"testing")
func TestSubmissionPlan(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"plan.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"})
 if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 id,e:=createReviewedDraft(ctx,db,"fixture",s.ID,1,PromotionLimits{120,100,1000},"en",0,nil);if e!=nil{t.Fatal(e)}
 if _,e=createSubmissionPlan(ctx,db,id,true);e==nil{t.Fatal("pending review accepted")}
 if e=decidePromotionReview(ctx,db,id,true);e!=nil{t.Fatal(e)}
 if _,e=createSubmissionPlan(ctx,db,id,false);e==nil{t.Fatal("disabled plan accepted")}
 p,e:=createSubmissionPlan(ctx,db,id,true);if e!=nil||p.State!="planned"||len(p.Session)!=32{t.Fatalf("%+v %v",p,e)}
 q,e:=createSubmissionPlan(ctx,db,id,true);if e!=nil||p!=q{t.Fatalf("%+v %v",q,e)}
}

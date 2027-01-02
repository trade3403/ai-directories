package main
import("context";"encoding/json";"path/filepath";"testing";"time")
func TestSubmissionAccount(t *testing.T){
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
 if _,e=registerSubmissionAccount(ctx,db,s.ID,1,"plaintext-password",now,time.Hour);e==nil{t.Fatal("invalid reference accepted")}
 account,e:=registerSubmissionAccount(ctx,db,s.ID,1,"vault:fixture",now,time.Hour);if e!=nil{t.Fatal(e)}
 ref,e:=submissionAccountReference(ctx,db,p.ID,account,now);if e!=nil||ref!="vault:fixture"{t.Fatalf("%q %v",ref,e)}
 if _,e=submissionAccountReference(ctx,db,p.ID,account,now.Add(time.Hour));e==nil{t.Fatal("expired account accepted")}
 if e=revokeSubmissionAccount(ctx,db,account);e!=nil{t.Fatal(e)}
 if _,e=submissionAccountReference(ctx,db,p.ID,account,now);e==nil{t.Fatal("revoked account accepted")}
}

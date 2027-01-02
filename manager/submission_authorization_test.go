package main
import("context";"encoding/json";"path/filepath";"testing";"time")
func TestSubmissionAuthorization(t *testing.T){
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
 if e=checkSubmissionAuthorization(ctx,db,p.ID,now);e==nil{t.Fatal("unauthorized")}
 if e=authorizeSubmissionPlan(ctx,db,p.ID,"fixture-admin",now,time.Hour);e!=nil{t.Fatal(e)}
 if e=checkSubmissionAuthorization(ctx,db,p.ID,now);e!=nil{t.Fatal(e)}
 if e=checkSubmissionAuthorization(ctx,db,p.ID,now.Add(time.Hour));e==nil{t.Fatal("expired")}
 if e=checkSubmissionEligibility(ctx,db,p.ID,now);e==nil{t.Fatal("free signal alone accepted")}
 v:=SubmissionEligibility{Free:true,NoReciprocal:true,NoBadge:false,Evidence:"fixture review",Actor:"fixture-admin"}
 if e=recordSubmissionEligibility(ctx,db,p.ID,v,now);e!=nil{t.Fatal(e)}
 if e=checkSubmissionEligibility(ctx,db,p.ID,now);e==nil{t.Fatal("badge requirement accepted")}
 v.NoBadge=true;if e=recordSubmissionEligibility(ctx,db,p.ID,v,now);e!=nil{t.Fatal(e)}
 if e=checkSubmissionEligibility(ctx,db,p.ID,now);e!=nil{t.Fatal(e)}
 if e=claimSubmission(ctx,db,p.ID,now,false);e==nil{t.Fatal("disabled claim accepted")}
 results:=make(chan error,8)
 for i:=0;i<8;i++{go func(){results<-claimSubmission(ctx,db,p.ID,now,true)}()}
 winners:=0;for i:=0;i<8;i++{if <-results==nil{winners++}}
 if winners!=1{t.Fatalf("claim winners=%d",winners)}
 if e=recordSubmissionDryRun(ctx,db,p.ID,"dry_run_passed","fixture readback",now);e!=nil{t.Fatal(e)}
 if e=recordSubmissionDryRun(ctx,db,p.ID,"dry_run_failed","overwrite",now);e==nil{t.Fatal("terminal outcome overwritten")}
 if e=recordSubmissionDryRun(ctx,db,p.ID,"published","fixture",now);e==nil{t.Fatal("false publication accepted")}
 if e=claimSubmission(ctx,db,p.ID,now,true);e==nil{t.Fatal("duplicate claim accepted")}
 if e=recordSubmissionEligibility(ctx,db,p.ID,v,now.Add(-25*time.Hour));e!=nil{t.Fatal(e)}
 if e=checkSubmissionEligibility(ctx,db,p.ID,now);e==nil{t.Fatal("stale evidence accepted")}
 if e=revokeSubmissionAuthorization(ctx,db,p.ID);e!=nil{t.Fatal(e)}
 if e=checkSubmissionAuthorization(ctx,db,p.ID,now);e==nil{t.Fatal("revoked")}
}

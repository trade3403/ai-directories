package main
import("context";"encoding/json";"path/filepath";"testing")
func TestPromotionApproval(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"approval.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 p:=SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"}
 b,_:=json.Marshal(p);if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 id,e:=createReviewedDraft(ctx,db,"fixture",s.ID,1,PromotionLimits{120,100,1000},"en",0,nil);if e!=nil{t.Fatal(e)}
 if _,e=approvedPromotion(ctx,db,id);e==nil{t.Fatal("pending draft accepted")}
 if e=decidePromotionReview(ctx,db,id,true);e!=nil{t.Fatal(e)}
 if _,e=approvedPromotion(ctx,db,id);e!=nil{t.Fatal(e)}
 if e=decidePromotionReview(ctx,db,id,false);e==nil{t.Fatal("terminal review changed")}
 p.Description="Changed description";b,_=json.Marshal(p);if _,e=db.Exec("UPDATE site_profiles SET profile_json=? WHERE site_id=?",string(b),s.ID);e!=nil{t.Fatal(e)}
 if _,e=approvedPromotion(ctx,db,id);e==nil{t.Fatal("stale source accepted")}
 p.Description="Edit photos online.";b,_=json.Marshal(p);if _,e=db.Exec("UPDATE site_profiles SET profile_json=? WHERE site_id=?",string(b),s.ID);e!=nil{t.Fatal(e)}
 if _,e=db.Exec("UPDATE directories SET policy='blocked_signal' WHERE id=1");e!=nil{t.Fatal(e)}
 if _,e=approvedPromotion(ctx,db,id);e==nil{t.Fatal("blocked policy accepted")}
}

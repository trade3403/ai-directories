package main
import("context";"encoding/json";"path/filepath";"testing";"time")
func TestPromotionReview(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"review.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"})
 if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 l:=PromotionLimits{120,100,1000}
 if _,e=createReviewedDraft(ctx,db,"no-provider",s.ID,1,l,"zh",0,nil);e==nil{t.Fatal("translation without provider")}
 if e=setBudgetLimit(ctx,db,0,100);e!=nil{t.Fatal(e)};if e=setBudgetLimit(ctx,db,s.ID,100);e!=nil{t.Fatal(e)}
 id,e:=createReviewedDraft(ctx,db,"translation-fixture",s.ID,1,l,"zh",50,func(_ context.Context,d PromotionDraft,_ PromotionLimits,_ int64)(PromotionFields,int64,error){return PromotionFields{Title:"图片编辑器",ShortDescription:"在线编辑图片",LongDescription:"在线编辑图片",Website:d.Website,Language:d.Language},20,nil});if e!=nil{t.Fatal(e)}
 var state,lang string;if e=db.QueryRow("SELECT state,language FROM promotion_reviews WHERE id=?",id).Scan(&state,&lang);e!=nil||state!="pending"||lang!="zh"{t.Fatalf("%s %s %v",state,lang,e)}
 if _,_,e=cachedPromotion(ctx,db,s.ID,1,l,"en");e!=nil{t.Fatal(e)}
 n,e:=prunePromotionCache(ctx,db,time.Now().Add(31*24*time.Hour));if e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
}

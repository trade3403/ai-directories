package main
import("context";"encoding/json";"path/filepath";"testing")
func TestPromotionGenerate(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"generate.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"})
 if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 l:=PromotionLimits{120,100,1000};calls:=0
 provider:=func(_ context.Context,d PromotionDraft,l PromotionLimits,_ int64)(PromotionFields,int64,error){calls++;v,e:=adaptPromotion(d,l);return v,25,e}
 if _,e=generatePromotion(ctx,db,"fallback",s.ID,1,l,0,nil);e!=nil{t.Fatal(e)}
 if _,e=generatePromotion(ctx,db,"blocked",s.ID,1,l,50,provider);e==nil||calls!=0{t.Fatal("budget bypass")}
 if e=setBudgetLimit(ctx,db,0,100);e!=nil{t.Fatal(e)};if e=setBudgetLimit(ctx,db,s.ID,100);e!=nil{t.Fatal(e)}
 if _,e=generatePromotion(ctx,db,"paid-fixture",s.ID,1,l,50,provider);e!=nil||calls!=1{t.Fatalf("%d %v",calls,e)}
 var actual int;if e=db.QueryRow("SELECT actual FROM agent_budget WHERE id='paid-fixture'").Scan(&actual);e!=nil||actual!=25{t.Fatalf("%d %v",actual,e)}
}

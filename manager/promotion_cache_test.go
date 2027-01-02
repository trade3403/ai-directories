package main
import("context";"encoding/json";"path/filepath";"testing")
func TestPromotionCache(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"cache.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 p:=SiteProfile{Name:"Photo editor",Description:"Edit photos online.",Category:"image_tools",SourceURL:"https://example.com/",Language:"en"}
 b,_:=json.Marshal(p);if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 l:=PromotionLimits{120,100,1000}
 for _,want:=range []bool{false,true}{_,hit,e:=cachedPromotion(ctx,db,s.ID,1,l,"en");if e!=nil||hit!=want{t.Fatalf("%v %v",hit,e)}}
 if _,_,e=cachedPromotion(ctx,db,s.ID,1,l,"zh");e==nil{t.Fatal("untranslated language accepted")}
 p.Description="Updated product description.";b,_=json.Marshal(p);if _,e=db.Exec("UPDATE site_profiles SET profile_json=? WHERE site_id=?",string(b),s.ID);e!=nil{t.Fatal(e)}
 v,hit,e:=cachedPromotion(ctx,db,s.ID,1,l,"en");if e!=nil||hit||v.LongDescription!=p.Description{t.Fatalf("%+v %v %v",v,hit,e)}
 if _,e=db.Exec("UPDATE directories SET policy='blocked_signal' WHERE id=1");e!=nil{t.Fatal(e)}
 if _,_,e=cachedPromotion(ctx,db,s.ID,1,l,"en");e==nil{t.Fatal("stale policy bypass")}
}

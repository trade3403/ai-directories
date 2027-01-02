package main
import("context";"encoding/json";"path/filepath";"testing")
func TestPromotionDraft(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"draft.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 p:=SiteProfile{Name:"Photo editor",Description:"Edit your photos online.",Category:"image_tools",Language:"en",SourceURL:"https://example.com/"};b,_:=json.Marshal(p)
 if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review'),(2,'https://example.net/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","fixture");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,2,"hosting","fixture");e!=nil{t.Fatal(e)}
 d,e:=buildPromotionDraft(ctx,db,s.ID,1);if e!=nil||d.Description!=p.Description||d.Name!=p.Name||d.Mode!="source_extract_review"{t.Fatalf("%+v %v",d,e)}
 if _,e=buildPromotionDraft(ctx,db,s.ID,2);e==nil{t.Fatal("unrelated platform accepted")}
}

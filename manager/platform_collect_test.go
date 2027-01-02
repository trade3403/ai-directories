package main
import("context";"path/filepath";"testing";"encoding/json";"net/http";"net/http/httptest")
func TestPlatformCollect(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"collect.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 srv:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html");w.Write([]byte("<title>Photo editor directory</title>"))}));defer srv.Close()
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,?,'free_candidate_review')",srv.URL);e!=nil{t.Fatal(e)}
 if e=collectPlatformCategoryWithClient(ctx,db,1,srv.Client());e!=nil{t.Fatal(e)}
 var cat string;if e=db.QueryRow("SELECT category FROM platform_auto_categories WHERE directory_id=1").Scan(&cat);e!=nil||cat!="image_tools"{t.Fatalf("%s %v",cat,e)}
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY,profile_json TEXT,checked_at TEXT)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Category:"image_tools"});if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","reviewed fixture");e!=nil{t.Fatal(e)}
 v,e:=persistProfileMatches(ctx,db,s.ID,10);if e!=nil||len(v)!=1{t.Fatalf("%+v %v",v,e)}
 var raw string;if e=db.QueryRow("SELECT matches_json FROM site_match_snapshots WHERE site_id=?",s.ID).Scan(&raw);e!=nil{t.Fatal(e)}
 var saved []PlatformMatch;if e=json.Unmarshal([]byte(raw),&saved);e!=nil||len(saved)!=1{t.Fatalf("%s %v",raw,e)}
}

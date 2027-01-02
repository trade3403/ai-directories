package main
import("context";"path/filepath";"testing")
func TestPlatformMatch(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"match.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 for i,v:=range []struct{url,policy,cat string}{{"https://a.example.org/","free_candidate_review","image_tools"},{"https://b.example.org/","free_signal_review","general"},{"https://c.example.org/","free_candidate_review","hosting"},{"https://d.example.org/","blocked_signal","image_tools"},{"https://e.example.org/","free_signal_review",""}}{
 id:=int64(i+1);if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(?,?,?)",id,v.url,v.policy);e!=nil{t.Fatal(e)}
 if v.cat!=""{if e=setPlatformCategory(ctx,db,id,v.cat,"fixture evidence");e!=nil{t.Fatal(e)}}
 }
 v,e:=matchPlatforms(ctx,db,s.ID,"image_tools",10);if e!=nil||len(v)!=2{t.Fatalf("%+v %v",v,e)}
 if v[0].DirectoryID!=1||v[1].DirectoryID!=2{t.Fatalf("%+v",v)}
}

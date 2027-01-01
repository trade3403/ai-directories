package main
import("context";"testing";"path/filepath";"strings")
func TestSiteCandidates(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"c.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 c,e:=addCompetitor(ctx,db,a.ID,"example.org");if e!=nil{t.Fatal(e)}
 for _,v:=range []struct{id int64;raw string}{{a.ID,`[{"source_url":"https://owned.org/a","target_url":"https://example.com/"}]`},{c.ID,`[{"source_url":"https://gap.org/a","target_url":"https://example.org/"}]`}}{if _,e=importBacklinks(ctx,db,v.id,strings.NewReader(v.raw));e!=nil{t.Fatal(e)}}
 for _,v:=range []struct{u,p string}{{"https://ordinary.org/","free_candidate_review"},{"https://gap.org/","free_candidate_review"},{"https://owned.org/","free_candidate_review"},{"https://blocked.org/","blocked_signal"},{"https://unknown.org/","unknown"}}{if _,e=db.Exec("INSERT INTO directories(url,policy) VALUES(?,?)",v.u,v.p);e!=nil{t.Fatal(e)}}
 r,e:=siteCandidates(ctx,db,a.ID,10);if e!=nil||len(r)!=2||r[0].URL!="https://gap.org/"||r[0].Competitors!=1{t.Fatalf("%+v %v",r,e)}
}

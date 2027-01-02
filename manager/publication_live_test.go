package main
import("context";"os";"path/filepath";"testing";"time")
func TestPublicationLive(t *testing.T){
 if os.Getenv("RUN_PUBLICATION_LIVE")!="1"{t.Skip("explicit public verification")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"live.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"iana.org");if e!=nil{t.Fatal(e)}
 for _,target:=range []string{"https://iana.org/domains/example","https://iana.org/nonexistent-fixture"}{
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.com/",target,"public fixture");if e!=nil{t.Fatal(e)}
 v,e:=verifyPublicationCandidate(ctx,db,id);if e!=nil{t.Fatal(e)};t.Logf("PUBLIC_LINK target=%s state=%s status=%d links=%+v",target,v.State,v.Status,v.Links)
 }
 r,e:=publicationReport(ctx,db,s.ID);if e!=nil||r.Total!=2||r.Unchecked!=0{t.Fatalf("%+v %v",r,e)}
 t.Logf("PUBLIC_REPORT %+v",r)
 if r.Observed!=1||r.Missing!=1{t.Fatal("public fixture changed or unavailable; inspect evidence")}
}

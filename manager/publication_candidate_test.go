package main
import("context";"path/filepath";"testing")
func TestPublicationCandidate(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"publication.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/listing","https://example.com/","reported listing");if e!=nil{t.Fatal(e)}
 again,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/listing","https://example.com/","duplicate");if e!=nil||again!=id{t.Fatalf("%d %v",again,e)}
 if _,e=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/","https://other.example/","fixture");e==nil{t.Fatal("wrong target accepted")}
 var evidence string;if e=db.QueryRow("SELECT reported_evidence FROM publication_candidates WHERE backlink_id=?",id).Scan(&evidence);e!=nil||evidence!="reported listing"{t.Fatalf("%s %v",evidence,e)}
}

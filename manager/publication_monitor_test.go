package main
import("context";"database/sql";"path/filepath";"testing";"time")
func TestPublicationMonitor(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"monitor.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 other,e:=registerSite(ctx,db,"example.net");if e!=nil{t.Fatal(e)}
 for _,v:=range []struct{id int64;source,target string}{{s.ID,"https://example.org/a","https://example.com/"},{s.ID,"https://example.org/b","https://example.com/"},{other.ID,"https://example.org/c","https://example.net/"}}{if _,e=registerPublicationCandidate(ctx,db,v.id,v.source,v.target,"fixture");e!=nil{t.Fatal(e)}}
 now:=time.Now();calls:=0
 verify:=func(_ context.Context,_ *sql.DB,_ int64)(BacklinkCheck,error){calls++;return BacklinkCheck{State:"observed_static"},nil}
 for _,v:=range []struct{at time.Time;limit,want int}{{now,1,1},{now,100,1},{now,100,0},{now.Add(time.Hour),100,2}}{r,e:=monitorPublications(ctx,db,s.ID,v.at,time.Hour,v.limit,verify);if e!=nil||r["observed_static"]!=v.want{t.Fatalf("%v %v",r,e)}}
 if calls!=4{t.Fatal(calls)}
}

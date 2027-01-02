package main
import("context";"database/sql";"path/filepath";"testing";"time")
func TestAgentPublicationMonitor(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"agent-publication.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/a","https://example.com/","fixture");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO backlinks(site_id,source_url,target_url) VALUES(?,?,?)",s.ID,"https://example.org/b","https://example.com/");e!=nil{t.Fatal(e)}
 pc,bc:=0,0
 verify:=func(_ context.Context,_ *sql.DB,v int64)(BacklinkCheck,error){if v!=id{t.Fatal("wrong candidate")};pc++;return BacklinkCheck{State:"observed_static"},nil}
 check:=func(_ context.Context,_ *sql.DB,v int64)(BacklinkCheck,error){if v==id{t.Fatal("duplicate candidate scan")};bc++;return BacklinkCheck{State:"observed_static"},nil}
 now:=time.Now()
 for i:=0;i<2;i++{if _,e=agentCheckBacklinks(ctx,db,s.ID,now,verify,check);e!=nil{t.Fatal(e)}}
 if pc!=1||bc!=2{t.Fatalf("candidate=%d ordinary=%d",pc,bc)}
}

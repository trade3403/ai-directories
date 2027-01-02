package main
import("context";"database/sql";"fmt";"path/filepath";"testing";"time")
func TestAgentRetryTick(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"tick.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.org");if e!=nil{t.Fatal(e)}
 for _,v:=range []struct{id int64;k string}{{a.ID,"timeout"},{a.ID,"permanent"},{b.ID,"timeout"}}{if _,e=enqueueAgentTask(ctx,db,v.id,"collect_site",v.k);e!=nil{t.Fatal(e)}}
 for i:=0;i<3;i++{if _,e=runAgentOnce(ctx,db,func(_ context.Context,_ *sql.DB,v AgentTask)(any,error){if v.Key=="timeout"{return nil,context.DeadlineExceeded};return nil,fmt.Errorf("permanent")});e!=nil{t.Fatal(e)}}
 now:=time.Now().Add(5*time.Minute)
 for _,want:=range []int{1,0}{n,e:=agentRetryTick(ctx,db,[]int64{a.ID},now);if e!=nil||n!=want{t.Fatalf("%d %v",n,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_tasks WHERE state='queued' AND site_id=?",a.ID).Scan(&n);e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
}

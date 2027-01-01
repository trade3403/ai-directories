package main
import("context";"database/sql";"fmt";"path/filepath";"testing")
func TestAgentWorker(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"worker.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 for _,key:=range []string{"ok","fail"}{if _,e=enqueueAgentTask(ctx,db,s.ID,"collect_site",key);e!=nil{t.Fatal(e)}}
 exec:=func(_ context.Context,_ *sql.DB,v AgentTask)(any,error){if v.Key=="fail"{return nil,fmt.Errorf("fixture failure")};return map[string]int{"count":1},nil}
 for _,want:=range []string{"succeeded","failed"}{v,e:=runAgentOnce(ctx,db,exec);if e!=nil||v.State!=want{t.Fatalf("%+v %v",v,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_task_results").Scan(&n);e!=nil||n!=2{t.Fatalf("%d %v",n,e)}
}

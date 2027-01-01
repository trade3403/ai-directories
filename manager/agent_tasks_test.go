package main
import("context";"testing";"path/filepath";"database/sql";"errors";"sync")
func TestAgentTasks(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"tasks.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 a,e:=enqueueAgentTask(ctx,db,s.ID,"collect_site","cycle1");if e!=nil{t.Fatal(e)}
 b,e:=enqueueAgentTask(ctx,db,s.ID,"collect_site","cycle1");if e!=nil||a!=b{t.Fatalf("%d %v",b,e)}
 if _,e=enqueueAgentTask(ctx,db,s.ID,"submit","cycle1");e==nil{t.Fatal("unexpected write task")}
 var wg sync.WaitGroup;results:=make(chan error,2)
 for i:=0;i<2;i++{wg.Add(1);go func(){defer wg.Done();v,e:=claimAgentTask(ctx,db);if e==nil&&(v.ID!=a||v.State!="running"){t.Errorf("%+v",v)};results<-e}()}
 wg.Wait();close(results);ok,empty:=0,0;for e:=range results{if e==nil{ok++}else if errors.Is(e,sql.ErrNoRows){empty++}else{t.Fatal(e)}}
 if ok!=1||empty!=1{t.Fatalf("%d %d",ok,empty)}
}

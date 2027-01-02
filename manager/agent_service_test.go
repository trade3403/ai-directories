package main
import("context";"database/sql";"errors";"path/filepath";"testing";"time")
func TestAgentService(t *testing.T){
 if runAgentCLI(nil)==nil{t.Fatal("default must be disabled")}
 db,e:=openDB(filepath.Join(t.TempDir(),"service.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 done:=make(chan error,1)
 go func(){done<-runAgentService(ctx,db,[]int64{s.ID},1,time.Second,func(context.Context,*sql.DB,AgentTask)(any,error){return "fixture",nil})}()
 ticker:=time.NewTicker(20*time.Millisecond);defer ticker.Stop()
 for{select{case <-ctx.Done():t.Fatal("service timeout");case e:=<-done:t.Fatalf("early exit %v",e);case <-ticker.C:
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_tasks WHERE state='succeeded'").Scan(&n);e!=nil{continue};if n==3{cancel();if e=<-done;!errors.Is(e,context.Canceled){t.Fatal(e)};return}
 }}
}

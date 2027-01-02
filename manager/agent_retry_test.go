package main
import("context";"database/sql";"fmt";"path/filepath";"testing";"time")
func TestAgentRetry(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"retry.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 id,e:=enqueueAgentTask(ctx,db,s.ID,"collect_site","first");if e!=nil{t.Fatal(e)}
 fail:=func(context.Context,*sql.DB,AgentTask)(any,error){return nil,fmt.Errorf("fixture")}
 for i:=0;i<3;i++{v,e:=runAgentOnce(ctx,db,fail);if e!=nil||v.ID!=id{t.Fatalf("%+v %v",v,e)}
 if _,e=retryAgentTask(ctx,db,id,time.Now());e==nil{t.Fatal("cooldown or limit expected")}
 next,e:=retryAgentTask(ctx,db,id,time.Now().Add(5*time.Minute))
 if i==2{if e==nil{t.Fatal("limit expected")};break}
 if e!=nil{t.Fatal(e)}
 same,e:=retryAgentTask(ctx,db,id,time.Now().Add(5*time.Minute));if e!=nil||same!=next{t.Fatalf("%d %v",same,e)};id=next
 }
}

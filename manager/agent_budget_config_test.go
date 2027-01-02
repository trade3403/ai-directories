package main
import("context";"database/sql";"path/filepath";"testing";"time")
func TestConfiguredBudgetIntegration(t *testing.T){
 ctx:=context.Background();path:=filepath.Join(t.TempDir(),"config.db");db,e:=openDB(path);if e!=nil{t.Fatal(e)};defer func(){db.Close()}()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 now:=time.Now()
 if e=reserveConfiguredTokens(ctx,db,"disabled",s.ID,1,now);e==nil{t.Fatal("default enabled")}
 if _,e=agentScheduleTick(ctx,db,[]int64{s.ID},now);e!=nil{t.Fatal(e)}
 for i:=0;i<3;i++{v,e:=runAgentOnce(ctx,db,func(context.Context,*sql.DB,AgentTask)(any,error){return "fixture",nil},s.ID);if e!=nil||v.State!="succeeded"{t.Fatalf("%+v %v",v,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_budget").Scan(&n);e!=nil||n!=0{t.Fatalf("%d %v",n,e)}
 if e=setBudgetLimit(ctx,db,0,100);e!=nil{t.Fatal(e)}
 if e=setBudgetLimit(ctx,db,s.ID,60);e!=nil{t.Fatal(e)}
 if e=db.Close();e!=nil{t.Fatal(e)};db,e=openDB(path);if e!=nil{t.Fatal(e)}
 if e=reserveConfiguredTokens(ctx,db,"one",s.ID,60,now);e!=nil{t.Fatal(e)}
 if e=reserveConfiguredTokens(ctx,db,"two",s.ID,1,now);e==nil{t.Fatal("site limit exceeded")}
 if e=settleAgentTokens(ctx,db,"one",20);e!=nil{t.Fatal(e)}
 if e=reserveConfiguredTokens(ctx,db,"three",s.ID,40,now);e!=nil{t.Fatal(e)}
 if e=setBudgetLimit(ctx,db,0,0);e!=nil{t.Fatal(e)}
 if e=reserveConfiguredTokens(ctx,db,"four",s.ID,1,now);e==nil{t.Fatal("disabled global budget")}
}

package main
import("context";"database/sql";"errors";"path/filepath";"testing")
func TestAgentScope(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"scope.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.org");if e!=nil{t.Fatal(e)}
 old,e:=enqueueAgentTask(ctx,db,b.ID,"collect_site","old");if e!=nil{t.Fatal(e)}
 _,e=enqueueAgentTask(ctx,db,a.ID,"collect_site","new");if e!=nil{t.Fatal(e)}
 exec:=func(_ context.Context,_ *sql.DB,v AgentTask)(any,error){if v.SiteID!=a.ID{t.Error("scope violation")};return "ok",nil}
 if _,e=runAgentOnce(ctx,db,exec,a.ID);e!=nil{t.Fatal(e)}
 if _,e=runAgentOnce(ctx,db,exec,a.ID);!errors.Is(e,sql.ErrNoRows){t.Fatal(e)}
 var state string;if e=db.QueryRow("SELECT state FROM agent_tasks WHERE id=?",old).Scan(&state);e!=nil||state!="queued"{t.Fatalf("%s %v",state,e)}
}

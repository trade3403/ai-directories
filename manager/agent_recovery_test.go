package main
import("context";"testing";"path/filepath";"time")
func TestAgentRecovery(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"recover.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 for _,k:=range []string{"old","active"}{if _,e=enqueueAgentTask(ctx,db,s.ID,"collect_site",k);e!=nil{t.Fatal(e)}}
 old,e:=claimAgentTask(ctx,db);if e!=nil{t.Fatal(e)}
 active,e:=claimAgentTask(ctx,db);if e!=nil{t.Fatal(e)}
 now:=time.Now();if _,e=db.Exec("UPDATE agent_tasks SET claimed_at=? WHERE id=?",now.Add(-20*time.Minute).UnixNano(),old.ID);e!=nil{t.Fatal(e)}
 n,e:=recoverAbandonedTasks(ctx,db,now);if e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
 for _,v:=range []struct{id int64;want string}{{old.ID,"failed"},{active.ID,"running"}}{var state string;if e=db.QueryRow("SELECT state FROM agent_tasks WHERE id=?",v.id).Scan(&state);e!=nil||state!=v.want{t.Fatalf("%s %v",state,e)}}
}

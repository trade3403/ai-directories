package main
import("context";"database/sql";"encoding/json";"fmt";"time")
type AgentExecutor func(context.Context,*sql.DB,AgentTask)(any,error)
func executeAgentTask(ctx context.Context,db *sql.DB,t AgentTask)(any,error){
 switch t.Kind{
 case "collect_site":return collectSite(ctx,db,t.SiteID)
 case "check_backlinks":return recheckBacklinks(ctx,db,t.SiteID,20,checkBacklink)
 case "rank_candidates":return siteCandidates(ctx,db,t.SiteID,100)
 case "match_platforms":return persistProfileMatches(ctx,db,t.SiteID,100)
 default:return nil,fmt.Errorf("unsupported task")
 }
}
func runAgentOnce(ctx context.Context,db *sql.DB,execute AgentExecutor,sites ...int64)(AgentTask,error){
 var t AgentTask
 if e:=initAgentTasks(ctx,db);e!=nil{return t,e}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS agent_task_results(task_id INTEGER PRIMARY KEY REFERENCES agent_tasks(id),result_json TEXT NOT NULL,error TEXT NOT NULL,finished_at INTEGER NOT NULL)");if e!=nil{return t,e}
 t,e=claimAgentTask(ctx,db,sites...);if e!=nil{return t,e}
 work,cancel:=context.WithTimeout(ctx,10*time.Minute);defer cancel()
 v,err:=execute(work,db,t)
 if err==nil{err=work.Err()}
 raw,e:=json.Marshal(v);if e!=nil{err=e;raw=[]byte("null")}
 state,msg:="succeeded","";if err!=nil{state="failed";msg=err.Error()}
 finish,stop:=context.WithTimeout(context.WithoutCancel(ctx),5*time.Second);defer stop()
 tx,e:=db.BeginTx(finish,nil);if e!=nil{return t,e};defer tx.Rollback()
 res,e:=tx.ExecContext(finish,"UPDATE agent_tasks SET state=? WHERE id=? AND state='running' AND claimed_at=?",state,t.ID,t.ClaimedAt);if e!=nil{return t,e};n,e:=res.RowsAffected();if e!=nil{return t,e};if n!=1{return t,fmt.Errorf("task no longer running")}
 _,e=tx.ExecContext(finish,"INSERT INTO agent_task_results VALUES(?,?,?,?)",t.ID,string(raw),msg,time.Now().Unix());if e!=nil{return t,e}
 if e=tx.Commit();e!=nil{return t,e};t.State=state;return t,nil
}

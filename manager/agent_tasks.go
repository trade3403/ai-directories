package main
import("context";"database/sql";"fmt";"strings";"time")
type AgentTask struct{ID,SiteID,ClaimedAt int64;Kind,Key,State string}
func initAgentTasks(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS agent_tasks(id INTEGER PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),kind TEXT NOT NULL,task_key TEXT NOT NULL,state TEXT NOT NULL DEFAULT 'queued',created_at INTEGER NOT NULL,claimed_at INTEGER,UNIQUE(site_id,kind,task_key),CHECK(state IN ('queued','running','succeeded','failed')))");return e
}
func enqueueAgentTask(ctx context.Context,db *sql.DB,siteID int64,kind,key string)(int64,error){
 switch kind{case "collect_site","check_backlinks","rank_candidates","match_platforms":default:return 0,fmt.Errorf("unsupported task kind")}
 if strings.TrimSpace(key)==""||len(key)>128{return 0,fmt.Errorf("invalid task key")}
 if e:=initAgentTasks(ctx,db);e!=nil{return 0,e}
 _,e:=db.ExecContext(ctx,"INSERT INTO agent_tasks(site_id,kind,task_key,created_at) VALUES(?,?,?,?) ON CONFLICT(site_id,kind,task_key) DO NOTHING",siteID,kind,key,time.Now().Unix());if e!=nil{return 0,e}
 var id int64;e=db.QueryRowContext(ctx,"SELECT id FROM agent_tasks WHERE site_id=? AND kind=? AND task_key=?",siteID,kind,key).Scan(&id);return id,e
}
func claimAgentTask(ctx context.Context,db *sql.DB,sites ...int64)(AgentTask,error){
 var t AgentTask
 if e:=initAgentTasks(ctx,db);e!=nil{return t,e}
 filter:="";args:=[]any{time.Now().UnixNano()};if len(sites)>0{if len(sites)>100{return t,fmt.Errorf("too many sites")};filter=" AND site_id IN ("+strings.TrimSuffix(strings.Repeat("?,",len(sites)),",")+")";for _,id:=range sites{args=append(args,id)}}
 e:=db.QueryRowContext(ctx,"UPDATE agent_tasks SET state='running',claimed_at=? WHERE id=(SELECT id FROM agent_tasks WHERE state='queued'"+filter+" ORDER BY id LIMIT 1) AND state='queued' RETURNING id,site_id,kind,task_key,state,claimed_at",args...).Scan(&t.ID,&t.SiteID,&t.Kind,&t.Key,&t.State,&t.ClaimedAt);return t,e
}

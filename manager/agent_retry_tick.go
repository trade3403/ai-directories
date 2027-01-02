package main
import("context";"database/sql";"fmt";"strings";"time")
func agentRetryTick(ctx context.Context,db *sql.DB,sites []int64,now time.Time)(int,error){
 if len(sites)<1||len(sites)>100{return 0,fmt.Errorf("invalid retry scope")}
 if e:=initAgentTasks(ctx,db);e!=nil{return 0,e}
 for _,q:=range []string{"CREATE TABLE IF NOT EXISTS agent_task_results(task_id INTEGER PRIMARY KEY REFERENCES agent_tasks(id),result_json TEXT NOT NULL,error TEXT NOT NULL,finished_at INTEGER NOT NULL)","CREATE TABLE IF NOT EXISTS agent_retries(parent_id INTEGER PRIMARY KEY REFERENCES agent_tasks(id),child_id INTEGER UNIQUE NOT NULL REFERENCES agent_tasks(id),depth INTEGER NOT NULL)"}{if _,e:=db.ExecContext(ctx,q);e!=nil{return 0,e}}
 args:=[]any{now.Unix()};for _,id:=range sites{args=append(args,id)}
 rows,e:=db.QueryContext(ctx,"SELECT t.id FROM agent_tasks t JOIN agent_task_results r ON r.task_id=t.id LEFT JOIN agent_retries p ON p.child_id=t.id WHERE t.state='failed' AND r.error='context deadline exceeded' AND COALESCE(p.depth,0)<2 AND r.finished_at+60*(COALESCE(p.depth,0)+1)<=? AND t.site_id IN ("+strings.TrimSuffix(strings.Repeat("?,",len(sites)),",")+") AND NOT EXISTS(SELECT 1 FROM agent_retries x WHERE x.parent_id=t.id) ORDER BY t.id LIMIT 100",args...);if e!=nil{return 0,e}
 var ids []int64;for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return 0,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return 0,e}
 n:=0;for _,id:=range ids{if _,e=retryAgentTask(ctx,db,id,now);e!=nil{return n,e};n++};return n,nil
}

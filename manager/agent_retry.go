package main
import("context";"database/sql";"fmt";"time")
// Retry only tasks with a recorded terminal result, never abandoned running work.
// Each retry is a separate task so previous evidence is retained.
func retryAgentTask(ctx context.Context,db *sql.DB,id int64,now time.Time)(int64,error){
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 _,e=tx.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS agent_retries(parent_id INTEGER PRIMARY KEY REFERENCES agent_tasks(id),child_id INTEGER UNIQUE NOT NULL REFERENCES agent_tasks(id),depth INTEGER NOT NULL)");if e!=nil{return 0,e}
 var existing int64
 e=tx.QueryRowContext(ctx,"SELECT child_id FROM agent_retries WHERE parent_id=?",id).Scan(&existing);if e==nil{return existing,tx.Commit()};if e!=sql.ErrNoRows{return 0,e}
 var site,finished int64;var kind,state string
 e=tx.QueryRowContext(ctx,"SELECT t.site_id,t.kind,t.state,r.finished_at FROM agent_tasks t JOIN agent_task_results r ON r.task_id=t.id WHERE t.id=?",id).Scan(&site,&kind,&state,&finished);if e!=nil{return 0,e}
 if state!="failed"{return 0,fmt.Errorf("only completed failed tasks may retry")}
 switch kind{case "collect_site","check_backlinks","rank_candidates","match_platforms":default:return 0,fmt.Errorf("unsupported retry")}
 depth:=0;e=tx.QueryRowContext(ctx,"SELECT depth FROM agent_retries WHERE child_id=?",id).Scan(&depth);if e!=nil&&e!=sql.ErrNoRows{return 0,e}
 if depth>=2{return 0,fmt.Errorf("retry limit reached")}
 if now.Unix()<finished+int64(60*(depth+1)){return 0,fmt.Errorf("retry cooldown")}
 r,e:=tx.ExecContext(ctx,"INSERT INTO agent_tasks(site_id,kind,task_key,created_at) VALUES(?,?,?,?)",site,kind,fmt.Sprintf("retry:%d",id),now.Unix());if e!=nil{return 0,e}
 child,e:=r.LastInsertId();if e!=nil{return 0,e}
 _,e=tx.ExecContext(ctx,"INSERT INTO agent_retries VALUES(?,?,?)",id,child,depth+1);if e!=nil{return 0,e};return child,tx.Commit()
}

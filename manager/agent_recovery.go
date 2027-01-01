package main
import("context";"database/sql";"time")
func recoverAbandonedTasks(ctx context.Context,db *sql.DB,now time.Time)(int64,error){
 if e:=initAgentTasks(ctx,db);e!=nil{return 0,e}
 // Old second-based claims are also stale once older than the cutoff.
 cutoff:=now.Add(-15*time.Minute)
 r,e:=db.ExecContext(ctx,"UPDATE agent_tasks SET state='failed' WHERE state='running' AND ((claimed_at<1000000000000 AND claimed_at<?) OR (claimed_at>=1000000000000 AND claimed_at<?))",cutoff.Unix(),cutoff.UnixNano());if e!=nil{return 0,e};return r.RowsAffected()
}

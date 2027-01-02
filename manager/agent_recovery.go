package main
import("context";"database/sql";"time";"strings";"fmt")
func recoverAbandonedTasks(ctx context.Context,db *sql.DB,now time.Time,sites ...int64)(int64,error){
 if e:=initAgentTasks(ctx,db);e!=nil{return 0,e}
 // Old second-based claims are also stale once older than the cutoff.
 cutoff:=now.Add(-15*time.Minute)
 filter:="";args:=[]any{cutoff.Unix(),cutoff.UnixNano()};if len(sites)>0{if len(sites)>100{return 0,fmt.Errorf("too many sites")};filter=" AND site_id IN ("+strings.TrimSuffix(strings.Repeat("?,",len(sites)),",")+")";for _,id:=range sites{args=append(args,id)}}
 r,e:=db.ExecContext(ctx,"UPDATE agent_tasks SET state='failed' WHERE state='running' AND ((claimed_at<1000000000000 AND claimed_at<?) OR (claimed_at>=1000000000000 AND claimed_at<?))"+filter,args...);if e!=nil{return 0,e};return r.RowsAffected()
}

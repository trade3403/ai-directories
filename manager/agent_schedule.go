package main
import("context";"database/sql";"fmt";"time")
type ScheduleResult struct{Recovered int64;TaskIDs []int64}
// Only explicitly selected sites are scheduled, never the entire competitor inventory.
func agentScheduleTick(ctx context.Context,db *sql.DB,sites []int64,now time.Time)(ScheduleResult,error){
 var out ScheduleResult
 if len(sites)<1||len(sites)>100{return out,fmt.Errorf("invalid site selection")}
 for _,id:=range sites{var n int;if e:=db.QueryRowContext(ctx,"SELECT count(*) FROM sites WHERE id=?",id).Scan(&n);e!=nil{return out,e};if n!=1{return out,fmt.Errorf("unknown site %d",id)}}
 n,e:=recoverAbandonedTasks(ctx,db,now,sites...);if e!=nil{return out,e};out.Recovered=n
 if _,e=agentRetryTick(ctx,db,sites,now);e!=nil{return out,e}
 key:="daily:"+now.UTC().Format("2006-01-02")
 seen:=map[int64]bool{}
 for _,id:=range sites{if seen[id]{continue};seen[id]=true
 for _,kind:=range []string{"collect_site","check_backlinks","rank_candidates"}{
 task,e:=enqueueAgentTask(ctx,db,id,kind,key);if e!=nil{return out,e};out.TaskIDs=append(out.TaskIDs,task)
 }}
 return out,nil
}

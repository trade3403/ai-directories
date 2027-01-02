package main
import("context";"testing";"path/filepath";"time")
func TestAgentSchedule(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"schedule.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=addCompetitor(ctx,db,s.ID,"example.org");e!=nil{t.Fatal(e)}
 now:=time.Date(2027,1,2,0,0,0,0,time.UTC)
 for _,day:=range []time.Time{now,now,now.Add(24*time.Hour)}{v,e:=agentScheduleTick(ctx,db,[]int64{s.ID,s.ID},day);if e!=nil||len(v.TaskIDs)!=3{t.Fatalf("%+v %v",v,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_tasks").Scan(&n);e!=nil||n!=6{t.Fatalf("%d %v",n,e)}
 if e=db.QueryRow("SELECT count(*) FROM agent_tasks WHERE site_id<>?",s.ID).Scan(&n);e!=nil||n!=0{t.Fatalf("%d %v",n,e)}
}

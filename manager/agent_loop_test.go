package main
import("context";"database/sql";"errors";"path/filepath";"sync/atomic";"testing";"time")
func TestAgentPool(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"pool.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 for _,k:=range []string{"a","b","c","d"}{if _,e=enqueueAgentTask(ctx,db,s.ID,"rank_candidates",k);e!=nil{t.Fatal(e)}}
 var active,peak,done atomic.Int32
 exec:=func(ctx context.Context,_ *sql.DB,_ AgentTask)(any,error){
 n:=active.Add(1);defer active.Add(-1)
 for{p:=peak.Load();if n<=p||peak.CompareAndSwap(p,n){break}}
 select{case <-ctx.Done():return nil,ctx.Err();case <-time.After(30*time.Millisecond):}
 done.Add(1);return "ok",nil
 }
 result:=make(chan error,1);go func(){result<-runAgentPool(ctx,db,2,10*time.Millisecond,exec)}()
 ticker:=time.NewTicker(10*time.Millisecond);defer ticker.Stop()
 for{select{case <-ctx.Done():t.Fatal("pool did not finish");case e:=<-result:t.Fatalf("early exit %v",e);case <-ticker.C:
 var n int;if e=db.QueryRow("SELECT count(*) FROM agent_tasks WHERE state='succeeded'").Scan(&n);e!=nil{t.Fatal(e)};if n==4{cancel();if e=<-result;!errors.Is(e,context.Canceled){t.Fatal(e)};if peak.Load()>2||done.Load()!=4{t.Fatalf("peak=%d done=%d",peak.Load(),done.Load())};return}
 }}
}

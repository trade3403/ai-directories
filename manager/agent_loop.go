package main
import("context";"database/sql";"errors";"fmt";"sync";"time")
func runAgentPool(ctx context.Context,db *sql.DB,workers int,idle time.Duration,execute AgentExecutor,sites ...int64)error{
 if workers<1||workers>3||idle<10*time.Millisecond||execute==nil{return fmt.Errorf("invalid worker pool configuration")}
 work,cancel:=context.WithCancel(ctx);defer cancel()
 var wg sync.WaitGroup
 failures:=make(chan error,workers)
 for i:=0;i<workers;i++{wg.Add(1);go func(){defer wg.Done()
 for work.Err()==nil{
 _,e:=runAgentOnce(work,db,execute,sites...)
 if e==nil{continue}
 if work.Err()!=nil{return}
 if !errors.Is(e,sql.ErrNoRows){failures<-e;cancel();return}
 timer:=time.NewTimer(idle);select{case <-work.Done():timer.Stop();return;case <-timer.C:}
 }
 }()}
 wg.Wait()
 select{case e:=<-failures:return e;default:return ctx.Err()}
}

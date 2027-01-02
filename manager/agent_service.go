package main
import("context";"database/sql";"fmt";"time";"flag";"strings";"os";"os/signal";"syscall")
func runAgentService(ctx context.Context,db *sql.DB,sites []int64,workers int,interval time.Duration,execute AgentExecutor)error{
 if workers<1||workers>3||interval<time.Second||execute==nil{return fmt.Errorf("invalid service configuration")}
 if _,e:=agentScheduleTick(ctx,db,sites,time.Now());e!=nil{return e}
 work,cancel:=context.WithCancel(ctx);defer cancel()
 done:=make(chan error,1)
 go func(){done<-runAgentPool(work,db,workers,time.Second,execute,sites...)}()
 ticker:=time.NewTicker(interval);defer ticker.Stop()
 for{select{
 case e:=<-done:return e
 case <-ctx.Done():cancel();<-done;return ctx.Err()
 case now:=<-ticker.C:if _,e:=agentScheduleTick(work,db,sites,now);e!=nil{cancel();<-done;return e}
 }}
}
func runAgentCLI(args []string)error{
 f:=flag.NewFlagSet("agent",flag.ContinueOnError);enabled:=f.Bool("enable",false,"explicitly enable read-only worker");path:=f.String("db","backlink.db","database");domains:=f.String("domains","","explicit site domains");workers:=f.Int("workers",1,"worker count")
 if e:=f.Parse(args);e!=nil{return e};if !*enabled{return fmt.Errorf("agent disabled; explicit -enable required")}
 if *domains==""||*workers<1||*workers>3{return fmt.Errorf("invalid configuration")}
 names:=strings.Split(*domains,",");if len(names)>100{return fmt.Errorf("too many sites")}
 for i,n:=range names{h,e:=normalizeDomain(n);if e!=nil{return e};names[i]=h}
 db,e:=openDB(*path);if e!=nil{return e};defer db.Close()
 ctx,cancel:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer cancel()
 var ids []int64
 for _,n:=range names{var id int64;if e=db.QueryRowContext(ctx,"SELECT id FROM sites WHERE domain=?",n).Scan(&id);e!=nil{return e};ids=append(ids,id)}
 e=runAgentService(ctx,db,ids,*workers,time.Minute,executeAgentTask);if ctx.Err()!=nil{return nil};return e
}

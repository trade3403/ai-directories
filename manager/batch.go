package main
import("context";"database/sql";"encoding/json";"sync";"fmt";"time")
type scanFunc func(context.Context,string)(ScanResult,error)
type scanJob struct{id int64;url string}
type scanOutcome struct{job scanJob;result ScanResult;err error}
func batchScan(ctx context.Context,db *sql.DB,workers int,scan scanFunc)(int,error){
 if workers<1||workers>50{return 0,fmt.Errorf("workers must be 1..50")}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS scan_evidence(directory_id INTEGER PRIMARY KEY REFERENCES directories(id), http_status INTEGER NOT NULL, policy TEXT NOT NULL, evidence TEXT NOT NULL, error TEXT NOT NULL, checked_at TEXT NOT NULL)");if e!=nil{return 0,e}
 rows,e:=db.QueryContext(ctx,"SELECT id,url FROM directories ORDER BY id");if e!=nil{return 0,e}
 var jobs []scanJob
 for rows.Next(){var j scanJob;if e=rows.Scan(&j.id,&j.url);e!=nil{rows.Close();return 0,e};jobs=append(jobs,j)}
 e=rows.Err();rows.Close();if e!=nil{return 0,e}
 ctx,cancel:=context.WithCancel(ctx);defer cancel()
 in:=make(chan scanJob);out:=make(chan scanOutcome,workers);var wg sync.WaitGroup
 for i:=0;i<workers;i++{wg.Add(1);go func(){defer wg.Done();for j:=range in{r,e:=scan(ctx,j.url);select{case out<-scanOutcome{j,r,e}:case <-ctx.Done():return}}}()}
 go func(){defer close(in);for _,j:=range jobs{select{case in<-j:case <-ctx.Done():return}}}()
 go func(){wg.Wait();close(out)}()
 count:=0;var firstErr error
 for o:=range out{
 if firstErr!=nil{continue}
 p:=o.result.Policy.State;if p==""{p="unknown"}
 errText:="";if o.err!=nil{errText=o.err.Error();p="unknown"}
 evidence,_:=json.Marshal(o.result.Policy.Evidence)
 tx,e:=db.BeginTx(ctx,nil)
 if e==nil{_,e=tx.ExecContext(ctx,"INSERT INTO scan_evidence VALUES(?,?,?,?,?,?) ON CONFLICT(directory_id) DO UPDATE SET http_status=excluded.http_status,policy=excluded.policy,evidence=excluded.evidence,error=excluded.error,checked_at=excluded.checked_at",o.job.id,o.result.Status,p,string(evidence),errText,time.Now().UTC().Format(time.RFC3339));if e==nil{_,e=tx.ExecContext(ctx,"UPDATE directories SET policy=? WHERE id=?",p,o.job.id)};if e==nil{e=tx.Commit()}else{tx.Rollback()}}
 if e!=nil{firstErr=e;cancel();continue};count++
 }
 if firstErr!=nil{return count,firstErr};return count,ctx.Err()
}

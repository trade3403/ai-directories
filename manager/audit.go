package main
import("context";"database/sql";"encoding/csv";"flag";"fmt";"os";"io";"time")
func exportAudit(db *sql.DB,w io.Writer)error{
 rows,e:=db.Query("SELECT d.url,s.http_status,s.policy,s.evidence,s.error,s.checked_at FROM scan_evidence s JOIN directories d ON d.id=s.directory_id ORDER BY d.id");if e!=nil{return e};defer rows.Close()
 c:=csv.NewWriter(w);if e=c.Write([]string{"url","http_status","policy","evidence","error","checked_at"});e!=nil{return e}
 for rows.Next(){var u,p,v,er,t string;var status int;if e=rows.Scan(&u,&status,&p,&v,&er,&t);e!=nil{return e};if e=c.Write([]string{u,fmt.Sprint(status),p,v,er,t});e!=nil{return e}}
 c.Flush();if e=c.Error();e!=nil{return e};return rows.Err()
}
func runAudit(args []string)error{
 f:=flag.NewFlagSet("audit",flag.ContinueOnError);input:=f.String("input","../directories.json","public directory inventory");dbPath:=f.String("db","audit.db","database");output:=f.String("output","audit.csv","report");workers:=f.Int("workers",8,"concurrency")
 if e:=f.Parse(args);e!=nil{return e}
 db,e:=openDB(*dbPath);if e!=nil{return e};defer db.Close()
 in,e:=os.Open(*input);if e!=nil{return e};s,e:=importDirectories(db,in);in.Close();if e!=nil{return e};fmt.Printf("IMPORT %+v\n",s)
 ctx,cancel:=context.WithTimeout(context.Background(),40*time.Minute);defer cancel()
 client:=scanClient();defer client.CloseIdleConnections()
 n,e:=batchScan(ctx,db,*workers,func(ctx context.Context,u string)(ScanResult,error){return scanURL(ctx,client,u)});if e!=nil{return e}
 out,e:=os.Create(*output);if e!=nil{return e};e=exportAudit(db,out);ce:=out.Close();if e!=nil{return e};if ce!=nil{return ce}
 fmt.Printf("SCANNED %d\n",n)
 statusRows,e:=db.Query("SELECT http_status,count(*) FROM scan_evidence GROUP BY http_status ORDER BY http_status");if e!=nil{return e};for statusRows.Next(){var status,count int;if e=statusRows.Scan(&status,&count);e!=nil{statusRows.Close();return e};fmt.Printf("HTTP_STATUS %d %d\n",status,count)};e=statusRows.Err();statusRows.Close();if e!=nil{return e}
 rows,e:=db.Query("SELECT policy,count(*) FROM scan_evidence GROUP BY policy ORDER BY policy");if e!=nil{return e};defer rows.Close()
 for rows.Next(){var p string;var n int;if e=rows.Scan(&p,&n);e!=nil{return e};fmt.Printf("POLICY %s %d\n",p,n)}
 return rows.Err()
}

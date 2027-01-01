package main
import("context";"database/sql";"encoding/csv";"flag";"fmt";"io";"os";"time")
func exportForms(db *sql.DB,w io.Writer)error{
 rows,e:=db.Query("SELECT f.source_url,f.forms,f.fields,f.policy,f.error,f.checked_at,COALESCE(a.signal,'unknown') FROM form_evidence f LEFT JOIN form_auth a ON f.directory_id=a.directory_id ORDER BY f.directory_id");if e!=nil{return e};defer rows.Close()
 c:=csv.NewWriter(w);if e=c.Write([]string{"source_url","forms","fields","policy","error","checked_at","auth_signal"});e!=nil{return e}
 for rows.Next(){var u,f,p,er,t,auth string;var n int;if e=rows.Scan(&u,&n,&f,&p,&er,&t,&auth);e!=nil{return e};if e=c.Write([]string{u,fmt.Sprint(n),f,p,er,t,auth});e!=nil{return e}}
 c.Flush();if e=c.Error();e!=nil{return e};return rows.Err()
}
func runFormAudit(args []string)error{
 f:=flag.NewFlagSet("forms",flag.ContinueOnError);path:=f.String("db","audit.db","existing audit database");output:=f.String("output","forms.csv","report");limit:=f.Int("limit",75,"maximum candidates")
 if e:=f.Parse(args);e!=nil{return e};if _,e:=os.Stat(*path);e!=nil{return e}
 db,e:=openDB(*path);if e!=nil{return e};defer db.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),35*time.Minute);defer cancel()
 p,e:=newBrowserPool(ctx,1);if e!=nil{return e};defer p.Close()
 client:=scanClient();defer client.CloseIdleConnections()
 n,e:=auditForms(ctx,db,*limit,client,p.InspectInertHTML);if e!=nil{return e}
 out,e:=os.Create(*output);if e!=nil{return e};e=exportForms(db,out);ce:=out.Close();if e!=nil{return e};if ce!=nil{return ce}
 var found,failed int
 if e=db.QueryRow("SELECT count(*) FROM form_evidence WHERE forms>0 AND error=''").Scan(&found);e!=nil{return e}
 if e=db.QueryRow("SELECT count(*) FROM form_evidence WHERE error<>''").Scan(&failed);e!=nil{return e}
 fmt.Printf("FORM_AUDIT attempted=%d found_total=%d failed_total=%d\n",n,found,failed)
 return nil
}

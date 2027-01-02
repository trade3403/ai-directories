package main
import("context";"database/sql";"encoding/json";"net/http";"io";"fmt";"strings";"time")
type formInspector func(context.Context,io.Reader)(BrowserInspection,error)
func auditForms(ctx context.Context,db *sql.DB,limit int,client *http.Client,inspect formInspector)(int,error){
 q,e:=browserQueue(db,limit);if e!=nil{return 0,e};return auditFormCandidates(ctx,db,q,client,inspect)
}
func auditFormCandidates(ctx context.Context,db *sql.DB,q []BrowserCandidate,client *http.Client,inspect formInspector)(int,error){
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS form_evidence(directory_id INTEGER PRIMARY KEY REFERENCES directories(id), source_url TEXT NOT NULL, forms INTEGER NOT NULL, fields TEXT NOT NULL, policy TEXT NOT NULL, error TEXT NOT NULL, checked_at TEXT NOT NULL)");if e!=nil{return 0,e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS form_auth(directory_id INTEGER PRIMARY KEY REFERENCES directories(id), signal TEXT NOT NULL)");if e!=nil{return 0,e}
 n:=0
 for _,c:=range q{
 if e=ctx.Err();e!=nil{return n,e}
 p,source,err:=fetchForm(ctx,client,c.URL,inspect)
 fields,e:=json.Marshal(p.Fields);if e!=nil{return n,e}
 msg:="";policy:="unknown";if err!=nil{msg=err.Error()}else{policy=classifyPolicy(p.Text).State}
 _,e=db.ExecContext(ctx,"INSERT INTO form_evidence VALUES(?,?,?,?,?,?,?) ON CONFLICT(directory_id) DO UPDATE SET source_url=excluded.source_url,forms=excluded.forms,fields=excluded.fields,policy=excluded.policy,error=excluded.error,checked_at=excluded.checked_at",c.DirectoryID,source,p.Forms,string(fields),policy,msg,time.Now().UTC().Format(time.RFC3339));if e!=nil{return n,e};signal:="unknown";if err==nil{signal=authSignal(p)};_,e=db.ExecContext(ctx,"INSERT INTO form_auth VALUES(?,?) ON CONFLICT(directory_id) DO UPDATE SET signal=excluded.signal",c.DirectoryID,signal);if e!=nil{return n,e};n++
 }
 return n,nil
}
func fetchForm(ctx context.Context,client *http.Client,u string,inspect formInspector)(BrowserInspection,string,error){
 var empty BrowserInspection
 req,e:=http.NewRequestWithContext(ctx,"GET",u,nil);if e!=nil{return empty,u,e}
 req.Header.Set("User-Agent","BacklinkManager/0.1")
 r,e:=client.Do(req);if e!=nil{return empty,u,e};defer r.Body.Close()
 source:=r.Request.URL.String()
 if r.StatusCode!=200||!strings.Contains(r.Header.Get("Content-Type"),"text/html"){return empty,source,fmt.Errorf("unsupported response %d",r.StatusCode)}
 p,e:=inspect(ctx,io.LimitReader(r.Body,2<<20));return p,source,e
}

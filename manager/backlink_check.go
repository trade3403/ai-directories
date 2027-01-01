package main
import("context";"database/sql";"net/http";"io";"bytes";"encoding/json";"time";"fmt";"mime")
type BacklinkCheck struct{State,FinalURL,Error string;Status int;Links []LinkEvidence}
func checkBacklink(ctx context.Context,db *sql.DB,id int64)(BacklinkCheck,error){
 c:=scanClient();defer c.CloseIdleConnections();return checkBacklinkWithClient(ctx,db,id,c)
}
func checkBacklinkWithClient(ctx context.Context,db *sql.DB,id int64,c *http.Client)(BacklinkCheck,error){
 var source,target string
 if e:=db.QueryRowContext(ctx,"SELECT source_url,target_url FROM backlinks WHERE id=?",id).Scan(&source,&target);e!=nil{return BacklinkCheck{},e}
 v:=observeBacklink(ctx,c,source,target)
 raw,e:=json.Marshal(v.Links);if e!=nil{return v,e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS backlink_checks(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),state TEXT NOT NULL,http_status INTEGER NOT NULL,final_url TEXT NOT NULL,evidence TEXT NOT NULL,error TEXT NOT NULL,checked_at TEXT NOT NULL)");if e!=nil{return v,e}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return v,e};defer tx.Rollback()
 _,e=tx.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS backlink_check_history(id INTEGER PRIMARY KEY,backlink_id INTEGER NOT NULL REFERENCES backlinks(id),state TEXT NOT NULL,http_status INTEGER NOT NULL,final_url TEXT NOT NULL,evidence TEXT NOT NULL,error TEXT NOT NULL,checked_at TEXT NOT NULL)");if e!=nil{return v,e}
 now:=time.Now().UTC().Format(time.RFC3339Nano)
 _,e=tx.ExecContext(ctx,"INSERT INTO backlink_checks VALUES(?,?,?,?,?,?,?) ON CONFLICT(backlink_id) DO UPDATE SET state=excluded.state,http_status=excluded.http_status,final_url=excluded.final_url,evidence=excluded.evidence,error=excluded.error,checked_at=excluded.checked_at",id,v.State,v.Status,v.FinalURL,string(raw),v.Error,now);if e!=nil{return v,e}
 _,e=tx.ExecContext(ctx,"INSERT INTO backlink_check_history(backlink_id,state,http_status,final_url,evidence,error,checked_at) VALUES(?,?,?,?,?,?,?)",id,v.State,v.Status,v.FinalURL,string(raw),v.Error,now);if e!=nil{return v,e};return v,tx.Commit()
}
func observeBacklink(ctx context.Context,c *http.Client,source,target string)BacklinkCheck{
 v:=BacklinkCheck{State:"unavailable",FinalURL:source}
 req,e:=http.NewRequestWithContext(ctx,"GET",source,nil);if e!=nil{v.Error=e.Error();return v}
 r,e:=c.Do(req);if e!=nil{v.Error=e.Error();return v};defer r.Body.Close()
 v.Status=r.StatusCode;v.FinalURL=r.Request.URL.String()
 if r.StatusCode!=200{v.Error=fmt.Sprintf("HTTP %d",r.StatusCode);return v}
 typ,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||typ!="text/html"{v.State="unsupported";return v}
 b,e:=io.ReadAll(io.LimitReader(r.Body,(2<<20)+1));if e!=nil{v.Error=e.Error();return v}
 if len(b)>2<<20{v.State="truncated";return v}
 v.Links,e=inspectBacklink(bytes.NewReader(b),v.FinalURL,target);if e!=nil{v.Error=e.Error();return v}
 v.State="not_observed_static";if len(v.Links)>0{v.State="observed_static"};return v
}

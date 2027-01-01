package main
import("context";"database/sql";"net/http";"mime";"fmt";"time";"encoding/json")
func collectSite(ctx context.Context,db *sql.DB,id int64)(SiteProfile,error){
 client:=scanClient();defer client.CloseIdleConnections()
 return collectSiteWithClient(ctx,db,id,client)
}
func collectSiteWithClient(ctx context.Context,db *sql.DB,id int64,client *http.Client)(SiteProfile,error){
 var p SiteProfile;var domain string
 if e:=db.QueryRowContext(ctx,"SELECT domain FROM sites WHERE id=?",id).Scan(&domain);e!=nil{return p,e}
 req,e:=http.NewRequestWithContext(ctx,"GET","https://"+domain+"/",nil);if e!=nil{return p,e}
 req.Header.Set("User-Agent","BacklinkManager/0.1")
 r,e:=client.Do(req);if e!=nil{return p,e};defer r.Body.Close()
 typ,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||typ!="text/html"||r.StatusCode!=200{return p,fmt.Errorf("unsupported website response: %d",r.StatusCode)}
 p,e=extractSiteProfile(r.Body,r.Request.URL.String());if e!=nil{return p,e}
 raw,e:=json.Marshal(p);if e!=nil{return p,e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS site_profiles(site_id INTEGER PRIMARY KEY REFERENCES sites(id), profile_json TEXT NOT NULL, checked_at TEXT NOT NULL)");if e!=nil{return p,e}
 _,e=db.ExecContext(ctx,"INSERT INTO site_profiles VALUES(?,?,?) ON CONFLICT(site_id) DO UPDATE SET profile_json=excluded.profile_json,checked_at=excluded.checked_at",id,string(raw),time.Now().UTC().Format(time.RFC3339Nano));return p,e
}

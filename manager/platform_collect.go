package main
import("context";"database/sql";"encoding/json";"fmt";"net/http";"mime";"io";"strings";"time")
func collectPlatformCategory(ctx context.Context,db *sql.DB,id int64)error{
 c:=scanClient();defer c.CloseIdleConnections();return collectPlatformCategoryWithClient(ctx,db,id,c)
}
func collectPlatformCategoryWithClient(ctx context.Context,db *sql.DB,id int64,c *http.Client)error{
 var raw string;if e:=db.QueryRowContext(ctx,"SELECT url FROM directories WHERE id=?",id).Scan(&raw);e!=nil{return e}
 u,e:=normalizeURL(raw);if e!=nil{return e};req,e:=http.NewRequestWithContext(ctx,"GET",u,nil);if e!=nil{return e}
 req.Header.Set("User-Agent","BacklinkManager/0.1")
 r,e:=c.Do(req);if e!=nil{return e};defer r.Body.Close()
 typ,_,e:=mime.ParseMediaType(r.Header.Get("Content-Type"));if e!=nil||typ!="text/html"||r.StatusCode!=200{return fmt.Errorf("unsupported platform response")}
 b,e:=io.ReadAll(io.LimitReader(r.Body,(2<<20)+1));if e!=nil{return e};if len(b)>2<<20{return fmt.Errorf("platform response too large")}
 p,e:=extractSiteProfile(strings.NewReader(string(b)),r.Request.URL.String());if e!=nil{return e}
 if e=initPlatformCategories(ctx,db);e!=nil{return e}
 // Automatic evidence is separate from manually reviewed category tags.
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS platform_auto_categories(directory_id INTEGER PRIMARY KEY REFERENCES directories(id),category TEXT NOT NULL,evidence TEXT NOT NULL,checked_at TEXT NOT NULL)");if e!=nil{return e}
 evidence,e:=json.Marshal(p);if e!=nil{return e}
 _,e=db.ExecContext(ctx,"INSERT INTO platform_auto_categories VALUES(?,?,?,?) ON CONFLICT(directory_id) DO UPDATE SET category=excluded.category,evidence=excluded.evidence,checked_at=excluded.checked_at",id,p.Category,string(evidence),time.Now().UTC().Format(time.RFC3339Nano));return e
}
func persistProfileMatches(ctx context.Context,db *sql.DB,siteID int64,limit int)([]PlatformMatch,error){
 var raw string;if e:=db.QueryRowContext(ctx,"SELECT profile_json FROM site_profiles WHERE site_id=?",siteID).Scan(&raw);e!=nil{return nil,e}
 var p SiteProfile;if e:=json.Unmarshal([]byte(raw),&p);e!=nil{return nil,e}
 if _,e:=expireAutoCategories(ctx,db,time.Now());e!=nil{return nil,e}
 matches,e:=matchPlatforms(ctx,db,siteID,p.Category,limit);if e!=nil{return nil,e}
 b,e:=json.Marshal(matches);if e!=nil{return nil,e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS site_match_snapshots(site_id INTEGER PRIMARY KEY REFERENCES sites(id),profile_json TEXT NOT NULL,matches_json TEXT NOT NULL,checked_at TEXT NOT NULL)");if e!=nil{return nil,e}
 _,e=db.ExecContext(ctx,"INSERT INTO site_match_snapshots VALUES(?,?,?,?) ON CONFLICT(site_id) DO UPDATE SET profile_json=excluded.profile_json,matches_json=excluded.matches_json,checked_at=excluded.checked_at",siteID,raw,string(b),time.Now().UTC().Format(time.RFC3339Nano));return matches,e
}

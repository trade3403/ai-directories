package main
import("context";"database/sql";"fmt";"net/url";"strings";"time")
func registerPublicationCandidate(ctx context.Context,db *sql.DB,siteID int64,source,target,evidence string)(int64,error){
 if strings.TrimSpace(evidence)==""||len(evidence)>4096{return 0,fmt.Errorf("source evidence required")}
 s,e:=backlinkURL(source);if e!=nil{return 0,e};t,e:=backlinkURL(target);if e!=nil{return 0,e}
 su,_:=url.Parse(s);tu,_:=url.Parse(t)
 var domain string;if e=db.QueryRowContext(ctx,"SELECT domain FROM sites WHERE id=?",siteID).Scan(&domain);e!=nil{return 0,e}
 if tu.Hostname()!=domain||su.Hostname()==domain||strings.HasSuffix(su.Hostname(),"."+domain){return 0,fmt.Errorf("invalid backlink scope")}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS publication_candidates(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),reported_evidence TEXT NOT NULL,reported_at TEXT NOT NULL)");e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO backlinks(site_id,source_url,target_url) VALUES(?,?,?) ON CONFLICT(site_id,source_url,target_url) DO NOTHING",siteID,s,t);e!=nil{return 0,e}
 var id int64;if e=tx.QueryRowContext(ctx,"SELECT id FROM backlinks WHERE site_id=? AND source_url=? AND target_url=?",siteID,s,t).Scan(&id);e!=nil{return 0,e}
 if _,e=tx.ExecContext(ctx,"INSERT INTO publication_candidates VALUES(?,?,?) ON CONFLICT(backlink_id) DO NOTHING",id,evidence,time.Now().UTC().Format(time.RFC3339Nano));e!=nil{return 0,e};return id,tx.Commit()
}

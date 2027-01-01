package main
import("context";"database/sql";"net/url";"sort";"fmt")
type SiteCandidate struct{DirectoryID int64;URL,Policy string;Competitors int}
func siteCandidates(ctx context.Context,db *sql.DB,siteID int64,limit int)([]SiteCandidate,error){
 if limit<1||limit>1000{return nil,fmt.Errorf("invalid limit")}
 var domain string;if e:=db.QueryRowContext(ctx,"SELECT domain FROM sites WHERE id=?",siteID).Scan(&domain);e!=nil{return nil,e}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS competitors(site_id INTEGER NOT NULL REFERENCES sites(id), competitor_id INTEGER NOT NULL REFERENCES sites(id), PRIMARY KEY(site_id,competitor_id), CHECK(site_id<>competitor_id))");if e!=nil{return nil,e}
 gaps,e:=backlinkGaps(ctx,db,siteID);if e!=nil{return nil,e};counts:=map[string]int{};for _,g:=range gaps{counts[g.Host]=g.Competitors}
 rows,e:=db.QueryContext(ctx,"SELECT source_url FROM backlinks WHERE site_id=?",siteID);if e!=nil{return nil,e}
 owned:=map[string]bool{domain:true};for rows.Next(){var s string;if e=rows.Scan(&s);e!=nil{rows.Close();return nil,e};if u,err:=url.Parse(s);err==nil{owned[u.Hostname()]=true}};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 rows,e=db.QueryContext(ctx,"SELECT id,url,policy FROM directories WHERE policy IN ('free_candidate_review','free_signal_review')");if e!=nil{return nil,e};defer rows.Close()
 out:=[]SiteCandidate{};for rows.Next(){var c SiteCandidate;if e=rows.Scan(&c.DirectoryID,&c.URL,&c.Policy);e!=nil{return nil,e};u,err:=url.Parse(c.URL);if err!=nil||u.Hostname()==""||owned[u.Hostname()]{continue};c.Competitors=counts[u.Hostname()];out=append(out,c)}
 if e=rows.Err();e!=nil{return nil,e}
 sort.Slice(out,func(i,j int)bool{a,b:=out[i],out[j];if a.Policy!=b.Policy{return a.Policy=="free_candidate_review"};if a.Competitors!=b.Competitors{return a.Competitors>b.Competitors};return a.DirectoryID<b.DirectoryID})
 if len(out)>limit{out=out[:limit]};return out,nil
}

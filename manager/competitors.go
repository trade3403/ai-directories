package main
import("context";"database/sql";"fmt";"net/url";"sort")
type BacklinkGap struct{Host string;Competitors int}
func addCompetitor(ctx context.Context,db *sql.DB,siteID int64,domain string)(Site,error){
 var own string
 if e:=db.QueryRowContext(ctx,"SELECT domain FROM sites WHERE id=?",siteID).Scan(&own);e!=nil{return Site{},e}
 h,e:=normalizeDomain(domain);if e!=nil{return Site{},e};if h==own{return Site{},fmt.Errorf("self competitor")}
 c,e:=registerSite(ctx,db,h);if e!=nil{return Site{},e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS competitors(site_id INTEGER NOT NULL REFERENCES sites(id), competitor_id INTEGER NOT NULL REFERENCES sites(id), PRIMARY KEY(site_id,competitor_id), CHECK(site_id<>competitor_id))");if e!=nil{return Site{},e}
 _,e=db.ExecContext(ctx,"INSERT INTO competitors VALUES(?,?) ON CONFLICT DO NOTHING",siteID,c.ID);return c,e
}
func backlinkGaps(ctx context.Context,db *sql.DB,siteID int64)([]BacklinkGap,error){
 rows,e:=db.QueryContext(ctx,"SELECT site_id,source_url FROM backlinks WHERE site_id=? OR site_id IN (SELECT competitor_id FROM competitors WHERE site_id=?)",siteID,siteID);if e!=nil{return nil,e};defer rows.Close()
 own:=map[string]bool{};other:=map[string]map[int64]bool{}
 for rows.Next(){var id int64;var raw string;if e=rows.Scan(&id,&raw);e!=nil{return nil,e};u,e:=url.Parse(raw);if e!=nil||u.Hostname()==""{continue};h:=u.Hostname();if id==siteID{own[h]=true}else{if other[h]==nil{other[h]=map[int64]bool{}};other[h][id]=true}}
 if e=rows.Err();e!=nil{return nil,e}
 out:=[]BacklinkGap{};for h,ids:=range other{if !own[h]{out=append(out,BacklinkGap{h,len(ids)})}}
 sort.Slice(out,func(i,j int)bool{if out[i].Competitors!=out[j].Competitors{return out[i].Competitors>out[j].Competitors};return out[i].Host<out[j].Host});return out,nil
}

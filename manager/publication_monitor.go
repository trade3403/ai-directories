package main
import("context";"database/sql";"fmt";"time")
type PublicationVerifier func(context.Context,*sql.DB,int64)(BacklinkCheck,error)
func monitorPublications(ctx context.Context,db *sql.DB,site int64,now time.Time,interval time.Duration,limit int,verify PublicationVerifier)(map[string]int,error){
 out:=map[string]int{}
 if site<1||interval<time.Hour||limit<1||limit>100||verify==nil{return out,fmt.Errorf("invalid monitoring scope or limits")}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS publication_monitor_attempts(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),attempted_at INTEGER NOT NULL)");if e!=nil{return out,e}
 rows,e:=db.QueryContext(ctx,"SELECT p.backlink_id FROM publication_candidates p JOIN backlinks b ON b.id=p.backlink_id LEFT JOIN publication_monitor_attempts a ON a.backlink_id=p.backlink_id WHERE b.site_id=? AND (a.attempted_at IS NULL OR a.attempted_at<=?) ORDER BY COALESCE(a.attempted_at,0),p.backlink_id LIMIT ?",site,now.Add(-interval).UnixNano(),limit);if e!=nil{return out,e}
 var ids []int64;for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{
 if e=ctx.Err();e!=nil{return out,e}
 r,e:=db.ExecContext(ctx,"INSERT INTO publication_monitor_attempts VALUES(?,?) ON CONFLICT(backlink_id) DO UPDATE SET attempted_at=excluded.attempted_at WHERE attempted_at<=?",id,now.UnixNano(),now.Add(-interval).UnixNano());if e!=nil{return out,e};n,e:=r.RowsAffected();if e!=nil{return out,e};if n==0{continue}
 v,e:=verify(ctx,db,id);if e!=nil{out["error"]++}else{out[v.State]++}
 }
 return out,nil
}

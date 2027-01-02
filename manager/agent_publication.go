package main
import("context";"database/sql";"time")
func agentCheckBacklinks(ctx context.Context,db *sql.DB,site int64,now time.Time,verify PublicationVerifier,check BacklinkBatchFunc)(map[string]int,error){
 if _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS publication_candidates(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),reported_evidence TEXT NOT NULL,reported_at TEXT NOT NULL)");e!=nil{return nil,e}
 out,e:=monitorPublications(ctx,db,site,now,24*time.Hour,20,verify);if e!=nil{return out,e}
 rows,e:=db.QueryContext(ctx,"SELECT b.id FROM backlinks b WHERE b.site_id=? AND NOT EXISTS(SELECT 1 FROM publication_candidates p WHERE p.backlink_id=b.id) ORDER BY b.id LIMIT 20",site);if e!=nil{return out,e}
 var ids []int64;for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{if e=ctx.Err();e!=nil{return out,e};v,e:=check(ctx,db,id);if e!=nil{return out,e};out[v.State]++}
 return out,nil
}

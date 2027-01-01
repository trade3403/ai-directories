package main
import("context";"database/sql";"fmt";"time")
type SiteCollectFunc func(context.Context,*sql.DB,int64)(SiteProfile,error)
type SiteBatchResult struct{Succeeded,Failed int}
func collectSites(ctx context.Context,db *sql.DB,limit,attempts int,collect SiteCollectFunc)(SiteBatchResult,error){
 var out SiteBatchResult
 if limit<1||limit>100||attempts<1||attempts>3{return out,fmt.Errorf("invalid batch bounds")}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS site_collection_attempts(id INTEGER PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),attempt INTEGER NOT NULL,error TEXT NOT NULL,checked_at TEXT NOT NULL)");if e!=nil{return out,e}
 rows,e:=db.QueryContext(ctx,"SELECT id FROM sites ORDER BY id LIMIT ?",limit);if e!=nil{return out,e}
 var ids []int64
 for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)}
 e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{
 var failure error
 for i:=1;i<=attempts;i++{
 if e=ctx.Err();e!=nil{return out,e}
 _,failure=collect(ctx,db,id)
 msg:="";if failure!=nil{msg=failure.Error()}
 if _,e=db.ExecContext(ctx,"INSERT INTO site_collection_attempts(site_id,attempt,error,checked_at) VALUES(?,?,?,?)",id,i,msg,time.Now().UTC().Format(time.RFC3339Nano));e!=nil{return out,e}
 if failure==nil{break}
 if i<attempts{timer:=time.NewTimer(time.Second*time.Duration(i));select{case <-ctx.Done():timer.Stop();return out,ctx.Err();case <-timer.C:}}
 }
 if failure==nil{out.Succeeded++}else{out.Failed++}
 }
 return out,nil
}

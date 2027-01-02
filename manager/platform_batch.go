package main
import("context";"database/sql";"encoding/json";"fmt";"strings";"time")
type PlatformBatchResult struct{Collected,Failed,Approved int}
type PlatformCollector func(context.Context,*sql.DB,int64)error
func reviewAutoCategory(ctx context.Context,db *sql.DB,id int64)(bool,error){
 var category,raw,policy string
 e:=db.QueryRowContext(ctx,"SELECT a.category,a.evidence,d.policy FROM platform_auto_categories a JOIN directories d ON d.id=a.directory_id WHERE a.directory_id=?",id).Scan(&category,&raw,&policy);if e!=nil{return false,e}
 if e=initPlatformCategories(ctx,db);e!=nil{return false,e}
 if _,e=db.ExecContext(ctx,"DELETE FROM platform_categories WHERE directory_id=? AND evidence LIKE 'auto-review: %'",id);e!=nil{return false,e}
 if policy!="free_candidate_review"&&policy!="free_signal_review"{return false,nil}
 if !validMatchCategory(category)||category=="general"{return false,nil}
 var p SiteProfile;if e=json.Unmarshal([]byte(raw),&p);e!=nil{return false,e}
 // Require independently matching title and description signals.
 if siteCategory(SiteProfile{Title:p.Title})!=category||siteCategory(SiteProfile{Description:p.Description})!=category||strings.TrimSpace(p.SourceURL)==""{return false,nil}
 if e=initPlatformCategories(ctx,db);e!=nil{return false,e}
 // Preserve existing manually reviewed evidence. Automatic approvals remain distinguishable.
 r,e:=db.ExecContext(ctx,"INSERT INTO platform_categories(directory_id,category,evidence) VALUES(?,?,?) ON CONFLICT(directory_id,category) DO NOTHING",id,category,"auto-review: "+p.SourceURL+" | title and description agree");if e!=nil{return false,e};n,e:=r.RowsAffected();return n==1,e
}
func batchPlatformCategories(ctx context.Context,db *sql.DB,limit int,collect PlatformCollector)(PlatformBatchResult,error){
 var out PlatformBatchResult
 if limit<1||limit>100||collect==nil{return out,fmt.Errorf("invalid batch")}
 if _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS platform_auto_categories(directory_id INTEGER PRIMARY KEY REFERENCES directories(id),category TEXT NOT NULL,evidence TEXT NOT NULL,checked_at TEXT NOT NULL)");e!=nil{return out,e}
 if _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS platform_category_attempts(directory_id INTEGER PRIMARY KEY REFERENCES directories(id),attempted_at INTEGER NOT NULL,error TEXT NOT NULL)");e!=nil{return out,e}
 rows,e:=db.QueryContext(ctx,"SELECT d.id FROM directories d LEFT JOIN platform_category_attempts a ON a.directory_id=d.id WHERE d.policy IN ('free_candidate_review','free_signal_review') ORDER BY COALESCE(a.attempted_at,0),d.id LIMIT ?",limit);if e!=nil{return out,e}
 var ids []int64;for rows.Next(){var id int64;if e=rows.Scan(&id);e!=nil{rows.Close();return out,e};ids=append(ids,id)};e=rows.Err();rows.Close();if e!=nil{return out,e}
 for _,id:=range ids{if e=ctx.Err();e!=nil{return out,e};err:=collect(ctx,db,id);msg:="";if err!=nil{out.Failed++;msg=err.Error()}else{out.Collected++;ok,err:=reviewAutoCategory(ctx,db,id);if err!=nil{return out,err};if ok{out.Approved++}}
 if _,e=db.ExecContext(ctx,"INSERT INTO platform_category_attempts VALUES(?,?,?) ON CONFLICT(directory_id) DO UPDATE SET attempted_at=excluded.attempted_at,error=excluded.error",id,time.Now().UnixNano(),msg);e!=nil{return out,e}
 };return out,nil
}

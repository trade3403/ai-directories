package main
import("context";"database/sql";"time")
func expireAutoCategories(ctx context.Context,db *sql.DB,now time.Time)(int64,error){
 if e:=initPlatformCategories(ctx,db);e!=nil{return 0,e}
 if _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS platform_auto_categories(directory_id INTEGER PRIMARY KEY REFERENCES directories(id),category TEXT NOT NULL,evidence TEXT NOT NULL,checked_at TEXT NOT NULL)");e!=nil{return 0,e}
 r,e:=db.ExecContext(ctx,"DELETE FROM platform_categories WHERE evidence LIKE 'auto-review: %' AND NOT EXISTS(SELECT 1 FROM platform_auto_categories a JOIN directories d ON d.id=a.directory_id WHERE a.directory_id=platform_categories.directory_id AND a.category=platform_categories.category AND d.policy IN ('free_candidate_review','free_signal_review') AND julianday(a.checked_at)>=julianday(?))",now.Add(-7*24*time.Hour).UTC().Format(time.RFC3339Nano));if e!=nil{return 0,e};return r.RowsAffected()
}

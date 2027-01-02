package main
import("context";"database/sql";"fmt";"strings";"time")
func initSubmissionAuthorization(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_authorizations(plan_id INTEGER PRIMARY KEY REFERENCES submission_plans(id),actor TEXT NOT NULL,expires_at INTEGER NOT NULL,revoked INTEGER NOT NULL DEFAULT 0 CHECK(revoked IN (0,1)))");return e
}
func authorizeSubmissionPlan(ctx context.Context,db *sql.DB,id int64,actor string,now time.Time,ttl time.Duration)error{
 actor=strings.TrimSpace(actor);if actor==""||len(actor)>128||ttl<=0||ttl>24*time.Hour{return fmt.Errorf("invalid authorization")}
 if e:=initSubmissionAuthorization(ctx,db);e!=nil{return e}
 r,e:=db.ExecContext(ctx,"INSERT INTO submission_authorizations(plan_id,actor,expires_at) SELECT id,?,? FROM submission_plans WHERE id=? AND state='planned' ON CONFLICT(plan_id) DO NOTHING",actor,now.Add(ttl).UnixNano(),id);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("plan not eligible or authorization already exists")};return nil
}
func revokeSubmissionAuthorization(ctx context.Context,db *sql.DB,id int64)error{
 if e:=initSubmissionAuthorization(ctx,db);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"UPDATE submission_authorizations SET revoked=1 WHERE plan_id=?",id);return e
}
func checkSubmissionAuthorization(ctx context.Context,db *sql.DB,id int64,now time.Time)error{
 if e:=initSubmissionAuthorization(ctx,db);e!=nil{return e}
 var review int64;var target,stored string
 e:=db.QueryRowContext(ctx,"SELECT p.review_id,p.target_url,d.url FROM submission_plans p JOIN submission_authorizations a ON a.plan_id=p.id JOIN directories d ON d.id=p.directory_id WHERE p.id=? AND p.state='planned' AND a.revoked=0 AND a.expires_at>?",id,now.UnixNano()).Scan(&review,&target,&stored);if e!=nil{return e}
 normalized,e:=normalizeURL(stored);if e!=nil||normalized!=target{return fmt.Errorf("submission target changed")}
 _,e=approvedPromotion(ctx,db,review);return e
}

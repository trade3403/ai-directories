package main
import("context";"database/sql";"fmt";"time")
// Claim is a dry-run reservation only. No network operation is performed.
// Claims are deliberately not retried automatically, even after process failure.
func claimSubmission(ctx context.Context,db *sql.DB,id int64,now time.Time,enabled bool)error{
 if !enabled{return fmt.Errorf("submission claim disabled")}
 if e:=checkSubmissionEligibility(ctx,db,id,now);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_claims(plan_id INTEGER PRIMARY KEY REFERENCES submission_plans(id),site_id INTEGER NOT NULL,directory_id INTEGER NOT NULL,claimed_at INTEGER NOT NULL,UNIQUE(site_id,directory_id))");if e!=nil{return e}
 r,e:=db.ExecContext(ctx,`INSERT INTO submission_claims(plan_id,site_id,directory_id,claimed_at)
 SELECT p.id,p.site_id,p.directory_id,? FROM submission_plans p
 JOIN submission_authorizations a ON a.plan_id=p.id JOIN submission_eligibility g ON g.plan_id=p.id
 JOIN promotion_reviews v ON v.id=p.review_id JOIN directories d ON d.id=p.directory_id
 WHERE p.id=? AND p.state='planned' AND v.state='approved' AND a.revoked=0 AND a.expires_at>?
 AND g.free=1 AND g.no_reciprocal=1 AND g.no_badge=1 AND g.checked_at<=? AND g.checked_at>?
 AND d.policy IN ('free_candidate_review','free_signal_review')
 ON CONFLICT DO NOTHING`,now.UnixNano(),id,now.UnixNano(),now.UnixNano(),now.Add(-24*time.Hour).UnixNano());if e!=nil{return e}
 n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("claim denied or already reserved")};return nil
}

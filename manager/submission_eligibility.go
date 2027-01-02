package main
import("context";"database/sql";"fmt";"strings";"time")
type SubmissionEligibility struct{Free,NoReciprocal,NoBadge bool;Evidence,Actor string}
func initSubmissionEligibility(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_eligibility(plan_id INTEGER PRIMARY KEY REFERENCES submission_plans(id),free INTEGER NOT NULL,no_reciprocal INTEGER NOT NULL,no_badge INTEGER NOT NULL,evidence TEXT NOT NULL,actor TEXT NOT NULL,checked_at INTEGER NOT NULL)");return e
}
func recordSubmissionEligibility(ctx context.Context,db *sql.DB,id int64,v SubmissionEligibility,now time.Time)error{
 if strings.TrimSpace(v.Evidence)==""||len(v.Evidence)>4096||strings.TrimSpace(v.Actor)==""||len(v.Actor)>128{return fmt.Errorf("review evidence and actor required")}
 if e:=initSubmissionEligibility(ctx,db);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"INSERT INTO submission_eligibility VALUES(?,?,?,?,?,?,?) ON CONFLICT(plan_id) DO UPDATE SET free=excluded.free,no_reciprocal=excluded.no_reciprocal,no_badge=excluded.no_badge,evidence=excluded.evidence,actor=excluded.actor,checked_at=excluded.checked_at",id,v.Free,v.NoReciprocal,v.NoBadge,v.Evidence,v.Actor,now.UnixNano());return e
}
func checkSubmissionEligibility(ctx context.Context,db *sql.DB,id int64,now time.Time)error{
 if e:=checkSubmissionAuthorization(ctx,db,id,now);e!=nil{return e}
 if e:=initSubmissionEligibility(ctx,db);e!=nil{return e}
 var n int
 e:=db.QueryRowContext(ctx,"SELECT count(*) FROM submission_eligibility WHERE plan_id=? AND free=1 AND no_reciprocal=1 AND no_badge=1 AND checked_at<=? AND checked_at>?",id,now.UnixNano(),now.Add(-24*time.Hour).UnixNano()).Scan(&n);if e!=nil{return e};if n!=1{return fmt.Errorf("current free no-reciprocal no-badge evidence required")};return nil
}

package main
import("context";"database/sql";"fmt";"strings";"time")
func recordSubmissionDryRun(ctx context.Context,db *sql.DB,id int64,state,evidence string,now time.Time)error{
 switch state{case "dry_run_passed","dry_run_failed","uncertain":default:return fmt.Errorf("invalid dry-run outcome")}
 if strings.TrimSpace(evidence)==""||len(evidence)>16384{return fmt.Errorf("bounded evidence required")}
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_results(plan_id INTEGER PRIMARY KEY REFERENCES submission_claims(plan_id),state TEXT NOT NULL,evidence TEXT NOT NULL,finished_at INTEGER NOT NULL)");if e!=nil{return e}
 r,e:=db.ExecContext(ctx,"INSERT INTO submission_results SELECT plan_id,?,?,? FROM submission_claims WHERE plan_id=? AND claimed_at<=? ON CONFLICT(plan_id) DO NOTHING",state,evidence,now.UnixNano(),id,now.UnixNano());if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("claim missing or outcome already recorded")};return nil
}

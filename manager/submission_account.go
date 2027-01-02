package main
import("context";"database/sql";"fmt";"regexp";"time")
var accountRefPattern=regexp.MustCompile(`^vault:[a-zA-Z0-9_-]{1,80}$`)
func initSubmissionAccounts(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_accounts(id INTEGER PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),directory_id INTEGER NOT NULL REFERENCES directories(id),credential_ref TEXT NOT NULL,expires_at INTEGER NOT NULL,revoked INTEGER NOT NULL DEFAULT 0,UNIQUE(site_id,directory_id,credential_ref))");return e
}
func registerSubmissionAccount(ctx context.Context,db *sql.DB,site,dir int64,ref string,now time.Time,ttl time.Duration)(int64,error){
 if !accountRefPattern.MatchString(ref)||ttl<=0||ttl>24*time.Hour{return 0,fmt.Errorf("invalid account reference or expiry")}
 if e:=initSubmissionAccounts(ctx,db);e!=nil{return 0,e}
 r,e:=db.ExecContext(ctx,"INSERT INTO submission_accounts(site_id,directory_id,credential_ref,expires_at) VALUES(?,?,?,?)",site,dir,ref,now.Add(ttl).UnixNano());if e!=nil{return 0,e};return r.LastInsertId()
}
func submissionAccountReference(ctx context.Context,db *sql.DB,plan,account int64,now time.Time)(string,error){
 if e:=checkSubmissionEligibility(ctx,db,plan,now);e!=nil{return "",e}
 if e:=initSubmissionAccounts(ctx,db);e!=nil{return "",e}
 var ref string;e:=db.QueryRowContext(ctx,"SELECT a.credential_ref FROM submission_accounts a JOIN submission_plans p ON p.site_id=a.site_id AND p.directory_id=a.directory_id WHERE p.id=? AND a.id=? AND a.revoked=0 AND a.expires_at>?",plan,account,now.UnixNano()).Scan(&ref);return ref,e
}
func revokeSubmissionAccount(ctx context.Context,db *sql.DB,id int64)error{
 if e:=initSubmissionAccounts(ctx,db);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"UPDATE submission_accounts SET revoked=1 WHERE id=?",id);return e
}

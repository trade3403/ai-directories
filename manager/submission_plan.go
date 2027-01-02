package main
import("context";"database/sql";"fmt";"crypto/rand";"encoding/hex";"encoding/json";"time")
type SubmissionPlan struct{ID int64;Session,State string}
func createSubmissionPlan(ctx context.Context,db *sql.DB,reviewID int64,enabled bool)(SubmissionPlan,error){
 var p SubmissionPlan
 if !enabled{return p,fmt.Errorf("submission planning disabled")}
 fields,e:=approvedPromotion(ctx,db,reviewID);if e!=nil{return p,e}
 var site,dir int64;var target string
 if e=db.QueryRowContext(ctx,"SELECT r.site_id,r.directory_id,d.url FROM promotion_reviews r JOIN directories d ON d.id=r.directory_id WHERE r.id=?",reviewID).Scan(&site,&dir,&target);e!=nil{return p,e}
 target,e=normalizeURL(target);if e!=nil{return p,e}
 raw,e:=json.Marshal(fields);if e!=nil{return p,e}
 var nonce [16]byte;if _,e=rand.Read(nonce[:]);e!=nil{return p,e};session:=hex.EncodeToString(nonce[:])
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS submission_plans(id INTEGER PRIMARY KEY,review_id INTEGER UNIQUE NOT NULL REFERENCES promotion_reviews(id),site_id INTEGER NOT NULL REFERENCES sites(id),directory_id INTEGER NOT NULL REFERENCES directories(id),target_url TEXT NOT NULL,fields_json TEXT NOT NULL,session TEXT UNIQUE NOT NULL,state TEXT NOT NULL CHECK(state IN ('planned','cancelled')),created_at INTEGER NOT NULL)");if e!=nil{return p,e}
 _,e=db.ExecContext(ctx,"INSERT INTO submission_plans(review_id,site_id,directory_id,target_url,fields_json,session,state,created_at) VALUES(?,?,?,?,?,?,'planned',?) ON CONFLICT(review_id) DO NOTHING",reviewID,site,dir,target,string(raw),session,time.Now().Unix());if e!=nil{return p,e}
 e=db.QueryRowContext(ctx,"SELECT id,session,state FROM submission_plans WHERE review_id=?",reviewID).Scan(&p.ID,&p.Session,&p.State);return p,e
}

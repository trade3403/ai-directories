package main
import("context";"database/sql")
type PublicationReport struct{
 Total int `json:"total"`
 Observed int `json:"observed"`
 Missing int `json:"missing"`
 Unavailable int `json:"unavailable"`
 Unchecked int `json:"unchecked"`
 Other int `json:"other"`
}
func publicationReport(ctx context.Context,db *sql.DB,site int64)(PublicationReport,error){
 var v PublicationReport
 for _,q:=range []string{"CREATE TABLE IF NOT EXISTS publication_candidates(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),reported_evidence TEXT NOT NULL,reported_at TEXT NOT NULL)","CREATE TABLE IF NOT EXISTS backlink_checks(backlink_id INTEGER PRIMARY KEY REFERENCES backlinks(id),state TEXT NOT NULL,http_status INTEGER NOT NULL,final_url TEXT NOT NULL,evidence TEXT NOT NULL,error TEXT NOT NULL,checked_at TEXT NOT NULL)"}{if _,e:=db.ExecContext(ctx,q);e!=nil{return v,e}}
 e:=db.QueryRowContext(ctx,"SELECT COUNT(*),COALESCE(SUM(c.state='observed_static'),0),COALESCE(SUM(c.state='not_observed_static'),0),COALESCE(SUM(c.state='unavailable'),0),COALESCE(SUM(c.backlink_id IS NULL),0) FROM publication_candidates p JOIN backlinks b ON b.id=p.backlink_id LEFT JOIN backlink_checks c ON c.backlink_id=b.id WHERE b.site_id=?",site).Scan(&v.Total,&v.Observed,&v.Missing,&v.Unavailable,&v.Unchecked)
 v.Other=v.Total-v.Observed-v.Missing-v.Unavailable-v.Unchecked;return v,e
}

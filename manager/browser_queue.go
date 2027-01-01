package main
import("database/sql";"fmt")
type BrowserCandidate struct{DirectoryID int64;URL string;Reason string}
func browserQueue(db *sql.DB,limit int)([]BrowserCandidate,error){
 if limit<1||limit>1000{return nil,fmt.Errorf("limit must be 1..1000")}
 rows,e:=db.Query(`SELECT d.id,d.url,CASE WHEN s.policy='conflict_review' THEN 'policy_conflict' WHEN s.policy IN ('free_signal_review','free_candidate_review','waiver_only_review') THEN 'policy_confirmation' ELSE 'rendered_page_review' END FROM directories d JOIN scan_evidence s ON d.id=s.directory_id WHERE s.http_status=200 AND s.policy IN ('unknown','conflict_review','free_signal_review','free_candidate_review','waiver_only_review') ORDER BY CASE s.policy WHEN 'conflict_review' THEN 0 WHEN 'free_candidate_review' THEN 1 WHEN 'free_signal_review' THEN 2 WHEN 'waiver_only_review' THEN 3 ELSE 4 END,d.id LIMIT ?`,limit)
 if e!=nil{return nil,e};defer rows.Close()
 var out []BrowserCandidate
 for rows.Next(){var c BrowserCandidate;if e=rows.Scan(&c.DirectoryID,&c.URL,&c.Reason);e!=nil{return nil,e};out=append(out,c)}
 return out,rows.Err()
}

package main
import("database/sql";"encoding/json";"io";"net/url";"strings";"fmt")
type directoryRecord struct { URL string `json:"url"`; SubmissionURL string `json:"submission_url"` }
type importStats struct { Added, Duplicate, Invalid int }
func normalizeURL(raw string)(string,error){
 u,e:=url.Parse(strings.TrimSpace(raw))
 if e!=nil || u==nil || (u.Scheme!="http" && u.Scheme!="https") || u.Hostname()=="" || u.User!=nil {return "",fmt.Errorf("invalid URL")}
 u.Host=strings.ToLower(u.Host);u.Fragment=""
 if u.Path==""{u.Path="/"}
 return u.String(),nil
}
func importDirectories(db *sql.DB,r io.Reader)(importStats,error){
 var s importStats
 var rows []directoryRecord
 if e:=json.NewDecoder(r).Decode(&rows);e!=nil{return s,e}
 tx,e:=db.Begin();if e!=nil{return s,e};defer tx.Rollback()
 for _,row:=range rows{
 raw:=row.SubmissionURL;if raw==""{raw=row.URL}
 u,e:=normalizeURL(raw);if e!=nil{s.Invalid++;continue}
 result,e:=tx.Exec("INSERT INTO directories(url,policy) VALUES(?, 'unknown') ON CONFLICT(url) DO NOTHING",u);if e!=nil{return s,e}
 n,e:=result.RowsAffected();if e!=nil{return s,e};if n==1{s.Added++}else{s.Duplicate++}
 }
 return s,tx.Commit()
}

package main
import("context";"database/sql";"encoding/json";"fmt";"io";"net/url";"strings")
type BacklinkInput struct{SourceURL string `json:"source_url"`;TargetURL string `json:"target_url"`}
type BacklinkImportResult struct{Added,Duplicate,Invalid int}
func backlinkURL(raw string)(string,error){
 u,e:=url.Parse(strings.TrimSpace(raw));if e!=nil||u.User!=nil||u.Hostname()==""||(u.Scheme!="http"&&u.Scheme!="https"){return "",fmt.Errorf("invalid URL")}
 if u.Port()!=""&&u.Port()!="80"&&u.Port()!="443"{return "",fmt.Errorf("invalid port")}
 u.Host=strings.ToLower(u.Host);u.Fragment="";if u.Path==""{u.Path="/"};return u.String(),nil
}
func importBacklinks(ctx context.Context,db *sql.DB,siteID int64,r io.Reader)(BacklinkImportResult,error){
 var out BacklinkImportResult;var domain string
 if e:=db.QueryRowContext(ctx,"SELECT domain FROM sites WHERE id=?",siteID).Scan(&domain);e!=nil{return out,e}
 raw,e:=io.ReadAll(io.LimitReader(r,(4<<20)+1));if e!=nil{return out,e};if len(raw)>4<<20{return out,fmt.Errorf("input too large")}
 var entries []BacklinkInput;if e=json.Unmarshal(raw,&entries);e!=nil{return out,e};if len(entries)>10000{return out,fmt.Errorf("too many entries")}
 tx,e:=db.BeginTx(ctx,nil);if e!=nil{return out,e};defer tx.Rollback()
 for _,v:=range entries{
 s,se:=backlinkURL(v.SourceURL);t,te:=backlinkURL(v.TargetURL);if se!=nil||te!=nil{out.Invalid++;continue}
 su,_:=url.Parse(s);tu,_:=url.Parse(t)
 if tu.Hostname()!=domain||su.Hostname()==domain||strings.HasSuffix(su.Hostname(),"."+domain){out.Invalid++;continue}
 res,e:=tx.ExecContext(ctx,"INSERT INTO backlinks(site_id,source_url,target_url) VALUES(?,?,?) ON CONFLICT(site_id,source_url,target_url) DO NOTHING",siteID,s,t);if e!=nil{return out,e};n,e:=res.RowsAffected();if e!=nil{return out,e};if n==1{out.Added++}else{out.Duplicate++}
 }
 return out,tx.Commit()
}

package main
import("context";"database/sql";"encoding/json";"fmt";"strings";"unicode/utf8";"time")
type PromotionDraft struct{SiteID,DirectoryID int64;Name,Description,Website,Language,SourceURL,Mode string}
func boundedDraftText(s string,max int)string{
 s=strings.Join(strings.Fields(s)," ");if utf8.RuneCountInString(s)>max{s=string([]rune(s)[:max])};return s
}
func buildPromotionDraft(ctx context.Context,db *sql.DB,siteID,directoryID int64)(PromotionDraft,error){
 var d PromotionDraft;var domain,raw string
 if e:=db.QueryRowContext(ctx,"SELECT s.domain,p.profile_json FROM sites s JOIN site_profiles p ON p.site_id=s.id WHERE s.id=?",siteID).Scan(&domain,&raw);e!=nil{return d,e}
 var p SiteProfile;if e:=json.Unmarshal([]byte(raw),&p);e!=nil{return d,e}
 if _,e:=expireAutoCategories(ctx,db,time.Now());e!=nil{return d,e}
 matches,e:=matchPlatforms(ctx,db,siteID,p.Category,1000);if e!=nil{return d,e}
 found:=false;for _,m:=range matches{if m.DirectoryID==directoryID{found=true;break}};if !found{return d,fmt.Errorf("platform not eligible for draft")}
 name:=p.Name;if strings.TrimSpace(name)==""{name=p.Title};desc:=p.Description;if strings.TrimSpace(desc)==""{desc=p.Summary}
 d=PromotionDraft{SiteID:siteID,DirectoryID:directoryID,Name:boundedDraftText(name,120),Description:boundedDraftText(desc,1000),Website:"https://"+domain+"/",Language:p.Language,SourceURL:p.SourceURL,Mode:"source_extract_review"}
 if d.Name==""||d.Description==""||d.SourceURL==""{return PromotionDraft{},fmt.Errorf("insufficient source evidence")}
 return d,nil
}

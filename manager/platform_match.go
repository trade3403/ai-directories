package main
import("context";"database/sql";"fmt";"sort";"strings")
type PlatformMatch struct{SiteCandidate;Category,Reason string;Score int}
func validMatchCategory(s string)bool{switch s{case "image_tools","video_tools","hosting","developer_tools","education","ai_tools","general":return true};return false}
func initPlatformCategories(ctx context.Context,db *sql.DB)error{
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS platform_categories(directory_id INTEGER NOT NULL REFERENCES directories(id),category TEXT NOT NULL,evidence TEXT NOT NULL,PRIMARY KEY(directory_id,category))");return e
}
func setPlatformCategory(ctx context.Context,db *sql.DB,id int64,category,evidence string)error{
 if !validMatchCategory(category)||strings.TrimSpace(evidence)==""||len(evidence)>4096{return fmt.Errorf("invalid category evidence")}
 if e:=initPlatformCategories(ctx,db);e!=nil{return e}
 _,e:=db.ExecContext(ctx,"INSERT INTO platform_categories VALUES(?,?,?) ON CONFLICT(directory_id,category) DO UPDATE SET evidence=excluded.evidence",id,category,evidence);return e
}
func matchPlatforms(ctx context.Context,db *sql.DB,siteID int64,category string,limit int)([]PlatformMatch,error){
 if !validMatchCategory(category)||limit<1||limit>1000{return nil,fmt.Errorf("invalid match configuration")}
 if e:=initPlatformCategories(ctx,db);e!=nil{return nil,e}
 candidates,e:=siteCandidates(ctx,db,siteID,1000);if e!=nil{return nil,e}
 rows,e:=db.QueryContext(ctx,"SELECT directory_id,category FROM platform_categories");if e!=nil{return nil,e}
 tags:=map[int64]map[string]bool{};for rows.Next(){var id int64;var c string;if e=rows.Scan(&id,&c);e!=nil{rows.Close();return nil,e};if tags[id]==nil{tags[id]=map[string]bool{}};tags[id][c]=true};e=rows.Err();rows.Close();if e!=nil{return nil,e}
 out:=[]PlatformMatch{}
 for _,c:=range candidates{m:=PlatformMatch{SiteCandidate:c,Category:category};t:=tags[c.DirectoryID];switch{case t[category]:m.Score=60;m.Reason="category_match";case t["general"]:m.Score=20;m.Reason="general_platform";default:continue}
 if c.Policy=="free_candidate_review"{m.Score+=20};n:=c.Competitors;if n>10{n=10};m.Score+=n;out=append(out,m)}
 sort.Slice(out,func(i,j int)bool{if out[i].Score!=out[j].Score{return out[i].Score>out[j].Score};return out[i].DirectoryID<out[j].DirectoryID});if len(out)>limit{out=out[:limit]};return out,nil
}

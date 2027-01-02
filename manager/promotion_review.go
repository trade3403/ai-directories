package main
import("context";"database/sql";"encoding/json";"fmt";"strings";"time")
func createReviewedDraft(ctx context.Context,db *sql.DB,requestID string,siteID,directoryID int64,l PromotionLimits,language string,cap int64,provider PromotionProvider)(int64,error){
 language=strings.ToLower(strings.TrimSpace(language))
 switch language{case "en","zh","ja","ko","es","fr","de","pt":default:return 0,fmt.Errorf("unsupported language")}
 d,e:=buildPromotionDraft(ctx,db,siteID,directoryID);if e!=nil{return 0,e}
 if provider==nil&&language!=strings.ToLower(strings.TrimSpace(d.Language)){return 0,fmt.Errorf("translation provider required")}
 var wrapped PromotionProvider
 if provider!=nil{wrapped=func(ctx context.Context,d PromotionDraft,l PromotionLimits,cap int64)(PromotionFields,int64,error){d.Language=language;return provider(ctx,d,l,cap)}}
 fields,e:=generatePromotion(ctx,db,requestID,siteID,directoryID,l,cap,wrapped);if e!=nil{return 0,e}
 if strings.ToLower(strings.TrimSpace(fields.Language))!=language{return 0,fmt.Errorf("provider language mismatch")}
 raw,e:=json.Marshal(fields);if e!=nil{return 0,e};source,e:=json.Marshal(d);if e!=nil{return 0,e}
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS promotion_reviews(id INTEGER PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),directory_id INTEGER NOT NULL REFERENCES directories(id),language TEXT NOT NULL,fields_json TEXT NOT NULL,source_json TEXT NOT NULL,state TEXT NOT NULL CHECK(state IN ('pending','approved','rejected')),created_at INTEGER NOT NULL)");if e!=nil{return 0,e}
 r,e:=db.ExecContext(ctx,"INSERT INTO promotion_reviews(site_id,directory_id,language,fields_json,source_json,state,created_at) VALUES(?,?,?,?,?,'pending',?)",siteID,directoryID,language,string(raw),string(source),time.Now().Unix());if e!=nil{return 0,e};return r.LastInsertId()
}
func prunePromotionCache(ctx context.Context,db *sql.DB,now time.Time)(int64,error){
 _,e:=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS promotion_cache(cache_key TEXT PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),directory_id INTEGER NOT NULL REFERENCES directories(id),language TEXT NOT NULL,fields_json TEXT NOT NULL,created_at INTEGER NOT NULL)");if e!=nil{return 0,e}
 r,e:=db.ExecContext(ctx,"DELETE FROM promotion_cache WHERE created_at<?",now.Add(-30*24*time.Hour).Unix());if e!=nil{return 0,e};return r.RowsAffected()
}

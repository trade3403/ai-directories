package main
import("context";"database/sql";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"strings";"time")
func cachedPromotion(ctx context.Context,db *sql.DB,siteID,directoryID int64,l PromotionLimits,language string)(PromotionFields,bool,error){
 var out PromotionFields
 d,e:=buildPromotionDraft(ctx,db,siteID,directoryID);if e!=nil{return out,false,e}
 language=strings.ToLower(strings.TrimSpace(language));source:=strings.ToLower(strings.TrimSpace(d.Language))
 if language==""{language=source}
 if language!=source{return out,false,fmt.Errorf("translation provider required")}
 out,e=adaptPromotion(d,l);if e!=nil{return out,false,e}
 payload,e:=json.Marshal(struct{Draft PromotionDraft;Limits PromotionLimits;Language,Version string}{d,l,language,"extract-v1"});if e!=nil{return out,false,e}
 sum:=sha256.Sum256(payload);key:=hex.EncodeToString(sum[:])
 _,e=db.ExecContext(ctx,"CREATE TABLE IF NOT EXISTS promotion_cache(cache_key TEXT PRIMARY KEY,site_id INTEGER NOT NULL REFERENCES sites(id),directory_id INTEGER NOT NULL REFERENCES directories(id),language TEXT NOT NULL,fields_json TEXT NOT NULL,created_at INTEGER NOT NULL)");if e!=nil{return out,false,e}
 var raw string
 e=db.QueryRowContext(ctx,"SELECT fields_json FROM promotion_cache WHERE cache_key=?",key).Scan(&raw)
 if e==nil{e=json.Unmarshal([]byte(raw),&out);return out,true,e};if e!=sql.ErrNoRows{return out,false,e}
 b,e:=json.Marshal(out);if e!=nil{return out,false,e}
 _,e=db.ExecContext(ctx,"INSERT INTO promotion_cache VALUES(?,?,?,?,?,?) ON CONFLICT(cache_key) DO NOTHING",key,siteID,directoryID,language,string(b),time.Now().Unix());return out,false,e
}

package main
import("context";"database/sql";"fmt";"strings";"time";"unicode/utf8")
type PromotionFields struct{Title,ShortDescription,LongDescription,Website,Language string}
type PromotionLimits struct{Title,Short,Long int}
func adaptPromotion(d PromotionDraft,l PromotionLimits)(PromotionFields,error){
 if l.Title<1||l.Title>120||l.Short<1||l.Short>1000||l.Long<l.Short||l.Long>4000{return PromotionFields{},fmt.Errorf("invalid field limits")}
 return PromotionFields{boundedDraftText(d.Name,l.Title),boundedDraftText(d.Description,l.Short),boundedDraftText(d.Description,l.Long),d.Website,d.Language},nil
}
type PromotionProvider func(context.Context,PromotionDraft,PromotionLimits,int64)(PromotionFields,int64,error)
// Provider must report total actual tokens, or -1 if usage is unknown.
// Unknown usage retains the reservation. No provider is enabled by default.
func generatePromotion(ctx context.Context,db *sql.DB,requestID string,siteID,directoryID int64,l PromotionLimits,tokenCap int64,provider PromotionProvider)(PromotionFields,error){
 d,e:=buildPromotionDraft(ctx,db,siteID,directoryID);if e!=nil{return PromotionFields{},e}
 fallback,e:=adaptPromotion(d,l);if e!=nil{return PromotionFields{},e}
 if provider==nil{return fallback,nil}
 if e=reserveConfiguredTokens(ctx,db,requestID,siteID,tokenCap,time.Now());e!=nil{return PromotionFields{},e}
 work,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 out,actual,err:=provider(work,d,l,tokenCap)
 if actual>=0{finish,stop:=context.WithTimeout(context.WithoutCancel(ctx),5*time.Second);defer stop();if e=settleAgentTokens(finish,db,requestID,actual);e!=nil{return PromotionFields{},e}}
 if err!=nil{return PromotionFields{},err};if actual<0{return PromotionFields{},fmt.Errorf("provider usage unknown")}
 if actual>tokenCap{return PromotionFields{},fmt.Errorf("provider exceeded reservation")}
 if out.Website!=d.Website||strings.TrimSpace(out.Title)==""||strings.TrimSpace(out.ShortDescription)==""||strings.TrimSpace(out.LongDescription)==""||utf8.RuneCountInString(out.Title)>l.Title||utf8.RuneCountInString(out.ShortDescription)>l.Short||utf8.RuneCountInString(out.LongDescription)>l.Long{return PromotionFields{},fmt.Errorf("invalid provider fields")}
 return out,nil
}

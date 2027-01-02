package main
import("context";"database/sql";"encoding/json";"fmt")
func validatePromotionReview(ctx context.Context,db *sql.DB,id int64)(PromotionFields,string,error){
 var fields PromotionFields;var site,dir int64;var raw,source,state string
 if e:=db.QueryRowContext(ctx,"SELECT site_id,directory_id,fields_json,source_json,state FROM promotion_reviews WHERE id=?",id).Scan(&site,&dir,&raw,&source,&state);e!=nil{return fields,state,e}
 current,e:=buildPromotionDraft(ctx,db,site,dir);if e!=nil{return fields,state,e}
 var old PromotionDraft;if e=json.Unmarshal([]byte(source),&old);e!=nil{return fields,state,e}
 if current!=old{return fields,state,fmt.Errorf("source changed; new review required")}
 if e=json.Unmarshal([]byte(raw),&fields);e!=nil{return fields,state,e}
 if fields.Website!=current.Website{return fields,state,fmt.Errorf("website mismatch")}
 return fields,state,nil
}
func decidePromotionReview(ctx context.Context,db *sql.DB,id int64,approve bool)error{
 state:="rejected"
 if approve{_,s,e:=validatePromotionReview(ctx,db,id);if e!=nil{return e};if s!="pending"{return fmt.Errorf("review not pending")};state="approved"}
 r,e:=db.ExecContext(ctx,"UPDATE promotion_reviews SET state=? WHERE id=? AND state='pending'",state,id);if e!=nil{return e};n,e:=r.RowsAffected();if e!=nil{return e};if n!=1{return fmt.Errorf("review not pending")};return nil
}
func approvedPromotion(ctx context.Context,db *sql.DB,id int64)(PromotionFields,error){
 fields,state,e:=validatePromotionReview(ctx,db,id);if e!=nil{return PromotionFields{},e};if state!="approved"{return PromotionFields{},fmt.Errorf("review not approved")};return fields,nil
}

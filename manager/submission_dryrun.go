package main
import("context";"database/sql";"encoding/json";"fmt";"time")
type SubmissionFixtureExecutor func(context.Context,SubmissionPlan,string,PromotionFields)(FillResult,error)
func runSubmissionDryRun(ctx context.Context,db *sql.DB,id int64,enabled bool,fixture string,execute SubmissionFixtureExecutor)(FillResult,error){
 var result FillResult
 if !enabled||execute==nil{return result,fmt.Errorf("dry run disabled or executor missing")}
 if len(fixture)>2<<20{return result,fmt.Errorf("fixture too large")}
 if e:=claimSubmission(ctx,db,id,time.Now(),true);e!=nil{return result,e}
 var p SubmissionPlan;var review int64
 e:=db.QueryRowContext(ctx,"SELECT id,session,state,review_id FROM submission_plans WHERE id=?",id).Scan(&p.ID,&p.Session,&p.State,&review)
 if e==nil{e=checkSubmissionEligibility(ctx,db,id,time.Now())}
 var fields PromotionFields
 if e==nil{fields,e=approvedPromotion(ctx,db,review)}
 if e==nil{result,e=execute(ctx,p,fixture,fields)}
 state:="dry_run_passed";if e!=nil{state="dry_run_failed"}else if result.Mapped<1||result.Filled!=result.Mapped{state="dry_run_failed";e=fmt.Errorf("no verified complete fill")}
 // Persist counts only, never field values or credentials.
 evidence,_:=json.Marshal(struct{Mapped,Filled int;Outcome string}{result.Mapped,result.Filled,state})
 finish,cancel:=context.WithTimeout(context.WithoutCancel(ctx),5*time.Second);defer cancel()
 if len(result.Screenshot)>0{if save:=saveSubmissionScreenshot(finish,db,id,result.Screenshot);save!=nil{state="dry_run_failed";e=save;evidence,_=json.Marshal(struct{Mapped,Filled int;Outcome string}{result.Mapped,result.Filled,state})}}
 if save:=recordSubmissionDryRun(finish,db,id,state,string(evidence),time.Now());save!=nil{return result,fmt.Errorf("dry-run outcome persistence failed: %w",save)}
 return result,e
}

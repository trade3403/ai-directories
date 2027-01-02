package main
import("context";"database/sql";"fmt";"time")
// Only inert read-only preparation and offline filling. Never publishes.
func runPreparedSubmission(ctx context.Context,db *sql.DB,id int64,enabled bool,fetch submissionPageFetcher,execute SubmissionFixtureExecutor)(FillResult,error){
 if !enabled||execute==nil{return FillResult{},fmt.Errorf("prepared dry run disabled")}
 page,e:=prepareSubmissionPage(ctx,db,id,true,fetch);if e!=nil{return FillResult{},e}
 return runSubmissionDryRun(ctx,db,id,true,page,func(ctx context.Context,p SubmissionPlan,fixture string,fields PromotionFields)(FillResult,error){
 if e:=checkSubmissionEligibility(ctx,db,id,time.Now());e!=nil{return FillResult{},e}
 return execute(ctx,p,fixture,fields)
 })
}

package main
import("context";"database/sql";"fmt";"time")
type submissionPageFetcher func(context.Context,string)(string,error)
func prepareSubmissionPage(ctx context.Context,db *sql.DB,id int64,enabled bool,fetch submissionPageFetcher)(string,error){
 if !enabled||fetch==nil{return "",fmt.Errorf("page preparation disabled")}
 if e:=checkSubmissionEligibility(ctx,db,id,time.Now());e!=nil{return "",e}
 var target string
 if e:=db.QueryRowContext(ctx,"SELECT target_url FROM submission_plans WHERE id=?",id).Scan(&target);e!=nil{return "",e}
 if _,e:=submissionOrigin(target);e!=nil{return "",e}
 page,e:=fetch(ctx,target);if e!=nil{return "",e}
 if len(page)>4<<20{return "",fmt.Errorf("prepared page too large")}
 if e=checkSubmissionEligibility(ctx,db,id,time.Now());e!=nil{return "",e}
 var current string;if e=db.QueryRowContext(ctx,"SELECT target_url FROM submission_plans WHERE id=?",id).Scan(&current);e!=nil{return "",e};if current!=target{return "",fmt.Errorf("target changed")}
 return inertHTML(page),nil
}

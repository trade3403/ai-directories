package main
import("context";"database/sql";"encoding/json";"path/filepath";"testing")
func TestPlatformBatch(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"batch.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 for i,u:=range []string{"https://a.example.org/","https://b.example.org/","https://c.example.org/"}{policy:="free_signal_review";if i==2{policy="blocked_signal"};if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(?,?,?)",i+1,u,policy);e!=nil{t.Fatal(e)}}
 collect:=func(ctx context.Context,db *sql.DB,id int64)error{p:=SiteProfile{Title:"Photo editor",Description:"Photo editor directory",Category:"image_tools",SourceURL:"https://example.org/"};if id==2{p.Description="Generic directory"};b,_:=json.Marshal(p);_,e:=db.ExecContext(ctx,"INSERT INTO platform_auto_categories VALUES(?,?,?,?)",id,p.Category,string(b),"fixture");return e}
 for _,want:=range []int{1,0}{v,e:=batchPlatformCategories(ctx,db,1,collect);if e!=nil||v.Collected!=1||v.Approved!=want{t.Fatalf("%+v %v",v,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM platform_categories").Scan(&n);e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
}

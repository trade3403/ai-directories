package main
import("context";"database/sql";"fmt";"path/filepath";"testing")
func TestSiteBatch(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"batch.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.org");if e!=nil{t.Fatal(e)}
 calls:=map[int64]int{}
 r,e:=collectSites(ctx,db,2,2,func(_ context.Context,_ *sql.DB,id int64)(SiteProfile,error){calls[id]++;if id==b.ID||calls[id]==1{return SiteProfile{},fmt.Errorf("fixture failure")};return SiteProfile{},nil})
 if e!=nil||r.Succeeded!=1||r.Failed!=1||calls[a.ID]!=2||calls[b.ID]!=2{t.Fatalf("%+v %v %v",r,e,calls)}
 var n int;if e=db.QueryRow("SELECT count(*) FROM site_collection_attempts").Scan(&n);e!=nil||n!=4{t.Fatalf("%d %v",n,e)}
}

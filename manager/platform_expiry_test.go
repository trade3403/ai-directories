package main
import("context";"path/filepath";"testing";"time")
func TestPlatformExpiry(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"expiry.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if _,e=db.Exec("INSERT INTO directories(id,url,policy) VALUES(1,'https://example.org/','free_signal_review')");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"image_tools","auto-review: fixture");e!=nil{t.Fatal(e)}
 if e=setPlatformCategory(ctx,db,1,"general","manual fixture");e!=nil{t.Fatal(e)}
 n,e:=expireAutoCategories(ctx,db,time.Now());if e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
 var c int;if e=db.QueryRow("SELECT count(*) FROM platform_categories WHERE category='general'").Scan(&c);e!=nil||c!=1{t.Fatalf("%d %v",c,e)}
}

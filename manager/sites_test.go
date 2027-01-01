package main
import("context";"testing";"path/filepath")
func TestSiteInventory(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"sites.db"));if e!=nil{t.Fatal(e)};defer db.Close();ctx:=context.Background()
 a,e:=registerSite(ctx,db,"https://Example.COM/");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.com.");if e!=nil||a.ID!=b.ID{t.Fatalf("%+v %v",b,e)}
 c,e:=registerSite(ctx,db,"other.example.com");if e!=nil||c.ID==a.ID{t.Fatalf("%+v %v",c,e)}
 rows,e:=listSites(ctx,db);if e!=nil||len(rows)!=2{t.Fatalf("%+v %v",rows,e)}
 for _,raw:=range []string{"localhost","127.0.0.1","http://example.com:8080","https://user@example.com","https://example.com/path","a.local","a..com"}{if _,e=registerSite(ctx,db,raw);e==nil{t.Errorf("accepted %s",raw)}}
}

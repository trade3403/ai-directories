package main
import("context";"testing";"path/filepath";"net/http";"io";"strings";"encoding/json")
type profileTransport func(*http.Request)(*http.Response,error)
func(f profileTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestSiteCollect(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"sites.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 b,e:=registerSite(ctx,db,"example.org");if e!=nil{t.Fatal(e)}
 suffix:="first"
 client:=&http.Client{Transport:profileTransport(func(r *http.Request)(*http.Response,error){return &http.Response{StatusCode:200,Header:http.Header{"Content-Type":[]string{"text/html; charset=utf-8"}},Body:io.NopCloser(strings.NewReader("<title>"+r.URL.Host+" "+suffix+"</title>")),Request:r},nil})}
 for _,id:=range []int64{a.ID,b.ID}{if _,e=collectSiteWithClient(ctx,db,id,client);e!=nil{t.Fatal(e)}}
 suffix="updated";if _,e=collectSiteWithClient(ctx,db,a.ID,client);e!=nil{t.Fatal(e)}
 for _,c:=range []struct{id int64;want string}{{a.ID,"example.com updated"},{b.ID,"example.org first"}}{var raw string;var p SiteProfile;if e=db.QueryRow("SELECT profile_json FROM site_profiles WHERE site_id=?",c.id).Scan(&raw);e!=nil{t.Fatal(e)};if e=json.Unmarshal([]byte(raw),&p);e!=nil||p.Title!=c.want{t.Fatalf("%+v %v",p,e)}}
}

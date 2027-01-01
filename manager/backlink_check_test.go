package main
import("context";"testing";"path/filepath";"net/http";"io";"strings")
func TestBacklinkCheck(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"links.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 _,e=importBacklinks(ctx,db,s.ID,strings.NewReader(`[{"source_url":"https://directory.org/","target_url":"https://example.com/"}]`));if e!=nil{t.Fatal(e)}
 var id int64;if e=db.QueryRow("SELECT id FROM backlinks").Scan(&id);e!=nil{t.Fatal(e)}
 status:=200;body:=`<a href="https://example.com/">Tool</a>`
 c:=&http.Client{Transport:profileTransport(func(r *http.Request)(*http.Response,error){return &http.Response{StatusCode:status,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader(body)),Request:r},nil})}
 for _,want:=range []string{"observed_static","not_observed_static","unavailable"}{
 v,e:=checkBacklinkWithClient(ctx,db,id,c);if e!=nil||v.State!=want{t.Fatalf("%+v %v",v,e)}
 var state string;if e=db.QueryRow("SELECT state FROM backlink_checks WHERE backlink_id=?",id).Scan(&state);e!=nil||state!=want{t.Fatalf("%s %v",state,e)}
 if want=="observed_static"{body="<p>none</p>"}else{status=403}
 }
}

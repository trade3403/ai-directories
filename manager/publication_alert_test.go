package main
import("context";"net/http";"io";"strings";"path/filepath";"testing")
func TestPublicationAlert(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"verify.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/listing","https://example.com/","fixture");if e!=nil{t.Fatal(e)}
 states:=[]int{200,200,503,200,200,200}
 calls:=0
 c:=&http.Client{Transport:publicationFixtureTransport(func(r *http.Request)(*http.Response,error){
 status:=states[calls];body:="<p>missing</p>";if calls==0||calls==5{body="<a href='https://example.com/'>Product</a>"};calls++
 return &http.Response{StatusCode:status,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader(body)),Request:r},nil
 })}
 for _,want:=range []string{"observed","observed","observed","observed","suspected_missing","observed"}{if _,e=verifyPublicationWithClient(ctx,db,id,c);e!=nil{t.Fatal(e)};var state string;if e=db.QueryRow("SELECT state FROM publication_alerts WHERE backlink_id=?",id).Scan(&state);e!=nil||state!=want{t.Fatalf("%s %v",state,e)}}
 if e=updatePublicationAlert(ctx,db,id);e!=nil{t.Fatal(e)}
 var n int;if e=db.QueryRow("SELECT COUNT(*) FROM publication_alert_events WHERE backlink_id=?",id).Scan(&n);e!=nil||n!=3{t.Fatalf("%d %v",n,e)}
}

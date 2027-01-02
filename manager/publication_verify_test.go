package main
import("context";"net/http";"io";"strings";"path/filepath";"testing")
type publicationFixtureTransport func(*http.Request)(*http.Response,error)
func(f publicationFixtureTransport)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestPublicationVerification(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"verify.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.org/listing","https://example.com/","fixture");if e!=nil{t.Fatal(e)}
 calls:=0
 c:=&http.Client{Transport:publicationFixtureTransport(func(r *http.Request)(*http.Response,error){
 calls++;body:="<a href='https://example.com/' rel='nofollow'>Product</a>";status:=200
 if calls==2{body="<p>No link</p>"};if calls==3{status=503}
 return &http.Response{StatusCode:status,Header:http.Header{"Content-Type":[]string{"text/html"}},Body:io.NopCloser(strings.NewReader(body)),Request:r},nil
 })}
 if _,e=verifyPublicationWithClient(ctx,db,id+999,c);e==nil||calls!=0{t.Fatal("unregistered candidate fetched")}
 for _,want:=range []string{"observed_static","not_observed_static","unavailable"}{v,e:=verifyPublicationWithClient(ctx,db,id,c);if e!=nil||v.State!=want{t.Fatalf("%+v %v",v,e)}}
 var count int;if e=db.QueryRow("SELECT COUNT(*) FROM backlink_check_history WHERE backlink_id=?",id).Scan(&count);e!=nil||count!=3{t.Fatalf("%d %v",count,e)}
}

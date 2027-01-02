package main
import("net/http";"testing")
func TestSubmissionNetworkGate(t *testing.T){
 origin,e:=submissionOrigin("https://example.com/submit");if e!=nil{t.Fatal(e)}
 for _,v:=range []struct{method,url string;ok bool}{{"GET","https://example.com/form",true},{"HEAD","https://example.com:443/form",true},{"POST","https://example.com/form",false},{"GET","https://other.example.com/",false},{"GET","http://example.com/",false},{"GET","https://example.com:8443/",false},{"GET","https://127.0.0.1/",false},{"GET","https://localhost/",false},{"GET","https://user@example.com/",false}}{
 r,e:=http.NewRequest(v.method,v.url,nil);if e!=nil{t.Fatal(e)};if (submissionReadAllowed(origin,r)==nil)!=v.ok{t.Fatalf("unexpected gate: %+v",v)}
 }
}

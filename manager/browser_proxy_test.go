package main
import("testing";"net/http/httptest";"net/http")
func TestBrowserProxy(t *testing.T){
 h:=browserProxyHandler()
 for _,c:=range []struct{method,url string;want int}{{"POST","http://example.com/",403},{"CONNECT","https://example.com/",403},{"GET","http://127.0.0.1/",502},{"GET","http://169.254.169.254/",502},{"GET","https://example.com/",403}}{
 w:=httptest.NewRecorder();h.ServeHTTP(w,httptest.NewRequest(c.method,c.url,nil));if w.Code!=c.want{t.Errorf("%s %s got %d want %d",c.method,c.url,w.Code,c.want)}
 }
 _=http.MethodGet
}

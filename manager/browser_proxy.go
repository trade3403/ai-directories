package main
import("net/http";"net";"io";"context";"time";"fmt";"strings")
// Egress proxy uses the same public-IP-pinned transport as HTTP scanning.
// CONNECT is deliberately disabled until isolated HTTPS tunneling is tested.
func browserProxyHandler() http.Handler {
 client:=scanClient()
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"&&r.Method!="HEAD"{http.Error(w,"method blocked",403);return}
 if r.URL.Scheme!="http"||r.URL.Host==""||r.URL.User!=nil{http.Error(w,"destination blocked",403);return}
 req,e:=http.NewRequestWithContext(r.Context(),r.Method,r.URL.String(),nil);if e!=nil{http.Error(w,"invalid request",400);return}
 req.Header.Set("User-Agent","BacklinkManager/0.1")
 resp,e:=client.Do(req);if e!=nil{http.Error(w,"upstream unavailable",502);return};defer resp.Body.Close()
 for _,k:=range []string{"Content-Type","Content-Encoding","Cache-Control"}{if v:=resp.Header.Get(k);v!=""{w.Header().Set(k,v)}}
 w.WriteHeader(resp.StatusCode);io.Copy(w,io.LimitReader(resp.Body,4<<20))
 })
}
func startBrowserProxy(ctx context.Context)(string,func(),error){
 l,e:=net.Listen("tcp","127.0.0.1:0");if e!=nil{return "",nil,e}
 s:=&http.Server{Handler:browserProxyHandler(),ReadHeaderTimeout:5*time.Second,WriteTimeout:25*time.Second,MaxHeaderBytes:32768}
 go s.Serve(l)
 stop:=context.AfterFunc(ctx,func(){s.Close()})
 return "http://"+l.Addr().String(),func(){stop();s.Close()},nil
}
func browserProxyAddressValid(raw string)error{
 if !strings.HasPrefix(raw,"http://127.0.0.1:"){return fmt.Errorf("local proxy required")};return nil
}

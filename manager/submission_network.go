package main
import("context";"net/http";"net/url";"net/netip";"strings";"fmt";"io")
func submissionOrigin(raw string)(string,error){
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Hostname()==""||(u.Port()!=""&&u.Port()!="443"){return "",fmt.Errorf("HTTPS public hostname required")}
 h:=strings.ToLower(u.Hostname());if _,e=netip.ParseAddr(h);e==nil{return "",fmt.Errorf("IP literal blocked")}
 if !strings.Contains(h,".")||strings.HasSuffix(h,".")||strings.HasSuffix(h,".local")||strings.HasSuffix(h,".localhost")||strings.HasSuffix(h,".internal"){return "",fmt.Errorf("local hostname blocked")}
 return h,nil
}
func submissionReadAllowed(origin string,r *http.Request)error{
 if r.Method!="GET"&&r.Method!="HEAD"{return fmt.Errorf("read-only request required")}
 h,e:=submissionOrigin(r.URL.String());if e!=nil||h!=origin{return fmt.Errorf("cross-origin or invalid request blocked")};return nil
}
type submissionReadTransport struct{origin string;base http.RoundTripper}
func(t submissionReadTransport) RoundTrip(r *http.Request)(*http.Response,error){
 if e:=submissionReadAllowed(t.origin,r);e!=nil{return nil,e};return t.base.RoundTrip(r)
}
func fetchSubmissionInert(ctx context.Context,target string)(string,error){
 origin,e:=submissionOrigin(target);if e!=nil{return "",e}
 c:=scanClient();defer c.CloseIdleConnections()
 c.Transport=submissionReadTransport{origin,c.Transport}
 c.CheckRedirect=func(r *http.Request,via []*http.Request)error{if len(via)>=5{return fmt.Errorf("redirect limit")};return submissionReadAllowed(origin,r)}
 req,e:=http.NewRequestWithContext(ctx,"GET",target,nil);if e!=nil{return "",e}
 resp,e:=c.Do(req);if e!=nil{return "",e};defer resp.Body.Close()
 if resp.StatusCode!=200||!strings.Contains(resp.Header.Get("Content-Type"),"text/html"){return "",fmt.Errorf("unsupported response %d",resp.StatusCode)}
 b,e:=io.ReadAll(io.LimitReader(resp.Body,(2<<20)+1));if e!=nil{return "",e};if len(b)>2<<20{return "",fmt.Errorf("page too large")}
 return inertHTML(string(b)),nil
}

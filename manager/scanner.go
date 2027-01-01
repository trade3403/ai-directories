package main
import("context";"net";"net/http";"net/netip";"io";"fmt";"time";"strings";"golang.org/x/net/html")
func publicIP(ip netip.Addr) bool {
 ip=ip.Unmap()
 if !ip.IsGlobalUnicast()||ip.IsPrivate()||ip.IsLoopback()||ip.IsLinkLocalUnicast(){return false}
 for _,s:=range []string{"100.64.0.0/10","192.0.0.0/24","192.0.2.0/24","198.18.0.0/15","198.51.100.0/24","203.0.113.0/24","240.0.0.0/4","2001:db8::/32","64:ff9b::/96","2002::/16"}{if netip.MustParsePrefix(s).Contains(ip){return false}}
 return true
}
func scanClient()*http.Client{
 tr:=&http.Transport{MaxIdleConns:20,MaxIdleConnsPerHost:2,IdleConnTimeout:30*time.Second,DialContext:func(ctx context.Context,network,addr string)(net.Conn,error){
 host,port,e:=net.SplitHostPort(addr);if e!=nil{return nil,e}
 if port!="80"&&port!="443"{return nil,fmt.Errorf("blocked port")}
 ips,e:=net.DefaultResolver.LookupNetIP(ctx,"ip",host);if e!=nil{return nil,e}
 for _,ip:=range ips{if !publicIP(ip){return nil,fmt.Errorf("non-public address")}}
 d:=net.Dialer{Timeout:5*time.Second}
 for _,ip:=range ips{c,e:=d.DialContext(ctx,network,net.JoinHostPort(ip.String(),port));if e==nil{return c,nil}}
 return nil,fmt.Errorf("connection failed")
 }}
 return &http.Client{Transport:tr,Timeout:15*time.Second,CheckRedirect:func(r *http.Request,via []*http.Request)error{if len(via)>=5||r.URL.User!=nil||(r.URL.Scheme!="http"&&r.URL.Scheme!="https"){return fmt.Errorf("blocked redirect")};return nil}}
}
func visibleText(r io.Reader) string {
 z:=html.NewTokenizer(r);var b strings.Builder;skip:=0
 for {switch z.Next(){case html.ErrorToken:return b.String();case html.StartTagToken:n,_:=z.TagName();if string(n)=="script"||string(n)=="style"||string(n)=="template"{skip++};case html.EndTagToken:n,_:=z.TagName();if skip>0&&(string(n)=="script"||string(n)=="style"||string(n)=="template"){skip--};case html.TextToken:if skip==0{b.Write(z.Text());b.WriteByte(' ')}}}
}
type ScanResult struct{ Status int; Policy PolicyEvidence }
func scanURL(ctx context.Context,c *http.Client,raw string)(ScanResult,error){
 var out ScanResult
 u,e:=normalizeURL(raw);if e!=nil{return out,e}
 req,e:=http.NewRequestWithContext(ctx,"GET",u,nil);if e!=nil{return out,e}
 req.Header.Set("User-Agent","BacklinkManager/0.1")
 resp,e:=c.Do(req);if e!=nil{return out,e};defer resp.Body.Close()
 out.Status=resp.StatusCode
 if out.Status>=200&&out.Status<300&&strings.Contains(resp.Header.Get("Content-Type"),"text/html"){body,e:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if e!=nil{return out,e};out.Policy=classifyPolicy(visibleText(strings.NewReader(string(body))));for i:=range out.Policy.Evidence{out.Policy.Evidence[i]=resp.Request.URL.String()+" | "+out.Policy.Evidence[i]}; if out.Policy.State!="blocked_signal"{for _,p:=range discoverPages(resp.Request.URL.String(),strings.NewReader(string(body)),2){extra,e:=scanPolicyPage(ctx,c,p.URL);if e==nil{out.Policy=mergePolicy(out.Policy,extra)}}}}else{out.Policy.State="unknown"}
 return out,nil
}

package main
import("context";"strings";"testing";"os";"time")
const hostileFixture=`<form action="https://example.com"><label for="mail">Email</label><input id="mail" name="email" type="email" onfocus="fetch('/secret')"></form><script>fetch('https://example.com')</script><iframe src="http://127.0.0.1"></iframe><meta http-equiv="refresh" content="0;url=https://example.com"><p>Free listing</p>`
func TestInertHTML(t *testing.T){
 s:=inertHTML(hostileFixture)
 for _,v:=range []string{"https://example.com","127.0.0.1","onfocus","<script","<iframe","http-equiv=\"refresh\""}{if strings.Contains(s,v){t.Fatal(v,s)}}
 if !strings.Contains(s,"Free listing")||!strings.Contains(s,"name=\"email\""){t.Fatal(s)}
}
func TestInertBrowser(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit browser test required")}
 ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
 p,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer p.Close()
 r,e:=p.InspectInertHTML(ctx,strings.NewReader(hostileFixture));if e!=nil||r.Forms!=1||len(r.Fields)!=1||r.Fields[0].Name!="email"{t.Fatalf("%+v %v",r,e)}
}

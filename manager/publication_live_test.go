package main
import("context";"net/http";"os";"path/filepath";"testing";"time";"io";"strings";"crypto/sha256";"golang.org/x/net/html")
func TestPublicationLive(t *testing.T){
 if os.Getenv("RUN_PUBLICATION_LIVE")!="1"{t.Skip("explicit public verification")}
 ctx,cancel:=context.WithTimeout(context.Background(),time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"live.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 c:=scanClient();defer c.CloseIdleConnections()
 req,e:=http.NewRequestWithContext(ctx,"GET","https://example.com/",nil);if e!=nil{t.Fatal(e)}
 resp,e:=c.Do(req);if e!=nil{t.Fatal(e)};defer resp.Body.Close()
 raw,e:=io.ReadAll(io.LimitReader(resp.Body,2<<20));if e!=nil{t.Fatal(e)}
 t.Logf("PUBLIC_FIXTURE_RESPONSE status=%d final=%s type=%q bytes=%d sha256=%x",resp.StatusCode,resp.Request.URL,resp.Header.Get("Content-Type"),len(raw),sha256.Sum256(raw))
 preview:=raw;if len(preview)>4096{preview=preview[:4096]};t.Logf("PUBLIC_FIXTURE_BODY %q",preview)
 z:=html.NewTokenizer(strings.NewReader(string(raw)));for {tt:=z.Next();if tt==html.ErrorToken{break};if tt==html.StartTagToken||tt==html.SelfClosingTagToken{n:=z.Token();if n.Data=="a"{for _,a:=range n.Attr{if a.Key=="href"{t.Logf("PUBLIC_FIXTURE_HREF %q",a.Val)}}}}}
 s,e:=registerSite(ctx,db,"iana.org");if e!=nil{t.Fatal(e)}
 for _,target:=range []string{"https://iana.org/domains/example","https://iana.org/nonexistent-fixture"}{
 id,e:=registerPublicationCandidate(ctx,db,s.ID,"https://example.com/",target,"public fixture");if e!=nil{t.Fatal(e)}
 v,e:=verifyPublicationCandidate(ctx,db,id);if e!=nil{t.Fatal(e)};t.Logf("PUBLIC_LINK target=%s state=%s status=%d links=%+v",target,v.State,v.Status,v.Links)
 }
 r,e:=publicationReport(ctx,db,s.ID);if e!=nil||r.Total!=2||r.Unchecked!=0{t.Fatalf("%+v %v",r,e)}
 t.Logf("PUBLIC_REPORT %+v",r)
 if r.Observed!=1||r.Missing!=1{t.Fatal("public fixture changed or unavailable; inspect evidence")}
}

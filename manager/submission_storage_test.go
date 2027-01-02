package main
import("context";"net/http";"net/http/httptest";"os";"testing";"time";"github.com/chromedp/chromedp")
func TestSubmissionStorageIsolation(t *testing.T){
 if os.Getenv("RUN_BROWSER_TEST")!="1"{t.Skip("explicit Chromium storage test")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html");w.Header().Set("Content-Security-Policy","default-src 'none'");w.Write([]byte("<html><body>trusted local fixture</body></html>"))}));defer server.Close()
 p,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer p.Close()
 observe:=func(write bool)([]string,error){
 tab,closeTab:=chromedp.NewContext(p.ctx,chromedp.WithNewBrowserContext());defer closeTab()
 tab,stop:=context.WithTimeout(tab,30*time.Second);defer stop()
 if e:=chromedp.Run(tab,chromedp.Navigate(server.URL));e!=nil{return nil,e}
 if write{if e:=chromedp.Run(tab,chromedp.Evaluate("document.cookie='fixture=alpha; path=/'; localStorage.setItem('fixture','alpha'); sessionStorage.setItem('fixture','alpha');",nil));e!=nil{return nil,e}}
 var out []string
 e:=chromedp.Run(tab,chromedp.Evaluate("[document.cookie,localStorage.getItem('fixture')||'',sessionStorage.getItem('fixture')||'']",&out));return out,e
 }
 first,e:=observe(true);if e!=nil||len(first)!=3||first[0]!="fixture=alpha"||first[1]!="alpha"||first[2]!="alpha"{t.Fatalf("first %v %v",first,e)}
 second,e:=observe(false);if e!=nil||len(second)!=3||second[0]!=""||second[1]!=""||second[2]!=""{t.Fatalf("storage leaked %v %v",second,e)}
}

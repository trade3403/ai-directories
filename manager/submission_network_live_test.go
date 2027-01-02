package main
import("context";"os";"strings";"testing";"time")
func TestSubmissionNetworkLive(t *testing.T){
 if os.Getenv("RUN_SUBMISSION_NETWORK")!="1"{t.Skip("explicit public read-only test")}
 ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
 start:=time.Now();page,e:=fetchSubmissionInert(ctx,"https://example.com/");if e!=nil{t.Fatal(e)}
 if !strings.Contains(page,"Example Domain")||!strings.Contains(page,"form-action 'none'"){t.Fatal("missing expected inert fixture evidence")}
 t.Logf("PUBLIC_READ bytes=%d elapsed_ms=%d",len(page),time.Since(start).Milliseconds())
}

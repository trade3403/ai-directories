package main
import("context";"testing";"path/filepath";"strings";"net/http";"net/http/httptest";"io")
func TestFormAudit(t *testing.T){
 server:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html");io.WriteString(w,"<form><input name='email'></form>")}));defer server.Close()
 db,e:=openDB(filepath.Join(t.TempDir(),"form.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 _,e=importDirectories(db,strings.NewReader(`[{"url":"`+server.URL+`"}]`));if e!=nil{t.Fatal(e)}
 _,e=batchScan(context.Background(),db,1,func(context.Context,string)(ScanResult,error){return ScanResult{Status:200,Policy:PolicyEvidence{State:"unknown"}},nil});if e!=nil{t.Fatal(e)}
 inspect:=func(ctx context.Context,r io.Reader)(BrowserInspection,error){b,e:=io.ReadAll(r);if !strings.Contains(string(b),"email"){t.Error("missing fixture")};return BrowserInspection{Forms:1,Fields:[]BrowserField{{Name:"email",Type:"email"}}},e}
 n,e:=auditForms(context.Background(),db,1,server.Client(),inspect);if e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
 var forms int;if e=db.QueryRow("SELECT forms FROM form_evidence").Scan(&forms);e!=nil||forms!=1{t.Fatalf("%d %v",forms,e)}
 var signal string;if e=db.QueryRow("SELECT signal FROM form_auth").Scan(&signal);e!=nil||signal!="email_field_only"{t.Fatalf("%s %v",signal,e)}
 var report strings.Builder;if e=exportForms(db,&report);e!=nil||!strings.Contains(report.String(),"email_field_only"){t.Fatalf("%s %v",report.String(),e)}
}

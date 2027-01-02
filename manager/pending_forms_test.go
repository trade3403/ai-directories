package main
import("context";"os";"path/filepath";"testing";"time")
func TestPendingFormsLive(t *testing.T){
 if os.Getenv("RUN_PENDING_FORMS")!="1"{t.Skip("explicit public form audit")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"forms.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 f,e:=os.Open("data/flaqai-pending.json");if e!=nil{t.Fatal(e)};_,e=importPendingInventory(db,f);f.Close();if e!=nil{t.Fatal(e)}
 client:=scanClient();defer client.CloseIdleConnections()
 n,e:=batchScan(ctx,db,8,func(ctx context.Context,u string)(ScanResult,error){return scanURL(ctx,client,u)});if e!=nil||n!=455{t.Fatalf("%d %v",n,e)}
 rows,e:=db.Query("SELECT d.id,d.url FROM directories d JOIN scan_evidence s ON s.directory_id=d.id WHERE s.http_status=200 AND s.policy IN ('free_candidate_review','free_signal_review') ORDER BY d.id LIMIT 100");if e!=nil{t.Fatal(e)}
 q:=[]BrowserCandidate{};for rows.Next(){var c BrowserCandidate;if e=rows.Scan(&c.DirectoryID,&c.URL);e!=nil{rows.Close();t.Fatal(e)};q=append(q,c)};e=rows.Err();rows.Close();if e!=nil{t.Fatal(e)}
 p,e:=newBrowserPool(ctx,1);if e!=nil{t.Fatal(e)};defer p.Close()
 attempted,e:=auditFormCandidates(ctx,db,q,client,p.InspectInertHTML);if e!=nil{t.Fatal(e)}
 out,e:=os.Create("pending-forms.csv");if e!=nil{t.Fatal(e)};e=exportForms(db,out);ce:=out.Close();if e!=nil{t.Fatal(e)};if ce!=nil{t.Fatal(ce)}
 var found,failed int;if e=db.QueryRow("SELECT count(*) FROM form_evidence WHERE forms>0 AND error=''").Scan(&found);e!=nil{t.Fatal(e)};if e=db.QueryRow("SELECT count(*) FROM form_evidence WHERE error<>''").Scan(&failed);e!=nil{t.Fatal(e)}
 t.Logf("PENDING_FORMS attempted=%d found=%d failed=%d",attempted,found,failed);if attempted!=len(q){t.Fatal("accounting mismatch")}
}

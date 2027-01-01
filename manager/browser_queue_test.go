package main
import("testing";"context";"path/filepath";"strings")
func TestBrowserQueue(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"queue.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 _,e=importDirectories(db,strings.NewReader(`[{"url":"https://unknown.example"},{"url":"https://free.example"},{"url":"https://blocked.example"}]`));if e!=nil{t.Fatal(e)}
 _,e=batchScan(context.Background(),db,2,func(ctx context.Context,u string)(ScanResult,error){if strings.Contains(u,"blocked"){return ScanResult{Status:403,Policy:PolicyEvidence{State:"unknown"}},nil};if strings.Contains(u,"free"){return ScanResult{Status:200,Policy:PolicyEvidence{State:"free_candidate_review"}},nil};return ScanResult{Status:200,Policy:PolicyEvidence{State:"unknown"}},nil});if e!=nil{t.Fatal(e)}
 q,e:=browserQueue(db,10);if e!=nil||len(q)!=2||q[0].Reason!="policy_confirmation"{t.Fatalf("%+v %v",q,e)}
 q,e=browserQueue(db,1);if e!=nil||len(q)!=1{t.Fatalf("%+v %v",q,e)}
}

package main
import("context";"testing";"path/filepath";"strings";"fmt")
func TestBatchScan(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"batch.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 _,e=importDirectories(db,strings.NewReader(`[{"url":"https://example.com"},{"url":"https://example.org"}]`));if e!=nil{t.Fatal(e)}
 scan:=func(ctx context.Context,u string)(ScanResult,error){if strings.Contains(u,".org"){return ScanResult{},fmt.Errorf("timeout")};return ScanResult{200,classifyPolicy("Free listing. Badge is optional.")},nil}
 for i:=0;i<2;i++{n,e:=batchScan(context.Background(),db,2,scan);if e!=nil||n!=2{t.Fatalf("%d %v",n,e)}}
 var n int;if e=db.QueryRow("SELECT count(*) FROM scan_evidence").Scan(&n);e!=nil||n!=2{t.Fatalf("%d %v",n,e)}
 var p string;if e=db.QueryRow("SELECT policy FROM directories WHERE url='https://example.com/'").Scan(&p);e!=nil||p!="free_candidate_review"{t.Fatalf("%s %v",p,e)}
}

package main
import("context";"encoding/json";"os";"path/filepath";"testing";"time")
func TestPendingInventoryLive(t *testing.T){
 if os.Getenv("RUN_PENDING_LIVE")!="1"{t.Skip("explicit public inventory audit")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"pending.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 f,e:=os.Open("data/flaqai-pending.json");if e!=nil{t.Fatal(e)}
 imported,e:=importPendingInventory(db,f);f.Close();if e!=nil{t.Fatal(e)}
 client:=scanClient();defer client.CloseIdleConnections()
 start:=time.Now();n,e:=batchScan(ctx,db,8,func(ctx context.Context,u string)(ScanResult,error){return scanURL(ctx,client,u)});if e!=nil{t.Fatal(e)}
 scanMS:=time.Since(start).Milliseconds()
 out,e:=os.Create("pending-audit.csv");if e!=nil{t.Fatal(e)};e=exportAudit(db,out);ce:=out.Close();if e!=nil{t.Fatal(e)};if ce!=nil{t.Fatal(ce)}
 counts:=map[string]int{};rows,e:=db.Query("SELECT policy,count(*) FROM scan_evidence GROUP BY policy");if e!=nil{t.Fatal(e)}
 for rows.Next(){var p string;var c int;if e=rows.Scan(&p,&c);e!=nil{rows.Close();t.Fatal(e)};counts[p]=c};e=rows.Err();rows.Close();if e!=nil{t.Fatal(e)}
 start=time.Now();batch,e:=batchPlatformCategories(ctx,db,100,collectPlatformCategory);if e!=nil{t.Fatal(e)}
 type item struct{URL,Policy,Category,Error string}
 items:=[]item{};rows,e=db.Query("SELECT d.url,d.policy,COALESCE(c.category,''),a.error FROM platform_category_attempts a JOIN directories d ON d.id=a.directory_id LEFT JOIN platform_auto_categories c ON c.directory_id=d.id ORDER BY d.id");if e!=nil{t.Fatal(e)}
 for rows.Next(){var v item;if e=rows.Scan(&v.URL,&v.Policy,&v.Category,&v.Error);e!=nil{rows.Close();t.Fatal(e)};items=append(items,v)};e=rows.Err();rows.Close();if e!=nil{t.Fatal(e)}
 report:=map[string]any{"imported":imported,"scanned":n,"policies":counts,"scan_ms":scanMS,"category_ms":time.Since(start).Milliseconds(),"batch":batch,"items":items}
 raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};t.Log(string(raw));if e=os.WriteFile("pending-summary.json",raw,0600);e!=nil{t.Fatal(e)}
 if n!=455||n!=imported.Added||len(items)!=batch.Collected+batch.Failed{t.Fatal("accounting mismatch")}
}

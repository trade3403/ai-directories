package main
import("context";"encoding/json";"os";"path/filepath";"testing";"time")
func TestPlatformInventoryLive(t *testing.T){
 if os.Getenv("RUN_PLATFORM_INVENTORY")!="1"{t.Skip("explicit inventory network audit")}
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"inventory.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 f,e:=os.Open("../directories.json");if e!=nil{t.Fatal(e)}
 imported,e:=importDirectories(db,f);f.Close();if e!=nil{t.Fatal(e)}
 client:=scanClient();defer client.CloseIdleConnections()
 start:=time.Now();scanned,e:=batchScan(ctx,db,8,func(ctx context.Context,u string)(ScanResult,error){return scanURL(ctx,client,u)});if e!=nil{t.Fatal(e)}
 scanMS:=time.Since(start).Milliseconds()
 start=time.Now();batch,e:=batchPlatformCategories(ctx,db,100,collectPlatformCategory);if e!=nil{t.Fatal(e)}
 type item struct{URL,Policy,Category,Error string}
 items:=[]item{}
 rows,e:=db.Query("SELECT d.url,d.policy,COALESCE(c.category,''),a.error FROM platform_category_attempts a JOIN directories d ON d.id=a.directory_id LEFT JOIN platform_auto_categories c ON c.directory_id=d.id ORDER BY d.id");if e!=nil{t.Fatal(e)}
 for rows.Next(){var v item;if e=rows.Scan(&v.URL,&v.Policy,&v.Category,&v.Error);e!=nil{rows.Close();t.Fatal(e)};items=append(items,v)};e=rows.Err();rows.Close();if e!=nil{t.Fatal(e)}
 var eligible int;if e=db.QueryRow("SELECT count(*) FROM directories WHERE policy IN ('free_candidate_review','free_signal_review')").Scan(&eligible);e!=nil{t.Fatal(e)}
 report:=map[string]any{"imported":imported,"scanned":scanned,"eligible_signals":eligible,"batch":batch,"scan_ms":scanMS,"category_ms":time.Since(start).Milliseconds(),"items":items}
 raw,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};t.Log(string(raw))
 if e=os.WriteFile("platform-inventory.json",raw,0600);e!=nil{t.Fatal(e)}
 if scanned!=imported.Added||len(items)!=batch.Collected+batch.Failed{t.Fatal("inventory accounting mismatch")}
}

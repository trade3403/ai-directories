package main
import("context";"encoding/json";"os";"path/filepath";"testing";"time")
func TestPlatformPublicLive(t *testing.T){
 if os.Getenv("RUN_PLATFORM_LIVE")!="1"{t.Skip("explicit public network test")}
 ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
 db,e:=openDB(filepath.Join(t.TempDir(),"live.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 // Public fixture pages; policy is unknown, never promoted to free eligibility.
 urls:=[]string{"https://example.com/","https://www.iana.org/domains/example","https://www.wikipedia.org/"}
 type observation struct{URL,Category,Error string;ElapsedMS int64}
 report:=[]observation{}
 for i,u:=range urls{v:=observation{URL:u};id:=int64(i+1);if _,e=db.Exec("INSERT INTO directories(id,url) VALUES(?,?)",id,u);e!=nil{t.Fatal(e)}
 start:=time.Now();e=collectPlatformCategory(ctx,db,id);v.ElapsedMS=time.Since(start).Milliseconds()
 if e!=nil{v.Error=e.Error()}else if e=db.QueryRow("SELECT category FROM platform_auto_categories WHERE directory_id=?",id).Scan(&v.Category);e!=nil{t.Fatal(e)}
 report=append(report,v)}
 b,e:=json.MarshalIndent(report,"","  ");if e!=nil{t.Fatal(e)};t.Log(string(b))
 if e=os.WriteFile("platform-observation.json",b,0600);e!=nil{t.Fatal(e)}
}

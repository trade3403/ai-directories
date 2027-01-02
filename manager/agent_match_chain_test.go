package main
import("context";"database/sql";"path/filepath";"testing";"encoding/json";"fmt")
func TestAgentMatchChain(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"chain.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("CREATE TABLE site_profiles(site_id INTEGER PRIMARY KEY REFERENCES sites(id),profile_json TEXT NOT NULL,checked_at TEXT NOT NULL)");e!=nil{t.Fatal(e)}
 b,_:=json.Marshal(SiteProfile{Category:"image_tools"});if _,e=db.Exec("INSERT INTO site_profiles VALUES(?,?,?)",s.ID,string(b),"fixture");e!=nil{t.Fatal(e)}
 for _,k:=range []string{"failure","success"}{if _,e=enqueueAgentTask(ctx,db,s.ID,"collect_site",k);e!=nil{t.Fatal(e)}}
 exec:=func(ctx context.Context,db *sql.DB,v AgentTask)(any,error){if v.Key=="failure"{return nil,fmt.Errorf("fixture failure")};if v.Kind=="match_platforms"{return executeAgentTask(ctx,db,v)};return "fixture",nil}
 for _,want:=range []int{0,1}{if _,e=runAgentOnce(ctx,db,exec,s.ID);e!=nil{t.Fatal(e)};var n int;if e=db.QueryRow("SELECT count(*) FROM agent_tasks WHERE kind='match_platforms'").Scan(&n);e!=nil||n!=want{t.Fatalf("%d %v",n,e)}}
 v,e:=runAgentOnce(ctx,db,exec,s.ID);if e!=nil||v.Kind!="match_platforms"||v.State!="succeeded"{t.Fatalf("%+v %v",v,e)}
 var n int;if e=db.QueryRow("SELECT count(*) FROM site_match_snapshots WHERE site_id=?",s.ID).Scan(&n);e!=nil||n!=1{t.Fatalf("%d %v",n,e)}
}

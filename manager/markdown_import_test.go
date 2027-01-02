package main
import("testing";"path/filepath";"strings";"os";"encoding/json")
func TestMarkdownImport(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"md.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 input:="| 1 | [entry](<https://example.org/submit>) | notes |\n| 2 | [entry](<https://example.org/submit>) | notes |\n"
 v,e:=importMarkdownDirectories(db,strings.NewReader(input),"fixture");if e!=nil||v.Added!=1||v.Duplicate!=1{t.Fatalf("%+v %v",v,e)}
 var n int;if e=db.QueryRow("SELECT count(*) FROM directory_sources").Scan(&n);e!=nil||n!=2{t.Fatalf("%d %v",n,e)}
 f,e:=os.Open("data/flaqai-pending.json");if e!=nil{t.Fatal(e)};defer f.Close()
 var rows []directoryRecord;if e=json.NewDecoder(f).Decode(&rows);e!=nil||len(rows)!=455{t.Fatalf("%d %v",len(rows),e)}
}

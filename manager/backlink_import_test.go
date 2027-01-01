package main
import("context";"path/filepath";"strings";"testing")
func TestBacklinkImport(t *testing.T){
 ctx:=context.Background();db,e:=openDB(filepath.Join(t.TempDir(),"links.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 a,e:=registerSite(ctx,db,"example.com");if e!=nil{t.Fatal(e)}
 r,e:=importBacklinks(ctx,db,a.ID,strings.NewReader(`[{"source_url":"https://directory.org/a#x","target_url":"https://example.com"},{"source_url":"https://directory.org/a","target_url":"https://example.com/"},{"source_url":"https://directory.org/b","target_url":"https://other.com"},{"source_url":"https://example.com/a","target_url":"https://example.com/"}]`))
 if e!=nil||r.Added!=1||r.Duplicate!=1||r.Invalid!=2{t.Fatalf("%+v %v",r,e)}
}

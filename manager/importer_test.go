package main
import("testing";"strings";"path/filepath";"os")
func TestImport(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"test.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 s,e:=importDirectories(db,strings.NewReader(`[{"url":"https://EXAMPLE.com"},{"url":"https://example.com/#x"},{"url":"javascript:bad"}]`))
 if e!=nil || s.Added!=1 || s.Duplicate!=1 || s.Invalid!=1{t.Fatalf("%+v %v",s,e)}
}
func TestUpstreamInventory(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"inventory.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 f,e:=os.Open("../directories.json");if e!=nil{t.Fatal(e)};defer f.Close()
 s,e:=importDirectories(db,f);if e!=nil||s.Added==0{t.Fatalf("%+v %v",s,e)}
 t.Logf("INVENTORY added=%d duplicate=%d invalid=%d",s.Added,s.Duplicate,s.Invalid)
}

package main
import("testing";"path/filepath";"net/http/httptest")
func TestHealth(t *testing.T){
 db,e:=openDB(filepath.Join(t.TempDir(),"test.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 w:=httptest.NewRecorder();handler(db).ServeHTTP(w,httptest.NewRequest("GET","/healthz",nil));if w.Code!=200{t.Fatal(w.Code)}
 if _,e=db.Exec("INSERT INTO sites(domain) VALUES('example.com')");e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO sites(domain) VALUES('example.com')");e==nil{t.Fatal("duplicate accepted")}
}

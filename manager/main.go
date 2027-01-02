package main

import (
 "database/sql"
 "fmt"
 "encoding/json"
 "log"
 "net/http"
 "os"
 "time"
 _ "modernc.org/sqlite"
)

func openDB(path string) (*sql.DB,error) {
 db,err:=sql.Open("sqlite",path)
 if err!=nil{return nil,err}
 db.SetMaxOpenConns(1)
 for _,q:=range []string{
 "PRAGMA journal_mode=WAL",
 "PRAGMA busy_timeout=5000",
 "PRAGMA foreign_keys=ON",
 "CREATE TABLE IF NOT EXISTS sites(id INTEGER PRIMARY KEY, domain TEXT NOT NULL UNIQUE)",
 "CREATE TABLE IF NOT EXISTS directories(id INTEGER PRIMARY KEY, url TEXT NOT NULL UNIQUE, policy TEXT NOT NULL DEFAULT 'unknown')",
 "CREATE TABLE IF NOT EXISTS backlinks(id INTEGER PRIMARY KEY, site_id INTEGER NOT NULL REFERENCES sites(id), source_url TEXT NOT NULL, target_url TEXT NOT NULL, UNIQUE(site_id,source_url,target_url))",
 } {if _,err=db.Exec(q);err!=nil{db.Close();return nil,err}}
 return db,nil
}
func handler(db *sql.DB) http.Handler {
 mux:=http.NewServeMux()
 mux.HandleFunc("GET /healthz",func(w http.ResponseWriter,r *http.Request){
 if err:=db.PingContext(r.Context());err!=nil{http.Error(w,"database unavailable",503);return}
 w.Header().Set("Content-Type","application/json")
 json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
 })
 return mux
}
func main(){
 if len(os.Args)>1 && os.Args[1]=="import-pending" {if len(os.Args)!=4{log.Fatal("usage: import-pending DB FILE")};db,e:=openDB(os.Args[2]);if e!=nil{log.Fatal(e)};defer db.Close();f,e:=os.Open(os.Args[3]);if e!=nil{log.Fatal(e)};defer f.Close();s,e:=importPendingInventory(db,f);if e!=nil{log.Fatal(e)};fmt.Printf("%+v\n",s);return}
 if len(os.Args)>1 && os.Args[1]=="import-md" {if len(os.Args)!=5{log.Fatal("usage: import-md DB FILE SOURCE")};db,e:=openDB(os.Args[2]);if e!=nil{log.Fatal(e)};defer db.Close();f,e:=os.Open(os.Args[3]);if e!=nil{log.Fatal(e)};defer f.Close();s,e:=importMarkdownDirectories(db,f,os.Args[4]);if e!=nil{log.Fatal(e)};fmt.Printf("%+v\n",s);return}
 if len(os.Args)>1 && os.Args[1]=="agent" {if err:=runAgentCLI(os.Args[2:]);err!=nil{log.Fatal(err)};return}
 if len(os.Args)>1 && os.Args[1]=="backlinks" {if err:=runBacklinks(os.Args[2:]);err!=nil{log.Fatal(err)};return}
 if len(os.Args)>1 && os.Args[1]=="sites" {if err:=runSites(os.Args[2:]);err!=nil{log.Fatal(err)};return}
 if len(os.Args)>1 && os.Args[1]=="forms" {if err:=runFormAudit(os.Args[2:]);err!=nil{log.Fatal(err)};return}
 if len(os.Args)>1 && os.Args[1]=="audit" {if err:=runAudit(os.Args[2:]);err!=nil{log.Fatal(err)};return}
 path:=os.Getenv("BACKLINK_DB");if path==""{path="backlink.db"}
 db,err:=openDB(path);if err!=nil{log.Fatal(err)};defer db.Close()
 reportHandler,err:=publicationHTTPHandler(db,os.Getenv("BACKLINK_REPORTS_ENABLED")=="1",os.Getenv("BACKLINK_REPORTS_TOKEN"),time.Now);if err!=nil{log.Fatal(err)}
 srv:=&http.Server{Addr:"127.0.0.1:8080",Handler:reportHandler,ReadHeaderTimeout:5*time.Second}
 log.Fatal(srv.ListenAndServe())
}

package main
import("bufio";"database/sql";"io";"regexp";"strings";"fmt";"net/url")
var mdRow=regexp.MustCompile(`^\|\s*([0-9]+)\s*\|`)
var mdLink=regexp.MustCompile(`\(<(https?://[^>]+)>\)`)
func importMarkdownDirectories(db *sql.DB,r io.Reader,source string)(importStats,error){
 var s importStats
 if strings.TrimSpace(source)==""{return s,fmt.Errorf("source required")}
 tx,e:=db.Begin();if e!=nil{return s,e};defer tx.Rollback()
 _,e=tx.Exec("CREATE TABLE IF NOT EXISTS directory_sources(directory_id INTEGER NOT NULL REFERENCES directories(id),source TEXT NOT NULL,source_row TEXT NOT NULL,PRIMARY KEY(directory_id,source,source_row))");if e!=nil{return s,e}
 scanner:=bufio.NewScanner(io.LimitReader(r,8<<20));scanner.Buffer(make([]byte,4096),1<<20)
 for scanner.Scan(){line:=scanner.Text();m:=mdRow.FindStringSubmatch(line);if m==nil{continue};link:=mdLink.FindStringSubmatch(line);if link==nil{s.Invalid++;continue}
 u,e:=normalizeURL(link[1]);if e!=nil{s.Invalid++;continue};parsed,e:=url.Parse(u);if e!=nil||parsed.Hostname()==""{s.Invalid++;continue}
 res,e:=tx.Exec("INSERT INTO directories(url,policy) VALUES(?,'unknown') ON CONFLICT(url) DO NOTHING",u);if e!=nil{return s,e};n,e:=res.RowsAffected();if e!=nil{return s,e};if n==1{s.Added++}else{s.Duplicate++}
 _,e=tx.Exec("INSERT OR IGNORE INTO directory_sources SELECT id,?,? FROM directories WHERE url=?",source,m[1],u);if e!=nil{return s,e}
 };if e=scanner.Err();e!=nil{return s,e};return s,tx.Commit()
}
